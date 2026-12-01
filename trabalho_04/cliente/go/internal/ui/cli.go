package ui

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"loja-cliente-go/internal/loja"
)

func exibirMenu(urlBase string) {
	fmt.Println("\n================================================================")
	fmt.Printf(" Loja de Roupas — Cliente Go (%s)\n", urlBase)
	fmt.Println("================================================================")
	fmt.Println(" [Serviço]")
	fmt.Println("   1. Descobrir objetos distribuídos (GET /)")
	fmt.Println("   2. Verificar saúde do servidor (GET /saude)")
	fmt.Println(" [Objeto 1: Catalogo — /pecas]")
	fmt.Println("   3. Listar peças (com filtro opcional)")
	fmt.Println("   4. Consultar peça por ID")
	fmt.Println("   5. Cadastrar camiseta")
	fmt.Println("   6. Cadastrar calça")
	fmt.Println("   7. Atualizar peça (PATCH)")
	fmt.Println("   8. Remover peça (DELETE)")
	fmt.Println(" [Objeto 2: Estoque — /estoque]")
	fmt.Println("   9. Consultar estoque completo")
	fmt.Println("  10. Consultar estoque de uma peça")
	fmt.Println("  11. Entrada de estoque (repor unidades)")
	fmt.Println("  12. Saída manual de estoque (baixa)")
	fmt.Println(" [Objeto 3: Vendas — /vendas]")
	fmt.Println("  13. Registrar venda")
	fmt.Println("  14. Listar vendas (com filtros opcionais)")
	fmt.Println("  15. Consultar venda por ID")
	fmt.Println("  16. Cancelar venda (devolve ao estoque)")
	fmt.Println("  17. Resumo de faturamento")
	fmt.Println(" [Extras]")
	fmt.Println("  18. Executar demonstração completa automatizada")
	fmt.Println("   0. Sair")
	fmt.Println("----------------------------------------------------------------")
}

func lerLinha(scanner *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return "", false
	}
	return strings.TrimSpace(scanner.Text()), true
}

func lerInteiro(scanner *bufio.Scanner, prompt string, padrao *int) (int, error) {
	sufixo := ""
	if padrao != nil {
		sufixo = fmt.Sprintf(" [padrão %d]", *padrao)
	}
	bruto, ok := lerLinha(scanner, prompt+sufixo+": ")
	if !ok {
		return 0, io.EOF
	}
	if bruto == "" && padrao != nil {
		return *padrao, nil
	}
	valor, err := strconv.Atoi(bruto)
	if err != nil {
		return 0, fmt.Errorf("valor inválido: %q não é um número inteiro", bruto)
	}
	return valor, nil
}

func lerDecimal(scanner *bufio.Scanner, prompt string) (float64, error) {
	bruto, ok := lerLinha(scanner, prompt+": ")
	if !ok {
		return 0, io.EOF
	}
	normalizado := strings.Replace(bruto, ",", ".", 1)
	valor, err := strconv.ParseFloat(normalizado, 64)
	if err != nil {
		return 0, fmt.Errorf("valor inválido: %q não é um número decimal", bruto)
	}
	return valor, nil
}

func ExecutarMenuInterativo(ctx context.Context, cliente *loja.LojaCliente, entrada io.Reader) {
	scanner := bufio.NewScanner(entrada)

	if raiz, err := cliente.DescobrirObjetos(ctx); err == nil {
		fmt.Printf("Conectado a %s v%s %s\n", raiz.Dados.Servico, raiz.Dados.Versao, FormatarMeta(raiz.Meta))
	} else {
		fmt.Println("Aviso: não foi possível consultar GET / na inicialização.")
		ImprimirErro(err)
	}

	zero := 0
	for {
		exibirMenu(cliente.HTTP.URLBase)
		opcao, ok := lerLinha(scanner, "Escolha uma opção: ")
		if !ok {
			fmt.Println("\nEntrada encerrada. Saindo do cliente Go.")
			return
		}

		var err error
		switch opcao {
		case "1":
			var resp loja.RespostaAPI[loja.RaizSaida]
			resp, err = cliente.DescobrirObjetos(ctx)
			if err == nil {
				ImprimirRaiz(resp.Dados, resp.Meta)
			}

		case "2":
			var resp loja.RespostaAPI[loja.SaudeSaida]
			resp, err = cliente.VerificarSaude(ctx)
			if err == nil {
				fmt.Printf("Status: %s %s\n", resp.Dados.Status, FormatarMeta(resp.Meta))
			}

		case "3":
			filtro, okFiltro := lerLinha(scanner, "Filtrar tipo (camiseta / calca / Enter para todas): ")
			if !okFiltro {
				return
			}
			filtro = strings.ToLower(filtro)
			if filtro != "camiseta" && filtro != "calca" {
				filtro = ""
			}
			var resp loja.RespostaAPI[[]loja.PecaSaida]
			resp, err = cliente.Catalogo.ListarPecas(ctx, filtro)
			if err == nil {
				ImprimirListaPecas(resp.Dados, resp.Meta)
			}

		case "4":
			var id int
			id, err = lerInteiro(scanner, "ID da peça", nil)
			if err == nil {
				var resp loja.RespostaAPI[loja.PecaSaida]
				resp, err = cliente.Catalogo.ConsultarPeca(ctx, id)
				if err == nil {
					fmt.Printf("%s %s\n", FormatarPeca(resp.Dados), FormatarMeta(resp.Meta))
				}
			}

		case "5":
			nome, okNome := lerLinha(scanner, "Nome da camiseta: ")
			if !okNome {
				return
			}
			var preco float64
			preco, err = lerDecimal(scanner, "Preço (ex.: 89.90)")
			if err == nil {
				tamanho, okTam := lerLinha(scanner, fmt.Sprintf("Tamanho (%s): ", strings.Join(loja.TamanhosValidos, ", ")))
				if !okTam {
					return
				}
				var qtd int
				qtd, err = lerInteiro(scanner, "Quantidade inicial", &zero)
				if err == nil {
					var resp loja.RespostaAPI[loja.PecaSaida]
					resp, err = cliente.Catalogo.AdicionarCamiseta(ctx, loja.CamisetaEntrada{
						Nome:              nome,
						Preco:             preco,
						Tamanho:           tamanho,
						QuantidadeInicial: qtd,
					})
					if err == nil {
						fmt.Printf("Camiseta criada: %s %s\n", FormatarPeca(resp.Dados), FormatarMeta(resp.Meta))
					}
				}
			}

		case "6":
			nome, okNome := lerLinha(scanner, "Nome da calça: ")
			if !okNome {
				return
			}
			var preco float64
			preco, err = lerDecimal(scanner, "Preço (ex.: 120.50)")
			if err == nil {
				material, okMat := lerLinha(scanner, "Material (ex.: Denim): ")
				if !okMat {
					return
				}
				var qtd int
				qtd, err = lerInteiro(scanner, "Quantidade inicial", &zero)
				if err == nil {
					var resp loja.RespostaAPI[loja.PecaSaida]
					resp, err = cliente.Catalogo.AdicionarCalca(ctx, loja.CalcaEntrada{
						Nome:              nome,
						Preco:             preco,
						Material:          material,
						QuantidadeInicial: qtd,
					})
					if err == nil {
						fmt.Printf("Calça criada: %s %s\n", FormatarPeca(resp.Dados), FormatarMeta(resp.Meta))
					}
				}
			}

		case "7":
			var id int
			id, err = lerInteiro(scanner, "ID da peça a atualizar", nil)
			if err == nil {
				fmt.Println("Deixe em branco os campos que NÃO deseja alterar:")
				nome, ok1 := lerLinha(scanner, "  Novo nome: ")
				precoStr, ok2 := lerLinha(scanner, "  Novo preço: ")
				tamanho, ok3 := lerLinha(scanner, "  Novo tamanho (só camiseta): ")
				material, ok4 := lerLinha(scanner, "  Novo material (só calça): ")
				if !ok1 || !ok2 || !ok3 || !ok4 {
					return
				}

				campos := loja.PecaAtualizacao{}
				if nome != "" {
					campos.Nome = &nome
				}
				if precoStr != "" {
					preco, parseErr := strconv.ParseFloat(strings.Replace(precoStr, ",", ".", 1), 64)
					if parseErr != nil {
						err = fmt.Errorf("preço inválido: %q", precoStr)
					} else {
						campos.Preco = &preco
					}
				}
				if tamanho != "" {
					campos.Tamanho = &tamanho
				}
				if material != "" {
					campos.Material = &material
				}

				if err == nil {
					var resp loja.RespostaAPI[loja.PecaSaida]
					resp, err = cliente.Catalogo.AtualizarPeca(ctx, id, campos)
					if err == nil {
						fmt.Printf("Peça atualizada: %s %s\n", FormatarPeca(resp.Dados), FormatarMeta(resp.Meta))
					}
				}
			}

		case "8":
			var id int
			id, err = lerInteiro(scanner, "ID da peça a remover", nil)
			if err == nil {
				var resp loja.RespostaAPI[struct{}]
				resp, err = cliente.Catalogo.RemoverPeca(ctx, id)
				if err == nil {
					fmt.Printf("Peça #%d removida com sucesso %s\n", id, FormatarMeta(resp.Meta))
				}
			}

		case "9":
			respDisp, okDisp := lerLinha(scanner, "Mostrar apenas disponíveis? (s/N): ")
			if !okDisp {
				return
			}
			apenasDisp := strings.EqualFold(respDisp, "s") || strings.EqualFold(respDisp, "sim")
			var resp loja.RespostaAPI[loja.EstoqueSaida]
			resp, err = cliente.Estoque.ConsultarEstoque(ctx, apenasDisp)
			if err == nil {
				ImprimirEstoque(resp.Dados, resp.Meta)
			}

		case "10":
			var id int
			id, err = lerInteiro(scanner, "ID da peça", nil)
			if err == nil {
				var resp loja.RespostaAPI[loja.ItemEstoqueSaida]
				resp, err = cliente.Estoque.ConsultarItem(ctx, id)
				if err == nil {
					fmt.Printf("%s %s\n", FormatarItemEstoque(resp.Dados), FormatarMeta(resp.Meta))
				}
			}

		case "11":
			var id, qtd int
			id, err = lerInteiro(scanner, "ID da peça", nil)
			if err == nil {
				qtd, err = lerInteiro(scanner, "Quantidade de entrada", nil)
			}
			if err == nil {
				var resp loja.RespostaAPI[loja.ItemEstoqueSaida]
				resp, err = cliente.Estoque.Entrada(ctx, id, qtd)
				if err == nil {
					fmt.Printf("Estoque atualizado: %s %s\n", FormatarItemEstoque(resp.Dados), FormatarMeta(resp.Meta))
				}
			}

		case "12":
			var id, qtd int
			id, err = lerInteiro(scanner, "ID da peça", nil)
			if err == nil {
				qtd, err = lerInteiro(scanner, "Quantidade de saída", nil)
			}
			if err == nil {
				var resp loja.RespostaAPI[loja.ItemEstoqueSaida]
				resp, err = cliente.Estoque.Saida(ctx, id, qtd)
				if err == nil {
					fmt.Printf("Estoque atualizado: %s %s\n", FormatarItemEstoque(resp.Dados), FormatarMeta(resp.Meta))
				}
			}

		case "13":
			var idPeca, qtd int
			idPeca, err = lerInteiro(scanner, "ID da peça", nil)
			if err == nil {
				qtd, err = lerInteiro(scanner, "Quantidade", nil)
			}
			if err == nil {
				var resp loja.RespostaAPI[loja.VendaSaida]
				resp, err = cliente.Vendas.RegistrarVenda(ctx, idPeca, qtd)
				if err == nil {
					fmt.Printf("Venda registrada: %s %s\n", FormatarVenda(resp.Dados), FormatarMeta(resp.Meta))
				}
			}

		case "14":
			idStr, ok1 := lerLinha(scanner, "Filtrar por ID da peça (Enter para todas): ")
			statusStr, ok2 := lerLinha(scanner, "Filtrar por status (concluida / cancelada / Enter para todos): ")
			if !ok1 || !ok2 {
				return
			}
			idPeca := 0
			if idStr != "" {
				idPeca, err = strconv.Atoi(idStr)
				if err != nil {
					err = fmt.Errorf("ID de peça inválido: %q", idStr)
				}
			}
			status := strings.ToLower(statusStr)
			if status != "concluida" && status != "cancelada" {
				status = ""
			}
			if err == nil {
				var resp loja.RespostaAPI[[]loja.VendaSaida]
				resp, err = cliente.Vendas.ListarVendas(ctx, idPeca, status)
				if err == nil {
					ImprimirListaVendas(resp.Dados, resp.Meta)
				}
			}

		case "15":
			var id int
			id, err = lerInteiro(scanner, "ID da venda", nil)
			if err == nil {
				var resp loja.RespostaAPI[loja.VendaSaida]
				resp, err = cliente.Vendas.ConsultarVenda(ctx, id)
				if err == nil {
					fmt.Printf("%s %s\n", FormatarVenda(resp.Dados), FormatarMeta(resp.Meta))
				}
			}

		case "16":
			var id int
			id, err = lerInteiro(scanner, "ID da venda a cancelar", nil)
			if err == nil {
				var resp loja.RespostaAPI[loja.VendaSaida]
				resp, err = cliente.Vendas.CancelarVenda(ctx, id)
				if err == nil {
					fmt.Printf("Venda cancelada: %s %s\n", FormatarVenda(resp.Dados), FormatarMeta(resp.Meta))
				}
			}

		case "17":
			var resp loja.RespostaAPI[loja.ResumoVendas]
			resp, err = cliente.Vendas.Resumo(ctx)
			if err == nil {
				ImprimirResumoVendas(resp.Dados, resp.Meta)
			}

		case "18":
			err = ExecutarDemo(ctx, cliente)

		case "0":
			fmt.Println("Encerrando cliente Go.")
			return

		default:
			fmt.Println("Opção inválida. Digite um número entre 0 e 18.")
		}

		if err != nil {
			ImprimirErro(err)
		}
	}
}
