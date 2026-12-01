package ui

import (
	"context"
	"errors"
	"fmt"

	"loja-cliente-go/internal/loja"
)

func titulo(texto string) {
	fmt.Printf("\n==================== %s ====================\n", texto)
}

func demonstrarErroEsperado(descricao string, chamada func() error) error {
	fmt.Printf("\n-> Testando erro esperado: %s\n", descricao)
	err := chamada()
	if err == nil {
		fmt.Println("  AVISO: a chamada teve sucesso, mas era esperado um erro.")
		return nil
	}

	var erroAPI *loja.ErroAPI
	if errors.As(err, &erroAPI) {
		ImprimirErro(erroAPI)
		return nil
	}
	return err
}

func ExecutarDemo(ctx context.Context, cliente *loja.LojaCliente) error {
	fmt.Println("================================================================")
	fmt.Println(" Cliente Go — Demonstração Completa da Loja de Roupas")
	fmt.Printf(" Servidor alvo : %s\n", cliente.HTTP.URLBase)
	fmt.Printf(" Prefixo ReqID : %s\n", cliente.HTTP.PrefixoRequestID)
	fmt.Println("================================================================")

	titulo("1. Descoberta (GET /) e Saúde (GET /saude)")
	raiz, err := cliente.DescobrirObjetos(ctx)
	if err != nil {
		return err
	}
	ImprimirRaiz(raiz.Dados, raiz.Meta)

	saude, err := cliente.VerificarSaude(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("\nSaúde do servidor: status=%s %s\n", saude.Dados.Status, FormatarMeta(saude.Meta))

	titulo("2. Objeto Distribuído: Catalogo (/pecas)")
	camiseta, err := cliente.Catalogo.AdicionarCamiseta(ctx, loja.CamisetaEntrada{
		Nome:              "Camiseta Básica Go",
		Preco:             75.00,
		Tamanho:           "G",
		QuantidadeInicial: 8,
	})
	if err != nil {
		return err
	}
	fmt.Printf("Cadastrada: %s %s\n", FormatarPeca(camiseta.Dados), FormatarMeta(camiseta.Meta))

	calca, err := cliente.Catalogo.AdicionarCalca(ctx, loja.CalcaEntrada{
		Nome:              "Calça Sarja Go",
		Preco:             159.90,
		Material:          "Sarja",
		QuantidadeInicial: 5,
	})
	if err != nil {
		return err
	}
	fmt.Printf("Cadastrada: %s %s\n", FormatarPeca(calca.Dados), FormatarMeta(calca.Meta))

	idCamiseta := camiseta.Dados.IDPeca
	idCalca := calca.Dados.IDPeca

	todas, err := cliente.Catalogo.ListarPecas(ctx, "")
	if err != nil {
		return err
	}
	fmt.Println()
	ImprimirListaPecas(todas.Dados, todas.Meta)

	apenasCalcas, err := cliente.Catalogo.ListarPecas(ctx, "calca")
	if err != nil {
		return err
	}
	fmt.Println()
	ImprimirListaPecas(apenasCalcas.Dados, apenasCalcas.Meta)

	consulta, err := cliente.Catalogo.ConsultarPeca(ctx, idCamiseta)
	if err != nil {
		return err
	}
	fmt.Printf("\nConsulta individual: %s %s\n", FormatarPeca(consulta.Dados), FormatarMeta(consulta.Meta))

	novoPreco := 69.90
	atualizada, err := cliente.Catalogo.AtualizarPeca(ctx, idCamiseta, loja.PecaAtualizacao{
		Preco: &novoPreco,
	})
	if err != nil {
		return err
	}
	fmt.Printf("Após PATCH de preço: %s %s\n", FormatarPeca(atualizada.Dados), FormatarMeta(atualizada.Meta))

	if err := demonstrarErroEsperado("422 VALIDACAO — camiseta com nome vazio, preço negativo e tamanho inválido", func() error {
		_, errChamada := cliente.Catalogo.AdicionarCamiseta(ctx, loja.CamisetaEntrada{
			Nome:    "",
			Preco:   -10,
			Tamanho: "XXL",
		})
		return errChamada
	}); err != nil {
		return err
	}

	materialInvalido := "Linho"
	if err := demonstrarErroEsperado("422 DADOS_INVALIDOS — enviar 'material' em uma camiseta", func() error {
		_, errChamada := cliente.Catalogo.AtualizarPeca(ctx, idCamiseta, loja.PecaAtualizacao{
			Material: &materialInvalido,
		})
		return errChamada
	}); err != nil {
		return err
	}

	titulo("3. Objeto Distribuído: Estoque (/estoque)")
	entrada, err := cliente.Estoque.Entrada(ctx, idCalca, 2)
	if err != nil {
		return err
	}
	fmt.Printf("Entrada (+2 na calça): %s %s\n", FormatarItemEstoque(entrada.Dados), FormatarMeta(entrada.Meta))

	saida, err := cliente.Estoque.Saida(ctx, idCalca, 1)
	if err != nil {
		return err
	}
	fmt.Printf("Saída manual (-1 na calça): %s %s\n", FormatarItemEstoque(saida.Dados), FormatarMeta(saida.Meta))

	estoqueAtual, err := cliente.Estoque.ConsultarEstoque(ctx, true)
	if err != nil {
		return err
	}
	fmt.Println()
	ImprimirEstoque(estoqueAtual.Dados, estoqueAtual.Meta)

	titulo("4. Objeto Distribuído: Vendas (/vendas)")
	venda1, err := cliente.Vendas.RegistrarVenda(ctx, idCamiseta, 2)
	if err != nil {
		return err
	}
	fmt.Printf("Registrada: %s %s\n", FormatarVenda(venda1.Dados), FormatarMeta(venda1.Meta))

	venda2, err := cliente.Vendas.RegistrarVenda(ctx, idCalca, 1)
	if err != nil {
		return err
	}
	fmt.Printf("Registrada: %s %s\n", FormatarVenda(venda2.Dados), FormatarMeta(venda2.Meta))

	precoReajustado := 95.00
	reajustada, err := cliente.Catalogo.AtualizarPeca(ctx, idCamiseta, loja.PecaAtualizacao{
		Preco: &precoReajustado,
	})
	if err != nil {
		return err
	}
	fmt.Printf("\nNovo preço da camiseta no catálogo: %s\n", FormatarPeca(reajustada.Dados))
	venda1Reconsultada, err := cliente.Vendas.ConsultarVenda(ctx, venda1.Dados.IDVenda)
	if err != nil {
		return err
	}
	fmt.Printf("Venda #%d mantém preço congelado: %s\n", venda1.Dados.IDVenda, FormatarVenda(venda1Reconsultada.Dados))

	if err := demonstrarErroEsperado("409 ESTOQUE_INSUFICIENTE — vender mais unidades do que há no estoque", func() error {
		_, errChamada := cliente.Vendas.RegistrarVenda(ctx, idCalca, 999)
		return errChamada
	}); err != nil {
		return err
	}

	if err := demonstrarErroEsperado("404 NAO_ENCONTRADO — vender peça inexistente", func() error {
		_, errChamada := cliente.Vendas.RegistrarVenda(ctx, 999999, 1)
		return errChamada
	}); err != nil {
		return err
	}

	cancelada, err := cliente.Vendas.CancelarVenda(ctx, venda1.Dados.IDVenda)
	if err != nil {
		return err
	}
	fmt.Printf("\nVenda cancelada: %s %s\n", FormatarVenda(cancelada.Dados), FormatarMeta(cancelada.Meta))

	if err := demonstrarErroEsperado("409 OPERACAO_INVALIDA — cancelar a mesma venda duas vezes", func() error {
		_, errChamada := cliente.Vendas.CancelarVenda(ctx, venda1.Dados.IDVenda)
		return errChamada
	}); err != nil {
		return err
	}

	itemAposEstorno, err := cliente.Estoque.ConsultarItem(ctx, idCamiseta)
	if err != nil {
		return err
	}
	fmt.Printf("\nEstoque da camiseta após cancelamento: %s %s\n",
		FormatarItemEstoque(itemAposEstorno.Dados), FormatarMeta(itemAposEstorno.Meta))

	historico, err := cliente.Vendas.ListarVendas(ctx, 0, "")
	if err != nil {
		return err
	}
	fmt.Println()
	ImprimirListaVendas(historico.Dados, historico.Meta)

	resumo, err := cliente.Vendas.Resumo(ctx)
	if err != nil {
		return err
	}
	fmt.Println()
	ImprimirResumoVendas(resumo.Dados, resumo.Meta)

	titulo("5. Remoção de Peça (DELETE /pecas/{id_peca})")
	temporaria, err := cliente.Catalogo.AdicionarCamiseta(ctx, loja.CamisetaEntrada{
		Nome:              "Camiseta Temporária Go",
		Preco:             39.90,
		Tamanho:           "P",
		QuantidadeInicial: 1,
	})
	if err != nil {
		return err
	}
	fmt.Printf("Criada para teste de remoção: %s\n", FormatarPeca(temporaria.Dados))

	remocao, err := cliente.Catalogo.RemoverPeca(ctx, temporaria.Dados.IDPeca)
	if err != nil {
		return err
	}
	fmt.Printf("Removida com sucesso %s\n", FormatarMeta(remocao.Meta))

	fmt.Println("\nDemonstração em Go finalizada com sucesso!")
	return nil
}
