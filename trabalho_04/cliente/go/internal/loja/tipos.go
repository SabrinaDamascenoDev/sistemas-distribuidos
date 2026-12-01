package loja

import "time"

var TamanhosValidos = []string{"PP", "P", "M", "G", "GG", "XG"}

type ObjetoInfo struct {
	Nome      string `json:"nome"`
	Href      string `json:"href"`
	Descricao string `json:"descricao"`
}

type RaizSaida struct {
	Servico             string       `json:"servico"`
	Versao              string       `json:"versao"`
	ObjetosDistribuidos []ObjetoInfo `json:"objetos_distribuidos"`
	Documentacao        string       `json:"documentacao"`
	ContratoOpenAPI     string       `json:"contrato_openapi"`
}

type SaudeSaida struct {
	Status string `json:"status"`
}

type CamisetaEntrada struct {
	Nome              string  `json:"nome"`
	Preco             float64 `json:"preco"`
	Tamanho           string  `json:"tamanho"`
	QuantidadeInicial int     `json:"quantidade_inicial,omitempty"`
}

type CalcaEntrada struct {
	Nome              string  `json:"nome"`
	Preco             float64 `json:"preco"`
	Material          string  `json:"material"`
	QuantidadeInicial int     `json:"quantidade_inicial,omitempty"`
}

type PecaAtualizacao struct {
	Nome     *string  `json:"nome,omitempty"`
	Preco    *float64 `json:"preco,omitempty"`
	Tamanho  *string  `json:"tamanho,omitempty"`
	Material *string  `json:"material,omitempty"`
}

type PecaSaida struct {
	IDPeca   int     `json:"id_peca"`
	Tipo     string  `json:"tipo"`
	Nome     string  `json:"nome"`
	Preco    float64 `json:"preco"`
	Tamanho  *string `json:"tamanho,omitempty"`
	Material *string `json:"material,omitempty"`
	Href     string  `json:"href"`
}

type MovimentacaoEstoque struct {
	Quantidade int `json:"quantidade"`
}

type ItemEstoqueSaida struct {
	Peca       PecaSaida `json:"peca"`
	Quantidade int       `json:"quantidade"`
	Subtotal   float64   `json:"subtotal"`
	Disponivel bool      `json:"disponivel"`
	Href       string    `json:"href"`
}

type EstoqueSaida struct {
	Itens      []ItemEstoqueSaida `json:"itens"`
	TotalItens int                `json:"total_itens"`
	TotalPecas int                `json:"total_pecas"`
	ValorTotal float64            `json:"valor_total"`
}

type VendaEntrada struct {
	IDPeca     int `json:"id_peca"`
	Quantidade int `json:"quantidade"`
}

type VendaSaida struct {
	IDVenda       int       `json:"id_venda"`
	PecaRoupa     PecaSaida `json:"peca_roupa"`
	Quantidade    int       `json:"quantidade"`
	PrecoUnitario float64   `json:"preco_unitario"`
	Total         float64   `json:"total"`
	DataHora      string    `json:"data_hora"`
	Status        string    `json:"status"`
	Href          string    `json:"href"`
}

type ResumoPorTipo struct {
	Vendas      int     `json:"vendas"`
	Pecas       int     `json:"pecas"`
	Faturamento float64 `json:"faturamento"`
}

type ResumoVendas struct {
	TotalVendas      int                      `json:"total_vendas"`
	VendasCanceladas int                      `json:"vendas_canceladas"`
	PecasVendidas    int                      `json:"pecas_vendidas"`
	Faturamento      float64                  `json:"faturamento"`
	TicketMedio      float64                  `json:"ticket_medio"`
	PorTipo          map[string]ResumoPorTipo `json:"por_tipo"`
}

type DetalheErro struct {
	Codigo   string           `json:"codigo"`
	Mensagem string           `json:"mensagem"`
	Detalhes []map[string]any `json:"detalhes,omitempty"`
}

type ErroSaida struct {
	Erro DetalheErro `json:"erro"`
}

type MetadadosResposta struct {
	Status    int
	RequestID string
	Location  string
	Duracao   time.Duration
}

type RespostaAPI[T any] struct {
	Dados T
	Meta  MetadadosResposta
}
