package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"loja-cliente-go/internal/loja"
)

func FormatarMoeda(valor float64) string {
	return "R$ " + strings.Replace(fmt.Sprintf("%.2f", valor), ".", ",", 1)
}

func FormatarMeta(meta loja.MetadadosResposta) string {
	durMs := float64(meta.Duracao.Microseconds()) / 1000.0
	partes := []string{
		fmt.Sprintf("HTTP %d", meta.Status),
		fmt.Sprintf("X-Request-ID: %s", meta.RequestID),
		fmt.Sprintf("%.1f ms", durMs),
	}
	if meta.Location != "" {
		partes = append(partes, fmt.Sprintf("Location: %s", meta.Location))
	}
	return "[" + strings.Join(partes, " | ") + "]"
}

func ImprimirRaiz(raiz loja.RaizSaida, meta loja.MetadadosResposta) {
	fmt.Printf("Serviço: %s (v%s) %s\n", raiz.Servico, raiz.Versao, FormatarMeta(meta))
	fmt.Printf("Documentação: %s | Contrato OpenAPI: %s\n", raiz.Documentacao, raiz.ContratoOpenAPI)
	fmt.Println("Objetos distribuídos registrados:")
	for _, obj := range raiz.ObjetosDistribuidos {
		fmt.Printf("  - %-10s %-10s :: %s\n", obj.Nome, obj.Href, obj.Descricao)
	}
}

func FormatarPeca(p loja.PecaSaida) string {
	detalhe := "-"
	if p.Tipo == "camiseta" && p.Tamanho != nil {
		detalhe = "tamanho=" + *p.Tamanho
	} else if p.Tipo == "calca" && p.Material != nil {
		detalhe = "material=" + *p.Material
	}
	return fmt.Sprintf("#%d [%s] %s | %s | %s | ref=%s",
		p.IDPeca, p.Tipo, p.Nome, FormatarMoeda(p.Preco), detalhe, p.Href)
}

func ImprimirListaPecas(pecas []loja.PecaSaida, meta loja.MetadadosResposta) {
	fmt.Printf("Catálogo (%d peça(s)) %s\n", len(pecas), FormatarMeta(meta))
	if len(pecas) == 0 {
		fmt.Println("  (nenhuma peça cadastrada)")
		return
	}
	for _, p := range pecas {
		fmt.Printf("  %s\n", FormatarPeca(p))
	}
}

func FormatarItemEstoque(item loja.ItemEstoqueSaida) string {
	status := "esgotado"
	if item.Disponivel {
		status = "disponível"
	}
	return fmt.Sprintf("#%d %s (%s) | qtd=%d (%s) | subtotal=%s | ref=%s",
		item.Peca.IDPeca, item.Peca.Nome, item.Peca.Tipo, item.Quantidade, status,
		FormatarMoeda(item.Subtotal), item.Href)
}

func ImprimirEstoque(estoque loja.EstoqueSaida, meta loja.MetadadosResposta) {
	fmt.Printf("Estoque (%d tipo(s), %d unidade(s), valor total %s) %s\n",
		estoque.TotalItens, estoque.TotalPecas, FormatarMoeda(estoque.ValorTotal), FormatarMeta(meta))
	if len(estoque.Itens) == 0 {
		fmt.Println("  (estoque vazio)")
		return
	}
	for _, item := range estoque.Itens {
		fmt.Printf("  %s\n", FormatarItemEstoque(item))
	}
}

func FormatarVenda(v loja.VendaSaida) string {
	return fmt.Sprintf("Venda #%d [%s] | peça=#%d %q | %d x %s = %s | data=%s | ref=%s",
		v.IDVenda, strings.ToUpper(v.Status), v.PecaRoupa.IDPeca, v.PecaRoupa.Nome,
		v.Quantidade, FormatarMoeda(v.PrecoUnitario), FormatarMoeda(v.Total), v.DataHora, v.Href)
}

func ImprimirListaVendas(vendas []loja.VendaSaida, meta loja.MetadadosResposta) {
	fmt.Printf("Vendas (%d registro(s)) %s\n", len(vendas), FormatarMeta(meta))
	if len(vendas) == 0 {
		fmt.Println("  (nenhuma venda registrada)")
		return
	}
	for _, v := range vendas {
		fmt.Printf("  %s\n", FormatarVenda(v))
	}
}

func ImprimirResumoVendas(r loja.ResumoVendas, meta loja.MetadadosResposta) {
	fmt.Printf("Resumo de Vendas %s\n", FormatarMeta(meta))
	fmt.Printf("  Vendas concluídas : %d\n", r.TotalVendas)
	fmt.Printf("  Vendas canceladas : %d\n", r.VendasCanceladas)
	fmt.Printf("  Peças vendidas    : %d\n", r.PecasVendidas)
	fmt.Printf("  Faturamento total : %s\n", FormatarMoeda(r.Faturamento))
	fmt.Printf("  Ticket médio      : %s\n", FormatarMoeda(r.TicketMedio))

	if len(r.PorTipo) > 0 {
		fmt.Println("  Por tipo de peça:")
		chaves := make([]string, 0, len(r.PorTipo))
		for k := range r.PorTipo {
			chaves = append(chaves, k)
		}
		sort.Strings(chaves)
		for _, tipo := range chaves {
			info := r.PorTipo[tipo]
			fmt.Printf("    - %s: %d venda(s), %d peça(s), %s\n",
				tipo, info.Vendas, info.Pecas, FormatarMoeda(info.Faturamento))
		}
	}
}

func ImprimirErro(err error) {
	if err == nil {
		return
	}

	var erroAPI *loja.ErroAPI
	if errors.As(err, &erroAPI) {
		fmt.Printf("  ERRO API [HTTP %d | %s | X-Request-ID: %s] %s %s\n",
			erroAPI.Status, erroAPI.Codigo, erroAPI.RequestID, erroAPI.Metodo, erroAPI.Caminho)
		fmt.Printf("  Mensagem: %s\n", erroAPI.Mensagem)
		if len(erroAPI.Detalhes) > 0 {
			if raw, marshalErr := json.Marshal(erroAPI.Detalhes); marshalErr == nil {
				fmt.Printf("  Detalhes: %s\n", string(raw))
			}
		}
		return
	}

	var erroConexao *loja.ErroConexao
	if errors.As(err, &erroConexao) {
		fmt.Printf("  ERRO DE CONEXÃO: %s\n", erroConexao.Mensagem)
		return
	}

	fmt.Printf("  ERRO: %v\n", err)
}
