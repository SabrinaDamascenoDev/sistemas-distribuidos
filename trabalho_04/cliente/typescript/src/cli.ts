import { stdin as input, stdout as output } from "node:process";
import { createInterface } from "readline/promises";

import { executarDemo } from "./demo.ts";
import {
  formatarItemEstoque,
  formatarMeta,
  formatarPeca,
  formatarVenda,
  imprimirErro,
  imprimirEstoque,
  imprimirListaPecas,
  imprimirListaVendas,
  imprimirRaiz,
  imprimirResumoVendas,
} from "./formatador.ts";
import type { LojaCliente } from "./proxies.ts";
import { TAMANHOS_VALIDOS } from "./tipos.ts";
import type { PecaAtualizacao, StatusVenda, TipoPeca } from "./tipos.ts";

function exibirMenu(urlBase: string): void {
  console.log("\n================================================================");
  console.log(` Loja de Roupas — Cliente TypeScript (${urlBase})`);
  console.log("================================================================");
  console.log(" [Serviço]");
  console.log("   1. Descobrir objetos distribuídos (GET /)");
  console.log("   2. Verificar saúde do servidor (GET /saude)");
  console.log(" [Objeto 1: Catalogo — /pecas]");
  console.log("   3. Listar peças (com filtro opcional)");
  console.log("   4. Consultar peça por ID");
  console.log("   5. Cadastrar camiseta");
  console.log("   6. Cadastrar calça");
  console.log("   7. Atualizar peça (PATCH)");
  console.log("   8. Remover peça (DELETE)");
  console.log(" [Objeto 2: Estoque — /estoque]");
  console.log("   9. Consultar estoque completo");
  console.log("  10. Consultar estoque de uma peça");
  console.log("  11. Entrada de estoque (repor unidades)");
  console.log("  12. Saída manual de estoque (baixa)");
  console.log(" [Objeto 3: Vendas — /vendas]");
  console.log("  13. Registrar venda");
  console.log("  14. Listar vendas (com filtros opcionais)");
  console.log("  15. Consultar venda por ID");
  console.log("  16. Cancelar venda (devolve ao estoque)");
  console.log("  17. Resumo de faturamento");
  console.log(" [Extras]");
  console.log("  18. Executar demonstração completa automatizada");
  console.log("   0. Sair");
  console.log("----------------------------------------------------------------");
}

async function lerInteiro(
  rl: ReturnType<typeof createInterface>,
  prompt: string,
  padrao?: number,
): Promise<number> {
  const sufixo = padrao !== undefined ? ` [padrão ${padrao}]` : "";
  const bruto = (await rl.question(`${prompt}${sufixo}: `)).trim();
  if (!bruto && padrao !== undefined) {
    return padrao;
  }
  const valor = Number(bruto);
  if (!Number.isInteger(valor)) {
    throw new Error(`Valor inválido: "${bruto}" não é um número inteiro.`);
  }
  return valor;
}

async function lerDecimal(rl: ReturnType<typeof createInterface>, prompt: string): Promise<number> {
  const bruto = (await rl.question(`${prompt}: `)).trim().replace(",", ".");
  const valor = Number(bruto);
  if (!bruto || Number.isNaN(valor)) {
    throw new Error(`Valor inválido: "${bruto}" não é um número.`);
  }
  return valor;
}

export async function executarMenuInterativo(cliente: LojaCliente): Promise<void> {
  const rl = createInterface({ input, output });

  try {

    try {
      const raiz = await cliente.descobrirObjetos();
      console.log(`Conectado a ${raiz.dados.servico} v${raiz.dados.versao} ${formatarMeta(raiz.meta)}`);
    } catch (erro) {
      console.log("Aviso: não foi possível consultar GET / na inicialização.");
      imprimirErro(erro);
    }

    let executando = true;
    while (executando) {
      exibirMenu(cliente.http.urlBase);
      const opcao = (await rl.question("Escolha uma opção: ")).trim();

      try {
        switch (opcao) {
          case "1": {
            const resp = await cliente.descobrirObjetos();
            imprimirRaiz(resp.dados, resp.meta);
            break;
          }
          case "2": {
            const resp = await cliente.verificarSaude();
            console.log(`Status: ${resp.dados.status} ${formatarMeta(resp.meta)}`);
            break;
          }
          case "3": {
            const filtro = (await rl.question("Filtrar tipo (camiseta / calca / Enter para todas): "))
              .trim()
              .toLowerCase();
            const tipo = filtro === "camiseta" || filtro === "calca" ? (filtro as TipoPeca) : undefined;
            const resp = await cliente.catalogo.listarPecas(tipo);
            imprimirListaPecas(resp.dados, resp.meta);
            break;
          }
          case "4": {
            const id = await lerInteiro(rl, "ID da peça");
            const resp = await cliente.catalogo.consultarPeca(id);
            console.log(`${formatarPeca(resp.dados)} ${formatarMeta(resp.meta)}`);
            break;
          }
          case "5": {
            const nome = (await rl.question("Nome da camiseta: ")).trim();
            const preco = await lerDecimal(rl, "Preço (ex.: 89.90)");
            const tamanho = (
              await rl.question(`Tamanho (${TAMANHOS_VALIDOS.join(", ")}): `)
            ).trim();
            const qtd = await lerInteiro(rl, "Quantidade inicial", 0);
            const resp = await cliente.catalogo.adicionarCamiseta({
              nome,
              preco,
              tamanho,
              quantidade_inicial: qtd,
            });
            console.log(`Camiseta criada: ${formatarPeca(resp.dados)} ${formatarMeta(resp.meta)}`);
            break;
          }
          case "6": {
            const nome = (await rl.question("Nome da calça: ")).trim();
            const preco = await lerDecimal(rl, "Preço (ex.: 120.50)");
            const material = (await rl.question("Material (ex.: Denim): ")).trim();
            const qtd = await lerInteiro(rl, "Quantidade inicial", 0);
            const resp = await cliente.catalogo.adicionarCalca({
              nome,
              preco,
              material,
              quantidade_inicial: qtd,
            });
            console.log(`Calça criada: ${formatarPeca(resp.dados)} ${formatarMeta(resp.meta)}`);
            break;
          }
          case "7": {
            const id = await lerInteiro(rl, "ID da peça a atualizar");
            console.log("Deixe em branco os campos que NÃO deseja alterar:");
            const nome = (await rl.question("  Novo nome: ")).trim();
            const precoStr = (await rl.question("  Novo preço: ")).trim().replace(",", ".");
            const tamanho = (await rl.question("  Novo tamanho (só camiseta): ")).trim();
            const material = (await rl.question("  Novo material (só calça): ")).trim();

            const campos: PecaAtualizacao = {};
            if (nome) campos.nome = nome;
            if (precoStr) {
              const preco = Number(precoStr);
              if (Number.isNaN(preco)) {
                throw new Error(`Preço inválido: "${precoStr}".`);
              }
              campos.preco = preco;
            }
            if (tamanho) campos.tamanho = tamanho;
            if (material) campos.material = material;

            const resp = await cliente.catalogo.atualizarPeca(id, campos);
            console.log(`Peça atualizada: ${formatarPeca(resp.dados)} ${formatarMeta(resp.meta)}`);
            break;
          }
          case "8": {
            const id = await lerInteiro(rl, "ID da peça a remover");
            const resp = await cliente.catalogo.removerPeca(id);
            console.log(`Peça #${id} removida com sucesso ${formatarMeta(resp.meta)}`);
            break;
          }
          case "9": {
            const respDisp = (await rl.question("Mostrar apenas disponíveis? (s/N): "))
              .trim()
              .toLowerCase();
            const apenasDisponiveis = respDisp === "s" || respDisp === "sim";
            const resp = await cliente.estoque.consultarEstoque(apenasDisponiveis);
            imprimirEstoque(resp.dados, resp.meta);
            break;
          }
          case "10": {
            const id = await lerInteiro(rl, "ID da peça");
            const resp = await cliente.estoque.consultarItem(id);
            console.log(`${formatarItemEstoque(resp.dados)} ${formatarMeta(resp.meta)}`);
            break;
          }
          case "11": {
            const id = await lerInteiro(rl, "ID da peça");
            const qtd = await lerInteiro(rl, "Quantidade de entrada");
            const resp = await cliente.estoque.entrada(id, qtd);
            console.log(`Estoque atualizado: ${formatarItemEstoque(resp.dados)} ${formatarMeta(resp.meta)}`);
            break;
          }
          case "12": {
            const id = await lerInteiro(rl, "ID da peça");
            const qtd = await lerInteiro(rl, "Quantidade de saída");
            const resp = await cliente.estoque.saida(id, qtd);
            console.log(`Estoque atualizado: ${formatarItemEstoque(resp.dados)} ${formatarMeta(resp.meta)}`);
            break;
          }
          case "13": {
            const idPeca = await lerInteiro(rl, "ID da peça");
            const qtd = await lerInteiro(rl, "Quantidade");
            const resp = await cliente.vendas.registrarVenda(idPeca, qtd);
            console.log(`Venda registrada: ${formatarVenda(resp.dados)} ${formatarMeta(resp.meta)}`);
            break;
          }
          case "14": {
            const idStr = (await rl.question("Filtrar por ID da peça (Enter para todas): ")).trim();
            const statusStr = (
              await rl.question("Filtrar por status (concluida / cancelada / Enter para todos): ")
            )
              .trim()
              .toLowerCase();
            const idPeca = idStr ? Number(idStr) : undefined;
            if (idPeca !== undefined && !Number.isInteger(idPeca)) {
              throw new Error(`ID de peça inválido: "${idStr}".`);
            }
            const status =
              statusStr === "concluida" || statusStr === "cancelada"
                ? (statusStr as StatusVenda)
                : undefined;
            const resp = await cliente.vendas.listarVendas({ idPeca, status });
            imprimirListaVendas(resp.dados, resp.meta);
            break;
          }
          case "15": {
            const id = await lerInteiro(rl, "ID da venda");
            const resp = await cliente.vendas.consultarVenda(id);
            console.log(`${formatarVenda(resp.dados)} ${formatarMeta(resp.meta)}`);
            break;
          }
          case "16": {
            const id = await lerInteiro(rl, "ID da venda a cancelar");
            const resp = await cliente.vendas.cancelarVenda(id);
            console.log(`Venda cancelada: ${formatarVenda(resp.dados)} ${formatarMeta(resp.meta)}`);
            break;
          }
          case "17": {
            const resp = await cliente.vendas.resumo();
            imprimirResumoVendas(resp.dados, resp.meta);
            break;
          }
          case "18": {
            await executarDemo(cliente);
            break;
          }
          case "0": {
            executando = false;
            console.log("Encerrando cliente TypeScript.");
            break;
          }
          default:
            console.log("Opção inválida. Digite um número entre 0 e 18.");
        }
      } catch (erro) {
        imprimirErro(erro);
      }
    }
  } finally {
    rl.close();
  }
}
