package loja

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

type ProxyCatalogo struct {
	http        *ClienteHTTP
	caminhoBase string
}

func (p *ProxyCatalogo) DefinirCaminhoBase(caminho string) {
	if caminho != "" {
		p.caminhoBase = caminho
	}
}

func (p *ProxyCatalogo) ListarPecas(ctx context.Context, tipo string) (RespostaAPI[[]PecaSaida], error) {
	query := url.Values{}
	if tipo != "" {
		query.Set("tipo", tipo)
	}
	return executarRequisicao[[]PecaSaida](ctx, p.http, http.MethodGet, p.caminhoBase, query, nil)
}

func (p *ProxyCatalogo) ConsultarPeca(ctx context.Context, idPeca int) (RespostaAPI[PecaSaida], error) {
	caminho := fmt.Sprintf("%s/%d", p.caminhoBase, idPeca)
	return executarRequisicao[PecaSaida](ctx, p.http, http.MethodGet, caminho, nil, nil)
}

func (p *ProxyCatalogo) AdicionarCamiseta(ctx context.Context, entrada CamisetaEntrada) (RespostaAPI[PecaSaida], error) {
	return executarRequisicao[PecaSaida](ctx, p.http, http.MethodPost, p.caminhoBase+"/camisetas", nil, entrada)
}

func (p *ProxyCatalogo) AdicionarCalca(ctx context.Context, entrada CalcaEntrada) (RespostaAPI[PecaSaida], error) {
	return executarRequisicao[PecaSaida](ctx, p.http, http.MethodPost, p.caminhoBase+"/calcas", nil, entrada)
}

func (p *ProxyCatalogo) AtualizarPeca(ctx context.Context, idPeca int, campos PecaAtualizacao) (RespostaAPI[PecaSaida], error) {
	caminho := fmt.Sprintf("%s/%d", p.caminhoBase, idPeca)
	return executarRequisicao[PecaSaida](ctx, p.http, http.MethodPatch, caminho, nil, campos)
}

func (p *ProxyCatalogo) RemoverPeca(ctx context.Context, idPeca int) (RespostaAPI[struct{}], error) {
	caminho := fmt.Sprintf("%s/%d", p.caminhoBase, idPeca)
	return executarRequisicao[struct{}](ctx, p.http, http.MethodDelete, caminho, nil, nil)
}

type ProxyEstoque struct {
	http        *ClienteHTTP
	caminhoBase string
}

func (p *ProxyEstoque) DefinirCaminhoBase(caminho string) {
	if caminho != "" {
		p.caminhoBase = caminho
	}
}

func (p *ProxyEstoque) ConsultarEstoque(ctx context.Context, apenasDisponiveis bool) (RespostaAPI[EstoqueSaida], error) {
	query := url.Values{}
	if apenasDisponiveis {
		query.Set("apenas_disponiveis", "true")
	}
	return executarRequisicao[EstoqueSaida](ctx, p.http, http.MethodGet, p.caminhoBase, query, nil)
}

func (p *ProxyEstoque) ConsultarItem(ctx context.Context, idPeca int) (RespostaAPI[ItemEstoqueSaida], error) {
	caminho := fmt.Sprintf("%s/%d", p.caminhoBase, idPeca)
	return executarRequisicao[ItemEstoqueSaida](ctx, p.http, http.MethodGet, caminho, nil, nil)
}

func (p *ProxyEstoque) Entrada(ctx context.Context, idPeca, quantidade int) (RespostaAPI[ItemEstoqueSaida], error) {
	caminho := fmt.Sprintf("%s/%d/entrada", p.caminhoBase, idPeca)
	corpo := MovimentacaoEstoque{Quantidade: quantidade}
	return executarRequisicao[ItemEstoqueSaida](ctx, p.http, http.MethodPost, caminho, nil, corpo)
}

func (p *ProxyEstoque) Saida(ctx context.Context, idPeca, quantidade int) (RespostaAPI[ItemEstoqueSaida], error) {
	caminho := fmt.Sprintf("%s/%d/saida", p.caminhoBase, idPeca)
	corpo := MovimentacaoEstoque{Quantidade: quantidade}
	return executarRequisicao[ItemEstoqueSaida](ctx, p.http, http.MethodPost, caminho, nil, corpo)
}

type ProxyVendas struct {
	http        *ClienteHTTP
	caminhoBase string
}

func (p *ProxyVendas) DefinirCaminhoBase(caminho string) {
	if caminho != "" {
		p.caminhoBase = caminho
	}
}

func (p *ProxyVendas) RegistrarVenda(ctx context.Context, idPeca, quantidade int) (RespostaAPI[VendaSaida], error) {
	corpo := VendaEntrada{IDPeca: idPeca, Quantidade: quantidade}
	return executarRequisicao[VendaSaida](ctx, p.http, http.MethodPost, p.caminhoBase, nil, corpo)
}

func (p *ProxyVendas) ListarVendas(ctx context.Context, idPeca int, status string) (RespostaAPI[[]VendaSaida], error) {
	query := url.Values{}
	if idPeca > 0 {
		query.Set("id_peca", strconv.Itoa(idPeca))
	}
	if status != "" {
		query.Set("status", status)
	}
	return executarRequisicao[[]VendaSaida](ctx, p.http, http.MethodGet, p.caminhoBase, query, nil)
}

func (p *ProxyVendas) ConsultarVenda(ctx context.Context, idVenda int) (RespostaAPI[VendaSaida], error) {
	caminho := fmt.Sprintf("%s/%d", p.caminhoBase, idVenda)
	return executarRequisicao[VendaSaida](ctx, p.http, http.MethodGet, caminho, nil, nil)
}

func (p *ProxyVendas) CancelarVenda(ctx context.Context, idVenda int) (RespostaAPI[VendaSaida], error) {
	caminho := fmt.Sprintf("%s/%d/cancelar", p.caminhoBase, idVenda)
	return executarRequisicao[VendaSaida](ctx, p.http, http.MethodPost, caminho, nil, nil)
}

func (p *ProxyVendas) Resumo(ctx context.Context) (RespostaAPI[ResumoVendas], error) {
	return executarRequisicao[ResumoVendas](ctx, p.http, http.MethodGet, p.caminhoBase+"/resumo", nil, nil)
}

type LojaCliente struct {
	HTTP     *ClienteHTTP
	Catalogo *ProxyCatalogo
	Estoque  *ProxyEstoque
	Vendas   *ProxyVendas
}

func NovoLojaCliente(opcoes OpcoesClienteHTTP) *LojaCliente {
	httpCli := NovoClienteHTTP(opcoes)
	return &LojaCliente{
		HTTP:     httpCli,
		Catalogo: &ProxyCatalogo{http: httpCli, caminhoBase: "/pecas"},
		Estoque:  &ProxyEstoque{http: httpCli, caminhoBase: "/estoque"},
		Vendas:   &ProxyVendas{http: httpCli, caminhoBase: "/vendas"},
	}
}

func (c *LojaCliente) DescobrirObjetos(ctx context.Context) (RespostaAPI[RaizSaida], error) {
	resp, err := executarRequisicao[RaizSaida](ctx, c.HTTP, http.MethodGet, "/", nil, nil)
	if err != nil {
		return resp, err
	}

	for _, obj := range resp.Dados.ObjetosDistribuidos {
		switch obj.Nome {
		case "Catalogo":
			c.Catalogo.DefinirCaminhoBase(obj.Href)
		case "Estoque":
			c.Estoque.DefinirCaminhoBase(obj.Href)
		case "Vendas":
			c.Vendas.DefinirCaminhoBase(obj.Href)
		}
	}

	return resp, nil
}

func (c *LojaCliente) VerificarSaude(ctx context.Context) (RespostaAPI[SaudeSaida], error) {
	return executarRequisicao[SaudeSaida](ctx, c.HTTP, http.MethodGet, "/saude", nil, nil)
}
