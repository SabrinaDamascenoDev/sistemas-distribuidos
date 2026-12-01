import { ErroAPI } from "./erros.ts";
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

function titulo(texto: string): void {
  console.log(`\n==================== ${texto} ====================`);
}

async function demonstrarErroEsperado(
  descricao: string,
  chamada: () => Promise<unknown>,
): Promise<void> {
  console.log(`\n-> Testando erro esperado: ${descricao}`);
  try {
    await chamada();
    console.log("  AVISO: a chamada teve sucesso, mas era esperado um erro.");
  } catch (erro) {
    if (erro instanceof ErroAPI) {
      imprimirErro(erro);
    } else {
      throw erro;
    }
  }
}

export async function executarDemo(cliente: LojaCliente): Promise<void> {
  console.log("================================================================");
  console.log(" Cliente TypeScript — Demonstração Completa da Loja de Roupas");
  console.log(` Servidor alvo : ${cliente.http.urlBase}`);
  console.log(` Prefixo ReqID : ${cliente.http.prefixoRequestId}`);
  console.log("================================================================");

  titulo("1. Descoberta (GET /) e Saúde (GET /saude)");
  const raiz = await cliente.descobrirObjetos();
  imprimirRaiz(raiz.dados, raiz.meta);

  const saude = await cliente.verificarSaude();
  console.log(`\nSaúde do servidor: status=${saude.dados.status} ${formatarMeta(saude.meta)}`);

  titulo("2. Objeto Distribuído: Catalogo (/pecas)");
  const camiseta = await cliente.catalogo.adicionarCamiseta({
    nome: "Camiseta Polo TS",
    preco: 89.9,
    tamanho: "M",
    quantidade_inicial: 10,
  });
  console.log(`Cadastrada: ${formatarPeca(camiseta.dados)} ${formatarMeta(camiseta.meta)}`);

  const calca = await cliente.catalogo.adicionarCalca({
    nome: "Calça Jeans TS",
    preco: 149.9,
    material: "Denim",
    quantidade_inicial: 4,
  });
  console.log(`Cadastrada: ${formatarPeca(calca.dados)} ${formatarMeta(calca.meta)}`);

  const idCamiseta = camiseta.dados.id_peca;
  const idCalca = calca.dados.id_peca;

  const listaCompleta = await cliente.catalogo.listarPecas();
  console.log();
  imprimirListaPecas(listaCompleta.dados, listaCompleta.meta);

  const apenasCamisetas = await cliente.catalogo.listarPecas("camiseta");
  console.log();
  imprimirListaPecas(apenasCamisetas.dados, apenasCamisetas.meta);

  const consultaIndividual = await cliente.catalogo.consultarPeca(idCamiseta);
  console.log(`\nConsulta individual: ${formatarPeca(consultaIndividual.dados)} ${formatarMeta(consultaIndividual.meta)}`);

  const atualizada = await cliente.catalogo.atualizarPeca(idCamiseta, { preco: 79.9 });
  console.log(`Após PATCH de preço: ${formatarPeca(atualizada.dados)} ${formatarMeta(atualizada.meta)}`);

  await demonstrarErroEsperado("422 VALIDACAO — camiseta com nome vazio, preço negativo e tamanho inválido", () =>
    cliente.catalogo.adicionarCamiseta({ nome: "", preco: -5, tamanho: "XXL" }),
  );
  await demonstrarErroEsperado("422 DADOS_INVALIDOS — enviar 'material' em uma camiseta", () =>
    cliente.catalogo.atualizarPeca(idCamiseta, { material: "Linho" }),
  );

  titulo("3. Objeto Distribuído: Estoque (/estoque)");
  const reposicao = await cliente.estoque.entrada(idCalca, 3);
  console.log(`Entrada (+3 na calça): ${formatarItemEstoque(reposicao.dados)} ${formatarMeta(reposicao.meta)}`);

  const baixaManual = await cliente.estoque.saida(idCalca, 1);
  console.log(`Saída manual (-1 na calça): ${formatarItemEstoque(baixaManual.dados)} ${formatarMeta(baixaManual.meta)}`);

  const estoqueAtual = await cliente.estoque.consultarEstoque(true);
  console.log();
  imprimirEstoque(estoqueAtual.dados, estoqueAtual.meta);

  titulo("4. Objeto Distribuído: Vendas (/vendas)");

  const venda1 = await cliente.vendas.registrarVenda(idCamiseta, 2);
  console.log(`Registrada: ${formatarVenda(venda1.dados)} ${formatarMeta(venda1.meta)}`);

  const venda2 = await cliente.vendas.registrarVenda(idCalca, 1);
  console.log(`Registrada: ${formatarVenda(venda2.dados)} ${formatarMeta(venda2.meta)}`);

  const precoNovo = await cliente.catalogo.atualizarPeca(idCamiseta, { preco: 99.9 });
  console.log(`\nNovo preço da camiseta no catálogo: ${formatarPeca(precoNovo.dados)}`);
  const venda1Reconsultada = await cliente.vendas.consultarVenda(venda1.dados.id_venda);
  console.log(`Venda #${venda1.dados.id_venda} mantém preço congelado: ${formatarVenda(venda1Reconsultada.dados)}`);
  await demonstrarErroEsperado("409 ESTOQUE_INSUFICIENTE — vender mais unidades do que há no estoque", () =>
    cliente.vendas.registrarVenda(idCalca, 999),
  );
  await demonstrarErroEsperado("404 NAO_ENCONTRADO — vender peça com ID inexistente", () =>
    cliente.vendas.registrarVenda(999999, 1),
  );

  const cancelada = await cliente.vendas.cancelarVenda(venda1.dados.id_venda);
  console.log(`\nVenda cancelada: ${formatarVenda(cancelada.dados)} ${formatarMeta(cancelada.meta)}`);

  await demonstrarErroEsperado("409 OPERACAO_INVALIDA — cancelar a mesma venda duas vezes", () =>
    cliente.vendas.cancelarVenda(venda1.dados.id_venda),
  );

  const itemAposCancelamento = await cliente.estoque.consultarItem(idCamiseta);
  console.log(
    `\nEstoque da camiseta após cancelamento: ${formatarItemEstoque(itemAposCancelamento.dados)} ${formatarMeta(itemAposCancelamento.meta)}`,
  );

  const historicoVendas = await cliente.vendas.listarVendas();
  console.log();
  imprimirListaVendas(historicoVendas.dados, historicoVendas.meta);

  const resumo = await cliente.vendas.resumo();
  console.log();
  imprimirResumoVendas(resumo.dados, resumo.meta);

  titulo("5. Remoção de Peça (DELETE /pecas/{id_peca})");
  const temporaria = await cliente.catalogo.adicionarCamiseta({
    nome: "Camiseta Temporária TS",
    preco: 49.9,
    tamanho: "P",
    quantidade_inicial: 1,
  });
  console.log(`Criada para teste de remoção: ${formatarPeca(temporaria.dados)}`);
  const remocao = await cliente.catalogo.removerPeca(temporaria.dados.id_peca);
  console.log(`Removida com sucesso ${formatarMeta(remocao.meta)}`);

  console.log("\nDemonstração em TypeScript finalizada com sucesso!");
}
