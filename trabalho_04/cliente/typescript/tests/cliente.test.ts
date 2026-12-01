import assert from "node:assert/strict";
import http from "node:http";
import type { AddressInfo } from "node:net";
import { after, before, describe, it } from "node:test";

import { executarDemo } from "../src/demo.ts";
import { ErroAPI, ErroConexao } from "../src/erros.ts";
import { LojaCliente } from "../src/proxies.ts";
import { TAMANHOS_VALIDOS } from "../src/tipos.ts";
import type { PecaSaida, VendaSaida } from "../src/tipos.ts";

function criarServidorSimulado() {
  const pecas = new Map<number, PecaSaida>();
  const quantidades = new Map<number, number>();
  const vendas = new Map<number, VendaSaida>();
  let proxPecaId = 1;
  let proxVendaId = 1;
  const requestIdsRecebidos: string[] = [];

  const responderJson = (
    res: http.ServerResponse,
    status: number,
    dados: unknown,
    reqId: string,
    headersExtras: Record<string, string> = {},
  ) => {
    res.writeHead(status, {
      "Content-Type": "application/json",
      "X-Request-ID": reqId,
      ...headersExtras,
    });
    res.end(JSON.stringify(dados));
  };

  const responderErro = (
    res: http.ServerResponse,
    status: number,
    codigo: string,
    mensagem: string,
    reqId: string,
    detalhes?: Array<Record<string, unknown>>,
  ) => {
    const corpo: Record<string, unknown> = { codigo, mensagem };
    if (detalhes) corpo.detalhes = detalhes;
    responderJson(res, status, { erro: corpo }, reqId);
  };

  const lerCorpoJson = (req: http.IncomingMessage): Promise<Record<string, unknown>> =>
    new Promise((resolve, reject) => {
      let dados = "";
      req.on("data", (chunk) => {
        dados += chunk;
      });
      req.on("end", () => {
        if (!dados.trim()) {
          resolve({});
          return;
        }
        try {
          resolve(JSON.parse(dados) as Record<string, unknown>);
        } catch (err) {
          reject(err);
        }
      });
      req.on("error", reject);
    });

  const montarItemEstoque = (peca: PecaSaida) => {
    const qtd = quantidades.get(peca.id_peca) ?? 0;
    return {
      peca,
      quantidade: qtd,
      subtotal: Number((peca.preco * qtd).toFixed(2)),
      disponivel: qtd > 0,
      href: `/estoque/${peca.id_peca}`,
    };
  };

  const server = http.createServer(async (req, res) => {
    const reqId = String(req.headers["x-request-id"] ?? "srv-simulado");
    requestIdsRecebidos.push(reqId);

    const url = new URL(req.url ?? "/", "http://127.0.0.1");
    const metodo = req.method ?? "GET";
    const path = url.pathname;

    try {
      if (metodo === "GET" && path === "/") {
        return responderJson(
          res,
          200,
          {
            servico: "Loja de Roupas — Web Service REST",
            versao: "4.0.0",
            objetos_distribuidos: [
              { nome: "Catalogo", href: "/pecas", descricao: "Peças" },
              { nome: "Estoque", href: "/estoque", descricao: "Estoque" },
              { nome: "Vendas", href: "/vendas", descricao: "Vendas" },
            ],
            documentacao: "/docs",
            contrato_openapi: "/openapi.json",
          },
          reqId,
        );
      }

      if (metodo === "GET" && path === "/saude") {
        return responderJson(res, 200, { status: "ok" }, reqId);
      }

      if (metodo === "POST" && path === "/pecas/camisetas") {
        const corpo = await lerCorpoJson(req);
        const nome = String(corpo.nome ?? "").trim();
        const preco = Number(corpo.preco);
        const tamanho = String(corpo.tamanho ?? "").trim().toUpperCase();
        const qtd = Number(corpo.quantidade_inicial ?? 0);
        if (!nome || !(preco > 0) || !TAMANHOS_VALIDOS.includes(tamanho as (typeof TAMANHOS_VALIDOS)[number])) {
          return responderErro(res, 422, "VALIDACAO", "Requisição com dados inválidos.", reqId, [
            { campo: "corpo", mensagem: "Dados inválidos." },
          ]);
        }
        const id = proxPecaId++;
        const peca: PecaSaida = {
          id_peca: id,
          tipo: "camiseta",
          nome,
          preco,
          tamanho,
          href: `/pecas/${id}`,
        };
        pecas.set(id, peca);
        quantidades.set(id, qtd);
        return responderJson(res, 201, peca, reqId, { Location: peca.href });
      }

      if (metodo === "POST" && path === "/pecas/calcas") {
        const corpo = await lerCorpoJson(req);
        const id = proxPecaId++;
        const peca: PecaSaida = {
          id_peca: id,
          tipo: "calca",
          nome: String(corpo.nome),
          preco: Number(corpo.preco),
          material: String(corpo.material),
          href: `/pecas/${id}`,
        };
        pecas.set(id, peca);
        quantidades.set(id, Number(corpo.quantidade_inicial ?? 0));
        return responderJson(res, 201, peca, reqId, { Location: peca.href });
      }

      if (metodo === "GET" && path === "/pecas") {
        const tipo = url.searchParams.get("tipo");
        let lista = [...pecas.values()];
        if (tipo) lista = lista.filter((p) => p.tipo === tipo);
        return responderJson(res, 200, lista, reqId);
      }

      const matchPeca = /^\/pecas\/(\d+)$/.exec(path);
      if (matchPeca) {
        const id = Number(matchPeca[1]);
        const peca = pecas.get(id);
        if (!peca) {
          return responderErro(res, 404, "NAO_ENCONTRADO", `Peça ${id} não encontrada.`, reqId);
        }
        if (metodo === "GET") {
          return responderJson(res, 200, peca, reqId);
        }
        if (metodo === "PATCH") {
          const corpo = await lerCorpoJson(req);
          if (peca.tipo === "camiseta" && "material" in corpo) {
            return responderErro(res, 422, "DADOS_INVALIDOS", "Campo material não se aplica a camiseta.", reqId);
          }
          if (peca.tipo === "calca" && "tamanho" in corpo) {
            return responderErro(res, 422, "DADOS_INVALIDOS", "Campo tamanho não se aplica a calça.", reqId);
          }
          if (corpo.nome !== undefined) peca.nome = String(corpo.nome);
          if (corpo.preco !== undefined) peca.preco = Number(corpo.preco);
          if (corpo.tamanho !== undefined) peca.tamanho = String(corpo.tamanho).toUpperCase();
          if (corpo.material !== undefined) peca.material = String(corpo.material);
          return responderJson(res, 200, peca, reqId);
        }
        if (metodo === "DELETE") {
          pecas.delete(id);
          quantidades.delete(id);
          res.writeHead(204, { "X-Request-ID": reqId });
          res.end();
          return;
        }
      }

      if (metodo === "GET" && path === "/estoque") {
        const apenasDisp = url.searchParams.get("apenas_disponiveis") === "true";
        let itens = [...pecas.values()].map(montarItemEstoque);
        if (apenasDisp) itens = itens.filter((i) => i.disponivel);
        const totalPecas = itens.reduce((acc, i) => acc + i.quantidade, 0);
        const valorTotal = Number(itens.reduce((acc, i) => acc + i.subtotal, 0).toFixed(2));
        return responderJson(
          res,
          200,
          { itens, total_itens: itens.length, total_pecas: totalPecas, valor_total: valorTotal },
          reqId,
        );
      }

      const matchEstoque = /^\/estoque\/(\d+)(?:\/(entrada|saida))?$/.exec(path);
      if (matchEstoque) {
        const id = Number(matchEstoque[1]);
        const acao = matchEstoque[2];
        const peca = pecas.get(id);
        if (!peca) {
          return responderErro(res, 404, "NAO_ENCONTRADO", `Peça ${id} não encontrada no estoque.`, reqId);
        }
        if (metodo === "GET" && !acao) {
          return responderJson(res, 200, montarItemEstoque(peca), reqId);
        }
        if (metodo === "POST" && acao === "entrada") {
          const corpo = await lerCorpoJson(req);
          const qtd = Number(corpo.quantidade);
          quantidades.set(id, (quantidades.get(id) ?? 0) + qtd);
          return responderJson(res, 200, montarItemEstoque(peca), reqId);
        }
        if (metodo === "POST" && acao === "saida") {
          const corpo = await lerCorpoJson(req);
          const qtd = Number(corpo.quantidade);
          const atual = quantidades.get(id) ?? 0;
          if (qtd > atual) {
            return responderErro(res, 409, "ESTOQUE_INSUFICIENTE", "Estoque insuficiente.", reqId);
          }
          quantidades.set(id, atual - qtd);
          return responderJson(res, 200, montarItemEstoque(peca), reqId);
        }
      }

      if (metodo === "GET" && path === "/vendas/resumo") {
        const todas = [...vendas.values()];
        const concluidas = todas.filter((v) => v.status === "concluida");
        const canceladas = todas.filter((v) => v.status === "cancelada");
        const faturamento = Number(concluidas.reduce((acc, v) => acc + v.total, 0).toFixed(2));
        const porTipo: Record<string, { vendas: number; pecas: number; faturamento: number }> = {};
        for (const v of concluidas) {
          const entry = (porTipo[v.peca_roupa.tipo] ??= { vendas: 0, pecas: 0, faturamento: 0 });
          entry.vendas += 1;
          entry.pecas += v.quantidade;
          entry.faturamento = Number((entry.faturamento + v.total).toFixed(2));
        }
        return responderJson(
          res,
          200,
          {
            total_vendas: concluidas.length,
            vendas_canceladas: canceladas.length,
            pecas_vendidas: concluidas.reduce((acc, v) => acc + v.quantidade, 0),
            faturamento,
            ticket_medio: concluidas.length ? Number((faturamento / concluidas.length).toFixed(2)) : 0,
            por_tipo: porTipo,
          },
          reqId,
        );
      }

      if (path === "/vendas" && metodo === "POST") {
        const corpo = await lerCorpoJson(req);
        const idPeca = Number(corpo.id_peca);
        const qtd = Number(corpo.quantidade);
        const peca = pecas.get(idPeca);
        if (!peca) {
          return responderErro(res, 404, "NAO_ENCONTRADO", `Peça ${idPeca} não encontrada.`, reqId);
        }
        const atual = quantidades.get(idPeca) ?? 0;
        if (qtd > atual) {
          return responderErro(res, 409, "ESTOQUE_INSUFICIENTE", "Estoque insuficiente.", reqId);
        }
        quantidades.set(idPeca, atual - qtd);
        const idVenda = proxVendaId++;
        const venda: VendaSaida = {
          id_venda: idVenda,
          peca_roupa: { ...peca },
          quantidade: qtd,
          preco_unitario: peca.preco,
          total: Number((peca.preco * qtd).toFixed(2)),
          data_hora: "2026-12-01T18:30:00-03:00",
          status: "concluida",
          href: `/vendas/${idVenda}`,
        };
        vendas.set(idVenda, venda);
        return responderJson(res, 201, venda, reqId, { Location: venda.href });
      }

      if (path === "/vendas" && metodo === "GET") {
        let lista = [...vendas.values()];
        const idPecaFiltro = url.searchParams.get("id_peca");
        const statusFiltro = url.searchParams.get("status");
        if (idPecaFiltro) lista = lista.filter((v) => v.peca_roupa.id_peca === Number(idPecaFiltro));
        if (statusFiltro) lista = lista.filter((v) => v.status === statusFiltro);
        return responderJson(res, 200, lista, reqId);
      }

      const matchVenda = /^\/vendas\/(\d+)(?:\/(cancelar))?$/.exec(path);
      if (matchVenda) {
        const idVenda = Number(matchVenda[1]);
        const acao = matchVenda[2];
        const venda = vendas.get(idVenda);
        if (!venda) {
          return responderErro(res, 404, "NAO_ENCONTRADO", `Venda ${idVenda} não encontrada.`, reqId);
        }
        if (metodo === "GET" && !acao) {
          return responderJson(res, 200, venda, reqId);
        }
        if (metodo === "POST" && acao === "cancelar") {
          if (venda.status === "cancelada") {
            return responderErro(res, 409, "OPERACAO_INVALIDA", "Venda já cancelada.", reqId);
          }
          venda.status = "cancelada";
          if (quantidades.has(venda.peca_roupa.id_peca)) {
            quantidades.set(
              venda.peca_roupa.id_peca,
              (quantidades.get(venda.peca_roupa.id_peca) ?? 0) + venda.quantidade,
            );
          }
          return responderJson(res, 200, venda, reqId);
        }
      }

      return responderErro(res, 404, "NAO_ENCONTRADO", `Rota não encontrada: ${metodo} ${path}`, reqId);
    } catch (erro) {
      return responderErro(res, 500, "ERRO_INTERNO", String(erro), reqId);
    }
  });

  return { server, requestIdsRecebidos };
}

describe("Cliente TypeScript — Loja de Roupas REST", () => {
  const { server, requestIdsRecebidos } = criarServidorSimulado();
  let urlBase = "";

  before(async () => {
    await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
    const addr = server.address() as AddressInfo;
    urlBase = `http://127.0.0.1:${addr.port}`;
  });

  after(async () => {
    await new Promise<void>((resolve, reject) =>
      server.close((err) => (err ? reject(err) : resolve())),
    );
  });

  it("descobre os 3 objetos distribuídos e envia X-Request-ID sequencial", async () => {
    const cliente = new LojaCliente({ urlBase, prefixoRequestId: "teste-ts" });
    const raiz = await cliente.descobrirObjetos();
    const saude = await cliente.verificarSaude();

    assert.equal(raiz.meta.status, 200);
    assert.equal(raiz.meta.requestId, "teste-ts-1");
    assert.equal(raiz.dados.objetos_distribuidos.length, 3);
    assert.equal(saude.dados.status, "ok");
    assert.equal(saude.meta.requestId, "teste-ts-2");
    assert.ok(requestIdsRecebidos.includes("teste-ts-1"));
  });

  it("executa o fluxo completo da demonstração (--demo) incluindo erros 404, 409 e 422", async () => {
    const cliente = new LojaCliente({ urlBase, prefixoRequestId: "demo-ts" });
    await executarDemo(cliente);

    const vendas = await cliente.vendas.listarVendas({ status: "concluida" });
    assert.equal(vendas.meta.status, 200);
    assert.equal(vendas.dados.length, 1);
    assert.equal(vendas.dados[0]?.peca_roupa.tipo, "calca");
  });

  it("propaga ErroAPI tipado para 404 e ErroConexao quando o host está inacessível", async () => {
    const cliente = new LojaCliente({ urlBase, prefixoRequestId: "erro-ts" });
    await assert.rejects(
      () => cliente.catalogo.consultarPeca(9999),
      (erro: unknown) =>
        erro instanceof ErroAPI && erro.status === 404 && erro.codigo === "NAO_ENCONTRADO",
    );

    const clienteInvalido = new LojaCliente({
      urlBase: "http://127.0.0.1:1",
      timeoutMs: 500,
    });
    await assert.rejects(() => clienteInvalido.verificarSaude(), ErroConexao);
  });
});
