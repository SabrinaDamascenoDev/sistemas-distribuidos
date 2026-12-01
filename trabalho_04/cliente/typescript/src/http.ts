import { ErroAPI, ErroConexao } from "./erros.ts";
import type { DetalheErro, ErroSaida, MetadadosResposta, RespostaAPI } from "./tipos.ts";

export interface OpcoesClienteHTTP {
  urlBase: string;
  prefixoRequestId?: string;
  timeoutMs?: number;
}

export interface ParametrosRequisicao {
  metodo: "GET" | "POST" | "PATCH" | "DELETE";
  caminho: string;
  query?: Record<string, string | number | boolean | undefined>;
  corpo?: unknown;
}

export class ClienteHTTP {
  readonly urlBase: string;
  readonly prefixoRequestId: string;
  readonly timeoutMs: number;
  private contadorReq = 0;

  constructor(opcoes: OpcoesClienteHTTP) {
    this.urlBase = opcoes.urlBase.replace(/\/+$/, "");
    this.prefixoRequestId = opcoes.prefixoRequestId ?? "cli-ts";
    this.timeoutMs = opcoes.timeoutMs ?? 10_000;
  }

  private proximoRequestId(): string {
    this.contadorReq += 1;
    return `${this.prefixoRequestId}-${this.contadorReq}`;
  }

  private montarUrl(
    caminho: string,
    query?: Record<string, string | number | boolean | undefined>,
  ): string {
    const caminhoNormalizado = caminho.startsWith("/") ? caminho : `/${caminho}`;
    const url = new URL(`${this.urlBase}${caminhoNormalizado}`);

    if (query) {
      for (const [chave, valor] of Object.entries(query)) {
        if (valor !== undefined) {
          url.searchParams.set(chave, String(valor));
        }
      }
    }

    return url.toString();
  }

  async executar<T>(params: ParametrosRequisicao): Promise<RespostaAPI<T>> {
    const url = this.montarUrl(params.caminho, params.query);
    const requestIdEnviado = this.proximoRequestId();

    const headers: Record<string, string> = {
      Accept: "application/json",
      "X-Request-ID": requestIdEnviado,
    };

    let body: string | undefined;
    if (params.corpo !== undefined) {
      headers["Content-Type"] = "application/json";
      body = JSON.stringify(params.corpo);
    }

    const inicio = performance.now();
    let resposta: Response;

    try {
      resposta = await fetch(url, {
        method: params.metodo,
        headers,
        body,
        signal: AbortSignal.timeout(this.timeoutMs),
      });
    } catch (erro) {
      const mensagemOriginal = erro instanceof Error ? erro.message : String(erro);
      throw new ErroConexao(
        `Não foi possível conectar ao servidor em ${url} (${mensagemOriginal}). Verifique se o servidor está ativo.`,
        url,
        erro,
      );
    }

    const duracaoMs = Number((performance.now() - inicio).toFixed(1));
    const requestIdResposta = resposta.headers.get("X-Request-ID") ?? requestIdEnviado;
    const location = resposta.headers.get("Location") ?? undefined;

    const meta: MetadadosResposta = {
      status: resposta.status,
      requestId: requestIdResposta,
      location,
      duracaoMs,
    };

    if (resposta.status === 204) {
      return { dados: undefined as T, meta };
    }

    const texto = await resposta.text();

    if (!resposta.ok) {
      const detalheErro = this.interpretarErro(resposta.status, texto);
      throw new ErroAPI({
        status: resposta.status,
        erro: detalheErro,
        requestId: requestIdResposta,
        metodo: params.metodo,
        caminho: params.caminho,
      });
    }

    if (!texto.trim()) {
      return { dados: undefined as T, meta };
    }

    try {
      const dados = JSON.parse(texto) as T;
      return { dados, meta };
    } catch (erro) {
      throw new ErroConexao(
        `Resposta HTTP ${resposta.status} de ${url} não contém um JSON válido.`,
        url,
        erro,
      );
    }
  }

  private interpretarErro(status: number, texto: string): DetalheErro {
    if (texto.trim()) {
      try {
        const json = JSON.parse(texto) as Partial<ErroSaida>;
        if (json.erro && typeof json.erro.codigo === "string" && typeof json.erro.mensagem === "string") {
          return json.erro;
        }
      } catch {

      }
    }

    return {
      codigo: `HTTP_${status}`,
      mensagem: texto.trim() || `Falha HTTP ${status} sem detalhes retornados pelo servidor.`,
    };
  }
}
