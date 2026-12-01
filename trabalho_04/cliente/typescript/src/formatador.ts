import { ErroAPI, ErroConexao } from "./erros.ts";
import type {
  EstoqueSaida,
  ItemEstoqueSaida,
  MetadadosResposta,
  PecaSaida,
  RaizSaida,
  ResumoVendas,
  VendaSaida,
} from "./tipos.ts";

export function formatarMoeda(valor: number): string {
  return `R$ ${valor.toFixed(2).replace(".", ",")}`;
}

export function formatarMeta(meta: MetadadosResposta): string {
  const partes = [
    `HTTP ${meta.status}`,
    `X-Request-ID: ${meta.requestId}`,
    `${meta.duracaoMs.toFixed(1)} ms`,
  ];
  if (meta.location) {
    partes.push(`Location: ${meta.location}`);
  }
  return `[${partes.join(" | ")}]`;
}

export function imprimirRaiz(raiz: RaizSaida, meta: MetadadosResposta): void {
  console.log(`Serviço: ${raiz.servico} (v${raiz.versao}) ${formatarMeta(meta)}`);
  console.log(`Documentação: ${raiz.documentacao} | Contrato OpenAPI: ${raiz.contrato_openapi}`);
  console.log("Objetos distribuídos registrados:");
  for (const obj of raiz.objetos_distribuidos) {
    console.log(`  - ${obj.nome.padEnd(10)} ${obj.href.padEnd(10)} :: ${obj.descricao}`);
  }
}

export function formatarPeca(peca: PecaSaida): string {
  const detalhe =
    peca.tipo === "camiseta"
      ? `tamanho=${peca.tamanho ?? "-"}`
      : `material=${peca.material ?? "-"}`;
  return `#${peca.id_peca} [${peca.tipo}] ${peca.nome} | ${formatarMoeda(peca.preco)} | ${detalhe} | ref=${peca.href}`;
}

export function imprimirListaPecas(pecas: PecaSaida[], meta: MetadadosResposta): void {
  console.log(`Catálogo (${pecas.length} peça(s)) ${formatarMeta(meta)}`);
  if (pecas.length === 0) {
    console.log("  (nenhuma peça cadastrada)");
    return;
  }
  for (const peca of pecas) {
    console.log(`  ${formatarPeca(peca)}`);
  }
}

export function formatarItemEstoque(item: ItemEstoqueSaida): string {
  const status = item.disponivel ? "disponível" : "esgotado";
  return (
    `#${item.peca.id_peca} ${item.peca.nome} (${item.peca.tipo}) | ` +
    `qtd=${item.quantidade} (${status}) | subtotal=${formatarMoeda(item.subtotal)} | ref=${item.href}`
  );
}

export function imprimirEstoque(estoque: EstoqueSaida, meta: MetadadosResposta): void {
  console.log(
    `Estoque (${estoque.total_itens} tipo(s), ${estoque.total_pecas} unidade(s), ` +
      `valor total ${formatarMoeda(estoque.valor_total)}) ${formatarMeta(meta)}`,
  );
  if (estoque.itens.length === 0) {
    console.log("  (estoque vazio)");
    return;
  }
  for (const item of estoque.itens) {
    console.log(`  ${formatarItemEstoque(item)}`);
  }
}

export function formatarVenda(venda: VendaSaida): string {
  return (
    `Venda #${venda.id_venda} [${venda.status.toUpperCase()}] | ` +
    `peça=#${venda.peca_roupa.id_peca} "${venda.peca_roupa.nome}" | ` +
    `${venda.quantidade} x ${formatarMoeda(venda.preco_unitario)} = ${formatarMoeda(venda.total)} | ` +
    `data=${venda.data_hora} | ref=${venda.href}`
  );
}

export function imprimirListaVendas(vendas: VendaSaida[], meta: MetadadosResposta): void {
  console.log(`Vendas (${vendas.length} registro(s)) ${formatarMeta(meta)}`);
  if (vendas.length === 0) {
    console.log("  (nenhuma venda registrada)");
    return;
  }
  for (const venda of vendas) {
    console.log(`  ${formatarVenda(venda)}`);
  }
}

export function imprimirResumoVendas(resumo: ResumoVendas, meta: MetadadosResposta): void {
  console.log(`Resumo de Vendas ${formatarMeta(meta)}`);
  console.log(`  Vendas concluídas : ${resumo.total_vendas}`);
  console.log(`  Vendas canceladas : ${resumo.vendas_canceladas}`);
  console.log(`  Peças vendidas    : ${resumo.pecas_vendidas}`);
  console.log(`  Faturamento total : ${formatarMoeda(resumo.faturamento)}`);
  console.log(`  Ticket médio      : ${formatarMoeda(resumo.ticket_medio)}`);

  const tipos = Object.entries(resumo.por_tipo);
  if (tipos.length > 0) {
    console.log("  Por tipo de peça:");
    for (const [tipo, info] of tipos) {
      console.log(
        `    - ${tipo}: ${info.vendas} venda(s), ${info.pecas} peça(s), ${formatarMoeda(info.faturamento)}`,
      );
    }
  }
}

export function imprimirErro(erro: unknown): void {
  if (erro instanceof ErroAPI) {
    console.log(
      `  ERRO API [HTTP ${erro.status} | ${erro.codigo} | X-Request-ID: ${erro.requestId}] ${erro.metodo} ${erro.caminho}`,
    );
    console.log(`  Mensagem: ${erro.message.replace(/^\[[^\]]+\]\s*/, "")}`);
    if (erro.detalhes && erro.detalhes.length > 0) {
      console.log(`  Detalhes: ${JSON.stringify(erro.detalhes)}`);
    }
    return;
  }

  if (erro instanceof ErroConexao) {
    console.log(`  ERRO DE CONEXÃO: ${erro.message}`);
    return;
  }

  const msg = erro instanceof Error ? erro.message : String(erro);
  console.log(`  ERRO INESPERADO: ${msg}`);
}
