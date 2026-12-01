import { ClienteHTTP } from "./http.ts";
import type { OpcoesClienteHTTP } from "./http.ts";
import type {
  CalcaEntrada,
  CamisetaEntrada,
  EstoqueSaida,
  ItemEstoqueSaida,
  PecaAtualizacao,
  PecaSaida,
  RaizSaida,
  RespostaAPI,
  ResumoVendas,
  SaudeSaida,
  StatusVenda,
  TipoPeca,
  VendaSaida,
} from "./tipos.ts";

export class ProxyCatalogo {
  private readonly http: ClienteHTTP;
  private caminhoBase: string;

  constructor(http: ClienteHTTP, caminhoBase = "/pecas") {
    this.http = http;
    this.caminhoBase = caminhoBase;
  }

  definirCaminhoBase(caminho: string): void {
    this.caminhoBase = caminho;
  }
  listarPecas(tipo?: TipoPeca): Promise<RespostaAPI<PecaSaida[]>> {
    return this.http.executar<PecaSaida[]>({
      metodo: "GET",
      caminho: this.caminhoBase,
      query: tipo ? { tipo } : undefined,
    });
  }
  consultarPeca(idPeca: number): Promise<RespostaAPI<PecaSaida>> {
    return this.http.executar<PecaSaida>({
      metodo: "GET",
      caminho: `${this.caminhoBase}/${idPeca}`,
    });
  }

  adicionarCamiseta(entrada: CamisetaEntrada): Promise<RespostaAPI<PecaSaida>> {
    return this.http.executar<PecaSaida>({
      metodo: "POST",
      caminho: `${this.caminhoBase}/camisetas`,
      corpo: entrada,
    });
  }

  adicionarCalca(entrada: CalcaEntrada): Promise<RespostaAPI<PecaSaida>> {
    return this.http.executar<PecaSaida>({
      metodo: "POST",
      caminho: `${this.caminhoBase}/calcas`,
      corpo: entrada,
    });
  }

  atualizarPeca(idPeca: number, campos: PecaAtualizacao): Promise<RespostaAPI<PecaSaida>> {
    const corpoLimpo: Record<string, unknown> = {};
    for (const [chave, valor] of Object.entries(campos)) {
      if (valor !== undefined) {
        corpoLimpo[chave] = valor;
      }
    }

    return this.http.executar<PecaSaida>({
      metodo: "PATCH",
      caminho: `${this.caminhoBase}/${idPeca}`,
      corpo: corpoLimpo,
    });
  }

  removerPeca(idPeca: number): Promise<RespostaAPI<void>> {
    return this.http.executar<void>({
      metodo: "DELETE",
      caminho: `${this.caminhoBase}/${idPeca}`,
    });
  }
}

export class ProxyEstoque {
  private readonly http: ClienteHTTP;
  private caminhoBase: string;

  constructor(http: ClienteHTTP, caminhoBase = "/estoque") {
    this.http = http;
    this.caminhoBase = caminhoBase;
  }

  definirCaminhoBase(caminho: string): void {
    this.caminhoBase = caminho;
  }

  consultarEstoque(apenasDisponiveis = false): Promise<RespostaAPI<EstoqueSaida>> {
    return this.http.executar<EstoqueSaida>({
      metodo: "GET",
      caminho: this.caminhoBase,
      query: apenasDisponiveis ? { apenas_disponiveis: true } : undefined,
    });
  }

  consultarItem(idPeca: number): Promise<RespostaAPI<ItemEstoqueSaida>> {
    return this.http.executar<ItemEstoqueSaida>({
      metodo: "GET",
      caminho: `${this.caminhoBase}/${idPeca}`,
    });
  }

  entrada(idPeca: number, quantidade: number): Promise<RespostaAPI<ItemEstoqueSaida>> {
    return this.http.executar<ItemEstoqueSaida>({
      metodo: "POST",
      caminho: `${this.caminhoBase}/${idPeca}/entrada`,
      corpo: { quantidade },
    });
  }

  saida(idPeca: number, quantidade: number): Promise<RespostaAPI<ItemEstoqueSaida>> {
    return this.http.executar<ItemEstoqueSaida>({
      metodo: "POST",
      caminho: `${this.caminhoBase}/${idPeca}/saida`,
      corpo: { quantidade },
    });
  }
}

export class ProxyVendas {
  private readonly http: ClienteHTTP;
  private caminhoBase: string;

  constructor(http: ClienteHTTP, caminhoBase = "/vendas") {
    this.http = http;
    this.caminhoBase = caminhoBase;
  }

  definirCaminhoBase(caminho: string): void {
    this.caminhoBase = caminho;
  }

  registrarVenda(idPeca: number, quantidade: number): Promise<RespostaAPI<VendaSaida>> {
    return this.http.executar<VendaSaida>({
      metodo: "POST",
      caminho: this.caminhoBase,
      corpo: { id_peca: idPeca, quantidade },
    });
  }

  listarVendas(filtros?: { idPeca?: number; status?: StatusVenda }): Promise<RespostaAPI<VendaSaida[]>> {
    return this.http.executar<VendaSaida[]>({
      metodo: "GET",
      caminho: this.caminhoBase,
      query: filtros
        ? {
            id_peca: filtros.idPeca,
            status: filtros.status,
          }
        : undefined,
    });
  }

  consultarVenda(idVenda: number): Promise<RespostaAPI<VendaSaida>> {
    return this.http.executar<VendaSaida>({
      metodo: "GET",
      caminho: `${this.caminhoBase}/${idVenda}`,
    });
  }

  cancelarVenda(idVenda: number): Promise<RespostaAPI<VendaSaida>> {
    return this.http.executar<VendaSaida>({
      metodo: "POST",
      caminho: `${this.caminhoBase}/${idVenda}/cancelar`,
    });
  }

  resumo(): Promise<RespostaAPI<ResumoVendas>> {
    return this.http.executar<ResumoVendas>({
      metodo: "GET",
      caminho: `${this.caminhoBase}/resumo`,
    });
  }
}

export class LojaCliente {
  readonly http: ClienteHTTP;
  readonly catalogo: ProxyCatalogo;
  readonly estoque: ProxyEstoque;
  readonly vendas: ProxyVendas;

  constructor(opcoes: OpcoesClienteHTTP) {
    this.http = new ClienteHTTP(opcoes);
    this.catalogo = new ProxyCatalogo(this.http);
    this.estoque = new ProxyEstoque(this.http);
    this.vendas = new ProxyVendas(this.http);
  }

  async descobrirObjetos(): Promise<RespostaAPI<RaizSaida>> {
    const resposta = await this.http.executar<RaizSaida>({
      metodo: "GET",
      caminho: "/",
    });

    for (const obj of resposta.dados.objetos_distribuidos) {
      if (obj.nome === "Catalogo") {
        this.catalogo.definirCaminhoBase(obj.href);
      } else if (obj.nome === "Estoque") {
        this.estoque.definirCaminhoBase(obj.href);
      } else if (obj.nome === "Vendas") {
        this.vendas.definirCaminhoBase(obj.href);
      }
    }

    return resposta;
  }

  verificarSaude(): Promise<RespostaAPI<SaudeSaida>> {
    return this.http.executar<SaudeSaida>({
      metodo: "GET",
      caminho: "/saude",
    });
  }
}
