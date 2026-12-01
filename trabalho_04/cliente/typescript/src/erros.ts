import type { DetalheErro } from "./tipos.ts";

export class ErroAPI extends Error {
  readonly status: number;
  readonly codigo: string;
  readonly detalhes?: Array<Record<string, unknown>> | null;
  readonly requestId: string;
  readonly metodo: string;
  readonly caminho: string;

  constructor(params: {
    status: number;
    erro: DetalheErro;
    requestId: string;
    metodo: string;
    caminho: string;
  }) {
    super(`[HTTP ${params.status} ${params.erro.codigo}] ${params.erro.mensagem}`);
    this.name = "ErroAPI";
    this.status = params.status;
    this.codigo = params.erro.codigo;
    this.detalhes = params.erro.detalhes;
    this.requestId = params.requestId;
    this.metodo = params.metodo;
    this.caminho = params.caminho;
  }
}

export class ErroConexao extends Error {
  readonly url: string;
  readonly causa?: unknown;

  constructor(mensagem: string, url: string, causa?: unknown) {
    super(mensagem);
    this.name = "ErroConexao";
    this.url = url;
    this.causa = causa;
  }
}
