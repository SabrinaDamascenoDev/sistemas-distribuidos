package loja

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

type OpcoesClienteHTTP struct {
	URLBase          string
	PrefixoRequestID string
	Timeout          time.Duration
}

type ClienteHTTP struct {
	URLBase          string
	PrefixoRequestID string
	httpClient       *http.Client
	contadorReq      atomic.Uint64
}

func NovoClienteHTTP(opcoes OpcoesClienteHTTP) *ClienteHTTP {
	prefixo := strings.TrimSpace(opcoes.PrefixoRequestID)
	if prefixo == "" {
		prefixo = "cli-go"
	}
	timeout := opcoes.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	return &ClienteHTTP{
		URLBase:          strings.TrimRight(opcoes.URLBase, "/"),
		PrefixoRequestID: prefixo,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *ClienteHTTP) proximoRequestID() string {
	n := c.contadorReq.Add(1)
	return fmt.Sprintf("%s-%d", c.PrefixoRequestID, n)
}

func (c *ClienteHTTP) montarURL(caminho string, query url.Values) (string, error) {
	if !strings.HasPrefix(caminho, "/") {
		caminho = "/" + caminho
	}
	u, err := url.Parse(c.URLBase + caminho)
	if err != nil {
		return "", fmt.Errorf("URL inválida (%s%s): %w", c.URLBase, caminho, err)
	}
	if len(query) > 0 {
		u.RawQuery = query.Encode()
	}
	return u.String(), nil
}

func executarRequisicao[T any](
	ctx context.Context,
	c *ClienteHTTP,
	metodo string,
	caminho string,
	query url.Values,
	corpo any,
) (RespostaAPI[T], error) {
	var zero RespostaAPI[T]

	urlCompleta, err := c.montarURL(caminho, query)
	if err != nil {
		return zero, &ErroConexao{URL: c.URLBase + caminho, Mensagem: err.Error(), Causa: err}
	}

	var leitorCorpo io.Reader
	if corpo != nil {
		dadosJSON, errMarshal := json.Marshal(corpo)
		if errMarshal != nil {
			return zero, fmt.Errorf("falha ao serializar JSON da requisição: %w", errMarshal)
		}
		leitorCorpo = bytes.NewReader(dadosJSON)
	}

	req, err := http.NewRequestWithContext(ctx, metodo, urlCompleta, leitorCorpo)
	if err != nil {
		return zero, &ErroConexao{
			URL:      urlCompleta,
			Mensagem: fmt.Sprintf("erro ao criar requisição HTTP: %v", err),
			Causa:    err,
		}
	}

	reqIDEnviado := c.proximoRequestID()
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Request-ID", reqIDEnviado)
	if corpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	inicio := time.Now()
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return zero, &ErroConexao{
			URL: urlCompleta,
			Mensagem: fmt.Sprintf(
				"não foi possível conectar ao servidor em %s (%v). Verifique se o servidor está ativo.",
				urlCompleta,
				err,
			),
			Causa: err,
		}
	}
	defer resp.Body.Close()

	duracao := time.Since(inicio)
	reqIDResp := resp.Header.Get("X-Request-ID")
	if reqIDResp == "" {
		reqIDResp = reqIDEnviado
	}

	meta := MetadadosResposta{
		Status:    resp.StatusCode,
		RequestID: reqIDResp,
		Location:  resp.Header.Get("Location"),
		Duracao:   duracao,
	}

	if resp.StatusCode == http.StatusNoContent {
		return RespostaAPI[T]{Meta: meta}, nil
	}

	bruto, err := io.ReadAll(resp.Body)
	if err != nil {
		return zero, &ErroConexao{
			URL:      urlCompleta,
			Mensagem: fmt.Sprintf("erro ao ler corpo da resposta HTTP %d: %v", resp.StatusCode, err),
			Causa:    err,
		}
	}

	if resp.StatusCode >= 400 {
		return zero, interpretarErroAPI(resp.StatusCode, bruto, reqIDResp, metodo, caminho)
	}

	var resultado T
	if len(bytes.TrimSpace(bruto)) > 0 {
		if err := json.Unmarshal(bruto, &resultado); err != nil {
			return zero, &ErroConexao{
				URL:      urlCompleta,
				Mensagem: fmt.Sprintf("resposta HTTP %d não contém JSON compatível: %v", resp.StatusCode, err),
				Causa:    err,
			}
		}
	}

	return RespostaAPI[T]{Dados: resultado, Meta: meta}, nil
}

func interpretarErroAPI(status int, bruto []byte, reqID, metodo, caminho string) *ErroAPI {
	var envelope ErroSaida
	if len(bytes.TrimSpace(bruto)) > 0 && json.Unmarshal(bruto, &envelope) == nil && envelope.Erro.Codigo != "" {
		return &ErroAPI{
			Status:    status,
			Codigo:    envelope.Erro.Codigo,
			Mensagem:  envelope.Erro.Mensagem,
			Detalhes:  envelope.Erro.Detalhes,
			RequestID: reqID,
			Metodo:    metodo,
			Caminho:   caminho,
		}
	}

	mensagem := strings.TrimSpace(string(bruto))
	if mensagem == "" {
		mensagem = fmt.Sprintf("Falha HTTP %d sem detalhes retornados pelo servidor.", status)
	}

	return &ErroAPI{
		Status:    status,
		Codigo:    fmt.Sprintf("HTTP_%d", status),
		Mensagem:  mensagem,
		RequestID: reqID,
		Metodo:    metodo,
		Caminho:   caminho,
	}
}
