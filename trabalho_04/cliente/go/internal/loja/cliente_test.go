package loja_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"loja-cliente-go/internal/loja"
	"loja-cliente-go/internal/ui"
)

type servidorSimulado struct {
	mu          sync.Mutex
	pecas       map[int]loja.PecaSaida
	quantidades map[int]int
	vendas      map[int]loja.VendaSaida
	proxPecaID  int
	proxVendaID int
	requestIDs  []string
}

func novoServidorSimulado() (*httptest.Server, *servidorSimulado) {
	s := &servidorSimulado{
		pecas:       make(map[int]loja.PecaSaida),
		quantidades: make(map[int]int),
		vendas:      make(map[int]loja.VendaSaida),
		proxPecaID:  1,
		proxVendaID: 1,
	}
	return httptest.NewServer(http.HandlerFunc(s.atender)), s
}

func arredondar(v float64) float64 {
	return math.Round(v*100) / 100
}

func responderJSON(w http.ResponseWriter, status int, reqID string, dados any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", reqID)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(dados)
}

func responderErro(w http.ResponseWriter, status int, reqID, codigo, mensagem string) {
	responderJSON(w, status, reqID, loja.ErroSaida{
		Erro: loja.DetalheErro{Codigo: codigo, Mensagem: mensagem},
	})
}

func tamanhoValido(t string) bool {
	for _, v := range loja.TamanhosValidos {
		if t == v {
			return true
		}
	}
	return false
}

func (s *servidorSimulado) montarItem(p loja.PecaSaida) loja.ItemEstoqueSaida {
	qtd := s.quantidades[p.IDPeca]
	return loja.ItemEstoqueSaida{
		Peca:       p,
		Quantidade: qtd,
		Subtotal:   arredondar(p.Preco * float64(qtd)),
		Disponivel: qtd > 0,
		Href:       fmt.Sprintf("/estoque/%d", p.IDPeca),
	}
}

func (s *servidorSimulado) atender(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	reqID := r.Header.Get("X-Request-ID")
	if reqID == "" {
		reqID = "srv-simulado"
	}
	s.requestIDs = append(s.requestIDs, reqID)

	path := r.URL.Path
	metodo := r.Method

	switch {
	case metodo == http.MethodGet && path == "/":
		responderJSON(w, http.StatusOK, reqID, loja.RaizSaida{
			Servico: "Loja de Roupas — Web Service REST",
			Versao:  "4.0.0",
			ObjetosDistribuidos: []loja.ObjetoInfo{
				{Nome: "Catalogo", Href: "/pecas", Descricao: "Peças"},
				{Nome: "Estoque", Href: "/estoque", Descricao: "Estoque"},
				{Nome: "Vendas", Href: "/vendas", Descricao: "Vendas"},
			},
			Documentacao:    "/docs",
			ContratoOpenAPI: "/openapi.json",
		})
		return

	case metodo == http.MethodGet && path == "/saude":
		responderJSON(w, http.StatusOK, reqID, loja.SaudeSaida{Status: "ok"})
		return

	case metodo == http.MethodPost && path == "/pecas/camisetas":
		var in loja.CamisetaEntrada
		_ = json.NewDecoder(r.Body).Decode(&in)
		tam := strings.ToUpper(strings.TrimSpace(in.Tamanho))
		if strings.TrimSpace(in.Nome) == "" || in.Preco <= 0 || !tamanhoValido(tam) {
			responderErro(w, http.StatusUnprocessableEntity, reqID, "VALIDACAO", "Requisição com dados inválidos.")
			return
		}
		id := s.proxPecaID
		s.proxPecaID++
		p := loja.PecaSaida{
			IDPeca:  id,
			Tipo:    "camiseta",
			Nome:    in.Nome,
			Preco:   in.Preco,
			Tamanho: &tam,
			Href:    fmt.Sprintf("/pecas/%d", id),
		}
		s.pecas[id] = p
		s.quantidades[id] = in.QuantidadeInicial
		w.Header().Set("Location", p.Href)
		responderJSON(w, http.StatusCreated, reqID, p)
		return

	case metodo == http.MethodPost && path == "/pecas/calcas":
		var in loja.CalcaEntrada
		_ = json.NewDecoder(r.Body).Decode(&in)
		id := s.proxPecaID
		s.proxPecaID++
		mat := in.Material
		p := loja.PecaSaida{
			IDPeca:   id,
			Tipo:     "calca",
			Nome:     in.Nome,
			Preco:    in.Preco,
			Material: &mat,
			Href:     fmt.Sprintf("/pecas/%d", id),
		}
		s.pecas[id] = p
		s.quantidades[id] = in.QuantidadeInicial
		w.Header().Set("Location", p.Href)
		responderJSON(w, http.StatusCreated, reqID, p)
		return

	case metodo == http.MethodGet && path == "/pecas":
		tipo := r.URL.Query().Get("tipo")
		lista := make([]loja.PecaSaida, 0, len(s.pecas))
		for id := 1; id < s.proxPecaID; id++ {
			if p, ok := s.pecas[id]; ok {
				if tipo == "" || p.Tipo == tipo {
					lista = append(lista, p)
				}
			}
		}
		responderJSON(w, http.StatusOK, reqID, lista)
		return

	case strings.HasPrefix(path, "/pecas/"):
		id, err := strconv.Atoi(strings.TrimPrefix(path, "/pecas/"))
		if err != nil {
			responderErro(w, http.StatusUnprocessableEntity, reqID, "VALIDACAO", "ID inválido.")
			return
		}
		p, ok := s.pecas[id]
		if !ok {
			responderErro(w, http.StatusNotFound, reqID, "NAO_ENCONTRADO", "Peça não encontrada.")
			return
		}
		switch metodo {
		case http.MethodGet:
			responderJSON(w, http.StatusOK, reqID, p)
		case http.MethodPatch:
			var patch loja.PecaAtualizacao
			_ = json.NewDecoder(r.Body).Decode(&patch)
			if p.Tipo == "camiseta" && patch.Material != nil {
				responderErro(w, http.StatusUnprocessableEntity, reqID, "DADOS_INVALIDOS", "Material não se aplica a camiseta.")
				return
			}
			if p.Tipo == "calca" && patch.Tamanho != nil {
				responderErro(w, http.StatusUnprocessableEntity, reqID, "DADOS_INVALIDOS", "Tamanho não se aplica a calça.")
				return
			}
			if patch.Nome != nil {
				p.Nome = *patch.Nome
			}
			if patch.Preco != nil {
				p.Preco = *patch.Preco
			}
			if patch.Tamanho != nil {
				tam := strings.ToUpper(*patch.Tamanho)
				p.Tamanho = &tam
			}
			if patch.Material != nil {
				mat := *patch.Material
				p.Material = &mat
			}
			s.pecas[id] = p
			responderJSON(w, http.StatusOK, reqID, p)
		case http.MethodDelete:
			delete(s.pecas, id)
			delete(s.quantidades, id)
			w.Header().Set("X-Request-ID", reqID)
			w.WriteHeader(http.StatusNoContent)
		}
		return

	case metodo == http.MethodGet && path == "/estoque":
		apenasDisp := r.URL.Query().Get("apenas_disponiveis") == "true"
		itens := make([]loja.ItemEstoqueSaida, 0)
		totalPecas := 0
		valorTotal := 0.0
		for id := 1; id < s.proxPecaID; id++ {
			if p, ok := s.pecas[id]; ok {
				item := s.montarItem(p)
				if apenasDisp && !item.Disponivel {
					continue
				}
				itens = append(itens, item)
				totalPecas += item.Quantidade
				valorTotal = arredondar(valorTotal + item.Subtotal)
			}
		}
		responderJSON(w, http.StatusOK, reqID, loja.EstoqueSaida{
			Itens:      itens,
			TotalItens: len(itens),
			TotalPecas: totalPecas,
			ValorTotal: valorTotal,
		})
		return

	case strings.HasPrefix(path, "/estoque/"):
		resto := strings.TrimPrefix(path, "/estoque/")
		partes := strings.Split(resto, "/")
		id, err := strconv.Atoi(partes[0])
		if err != nil {
			responderErro(w, http.StatusUnprocessableEntity, reqID, "VALIDACAO", "ID inválido.")
			return
		}
		p, ok := s.pecas[id]
		if !ok {
			responderErro(w, http.StatusNotFound, reqID, "NAO_ENCONTRADO", "Item não encontrado no estoque.")
			return
		}
		if len(partes) == 1 && metodo == http.MethodGet {
			responderJSON(w, http.StatusOK, reqID, s.montarItem(p))
			return
		}
		if len(partes) == 2 && metodo == http.MethodPost {
			var mov loja.MovimentacaoEstoque
			_ = json.NewDecoder(r.Body).Decode(&mov)
			if partes[1] == "entrada" {
				s.quantidades[id] += mov.Quantidade
				responderJSON(w, http.StatusOK, reqID, s.montarItem(p))
				return
			}
			if partes[1] == "saida" {
				if mov.Quantidade > s.quantidades[id] {
					responderErro(w, http.StatusConflict, reqID, "ESTOQUE_INSUFICIENTE", "Estoque insuficiente.")
					return
				}
				s.quantidades[id] -= mov.Quantidade
				responderJSON(w, http.StatusOK, reqID, s.montarItem(p))
				return
			}
		}

	case metodo == http.MethodGet && path == "/vendas/resumo":
		porTipo := make(map[string]loja.ResumoPorTipo)
		totalVendas, canceladas, pecasVendidas := 0, 0, 0
		faturamento := 0.0
		for _, v := range s.vendas {
			if v.Status == "cancelada" {
				canceladas++
				continue
			}
			totalVendas++
			pecasVendidas += v.Quantidade
			faturamento = arredondar(faturamento + v.Total)
			entry := porTipo[v.PecaRoupa.Tipo]
			entry.Vendas++
			entry.Pecas += v.Quantidade
			entry.Faturamento = arredondar(entry.Faturamento + v.Total)
			porTipo[v.PecaRoupa.Tipo] = entry
		}
		ticket := 0.0
		if totalVendas > 0 {
			ticket = arredondar(faturamento / float64(totalVendas))
		}
		responderJSON(w, http.StatusOK, reqID, loja.ResumoVendas{
			TotalVendas:      totalVendas,
			VendasCanceladas: canceladas,
			PecasVendidas:    pecasVendidas,
			Faturamento:      faturamento,
			TicketMedio:      ticket,
			PorTipo:          porTipo,
		})
		return

	case path == "/vendas" && metodo == http.MethodPost:
		var in loja.VendaEntrada
		_ = json.NewDecoder(r.Body).Decode(&in)
		p, ok := s.pecas[in.IDPeca]
		if !ok {
			responderErro(w, http.StatusNotFound, reqID, "NAO_ENCONTRADO", "Peça não encontrada.")
			return
		}
		if in.Quantidade > s.quantidades[in.IDPeca] {
			responderErro(w, http.StatusConflict, reqID, "ESTOQUE_INSUFICIENTE", "Estoque insuficiente.")
			return
		}
		s.quantidades[in.IDPeca] -= in.Quantidade
		idVenda := s.proxVendaID
		s.proxVendaID++
		venda := loja.VendaSaida{
			IDVenda:       idVenda,
			PecaRoupa:     p,
			Quantidade:    in.Quantidade,
			PrecoUnitario: p.Preco,
			Total:         arredondar(p.Preco * float64(in.Quantidade)),
			DataHora:      "2026-12-01T18:30:00-03:00",
			Status:        "concluida",
			Href:          fmt.Sprintf("/vendas/%d", idVenda),
		}
		s.vendas[idVenda] = venda
		w.Header().Set("Location", venda.Href)
		responderJSON(w, http.StatusCreated, reqID, venda)
		return

	case path == "/vendas" && metodo == http.MethodGet:
		idPecaFiltro, _ := strconv.Atoi(r.URL.Query().Get("id_peca"))
		statusFiltro := r.URL.Query().Get("status")
		lista := make([]loja.VendaSaida, 0)
		for id := 1; id < s.proxVendaID; id++ {
			if v, ok := s.vendas[id]; ok {
				if idPecaFiltro > 0 && v.PecaRoupa.IDPeca != idPecaFiltro {
					continue
				}
				if statusFiltro != "" && v.Status != statusFiltro {
					continue
				}
				lista = append(lista, v)
			}
		}
		responderJSON(w, http.StatusOK, reqID, lista)
		return

	case strings.HasPrefix(path, "/vendas/"):
		resto := strings.TrimPrefix(path, "/vendas/")
		partes := strings.Split(resto, "/")
		idVenda, err := strconv.Atoi(partes[0])
		if err != nil {
			responderErro(w, http.StatusUnprocessableEntity, reqID, "VALIDACAO", "ID inválido.")
			return
		}
		v, ok := s.vendas[idVenda]
		if !ok {
			responderErro(w, http.StatusNotFound, reqID, "NAO_ENCONTRADO", "Venda não encontrada.")
			return
		}
		if len(partes) == 1 && metodo == http.MethodGet {
			responderJSON(w, http.StatusOK, reqID, v)
			return
		}
		if len(partes) == 2 && partes[1] == "cancelar" && metodo == http.MethodPost {
			if v.Status == "cancelada" {
				responderErro(w, http.StatusConflict, reqID, "OPERACAO_INVALIDA", "Venda já cancelada.")
				return
			}
			v.Status = "cancelada"
			s.vendas[idVenda] = v
			if _, existe := s.pecas[v.PecaRoupa.IDPeca]; existe {
				s.quantidades[v.PecaRoupa.IDPeca] += v.Quantidade
			}
			responderJSON(w, http.StatusOK, reqID, v)
			return
		}
	}

	responderErro(w, http.StatusNotFound, reqID, "NAO_ENCONTRADO", "Rota não encontrada.")
}

func TestDescobertaERequestID(t *testing.T) {
	srv, estado := novoServidorSimulado()
	defer srv.Close()

	cliente := loja.NovoLojaCliente(loja.OpcoesClienteHTTP{
		URLBase:          srv.URL,
		PrefixoRequestID: "teste-go",
	})

	ctx := context.Background()
	raiz, err := cliente.DescobrirObjetos(ctx)
	if err != nil {
		t.Fatalf("esperava sucesso em GET /, obtive erro: %v", err)
	}
	if raiz.Meta.Status != http.StatusOK || raiz.Meta.RequestID != "teste-go-1" {
		t.Fatalf("metadados inesperados: %+v", raiz.Meta)
	}
	if len(raiz.Dados.ObjetosDistribuidos) != 3 {
		t.Fatalf("esperava 3 objetos distribuídos, obtive %d", len(raiz.Dados.ObjetosDistribuidos))
	}

	saude, err := cliente.VerificarSaude(ctx)
	if err != nil {
		t.Fatalf("esperava sucesso em GET /saude, obtive erro: %v", err)
	}
	if saude.Dados.Status != "ok" || saude.Meta.RequestID != "teste-go-2" {
		t.Fatalf("saúde inesperada: %+v %+v", saude.Dados, saude.Meta)
	}
	if len(estado.requestIDs) < 2 || estado.requestIDs[0] != "teste-go-1" {
		t.Fatalf("X-Request-ID não foi propagado ao servidor: %v", estado.requestIDs)
	}
}

func TestFluxoCompletoDemo(t *testing.T) {
	srv, _ := novoServidorSimulado()
	defer srv.Close()

	cliente := loja.NovoLojaCliente(loja.OpcoesClienteHTTP{
		URLBase:          srv.URL,
		PrefixoRequestID: "demo-go",
	})

	ctx := context.Background()
	if err := ui.ExecutarDemo(ctx, cliente); err != nil {
		t.Fatalf("ExecutarDemo falhou: %v", err)
	}

	vendas, err := cliente.Vendas.ListarVendas(ctx, 0, "concluida")
	if err != nil {
		t.Fatalf("erro ao listar vendas concluídas: %v", err)
	}
	if len(vendas.Dados) != 1 || vendas.Dados[0].PecaRoupa.Tipo != "calca" {
		t.Fatalf("esperava 1 venda concluída de calça, obtive: %+v", vendas.Dados)
	}
}

func TestErrosTipadosEConexao(t *testing.T) {
	srv, _ := novoServidorSimulado()
	defer srv.Close()

	ctx := context.Background()
	cliente := loja.NovoLojaCliente(loja.OpcoesClienteHTTP{URLBase: srv.URL})

	_, err := cliente.Catalogo.ConsultarPeca(ctx, 9999)
	var erroAPI *loja.ErroAPI
	if !errors.As(err, &erroAPI) || erroAPI.Status != 404 || erroAPI.Codigo != "NAO_ENCONTRADO" {
		t.Fatalf("esperava ErroAPI 404 NAO_ENCONTRADO, obtive: %v", err)
	}

	clienteInacessivel := loja.NovoLojaCliente(loja.OpcoesClienteHTTP{
		URLBase: "http://127.0.0.1:1",
		Timeout: 500 * time.Millisecond,
	})
	_, err = clienteInacessivel.VerificarSaude(ctx)
	var erroConexao *loja.ErroConexao
	if !errors.As(err, &erroConexao) {
		t.Fatalf("esperava ErroConexao, obtive: %v", err)
	}
}
