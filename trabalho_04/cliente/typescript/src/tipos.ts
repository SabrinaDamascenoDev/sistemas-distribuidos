export type Tamanho = "PP" | "P" | "M" | "G" | "GG" | "XG";

export const TAMANHOS_VALIDOS: readonly Tamanho[] = ["PP", "P", "M", "G", "GG", "XG"];

export type TipoPeca = "camiseta" | "calca";

export type StatusVenda = "concluida" | "cancelada";

export interface ObjetoInfo {
  nome: string;
  href: string;
  descricao: string;
}
export interface RaizSaida {
  servico: string;
  versao: string;
  objetos_distribuidos: ObjetoInfo[];
  documentacao: string;
  contrato_openapi: string;
}

export interface SaudeSaida {
  status: string;
}

export interface CamisetaEntrada {
  nome: string;
  preco: number;
  tamanho: Tamanho | string;
  quantidade_inicial?: number;
}

export interface CalcaEntrada {
  nome: string;
  preco: number;
  material: string;
  quantidade_inicial?: number;
}

export interface PecaAtualizacao {
  nome?: string;
  preco?: number;
  tamanho?: Tamanho | string;
  material?: string;
}

export interface PecaSaida {
  id_peca: number;
  tipo: TipoPeca;
  nome: string;
  preco: number;
  tamanho?: string | null;
  material?: string | null;
  href: string;
}

export interface MovimentacaoEstoque {
  quantidade: number;
}

export interface ItemEstoqueSaida {
  peca: PecaSaida;
  quantidade: number;
  subtotal: number;
  disponivel: boolean;
  href: string;
}

export interface EstoqueSaida {
  itens: ItemEstoqueSaida[];
  total_itens: number;
  total_pecas: number;
  valor_total: number;
}

export interface VendaEntrada {
  id_peca: number;
  quantidade: number;
}

export interface VendaSaida {
  id_venda: number;
  peca_roupa: PecaSaida;
  quantidade: number;
  preco_unitario: number;
  total: number;
  data_hora: string;
  status: StatusVenda;
  href: string;
}

export interface ResumoPorTipo {
  vendas: number;
  pecas: number;
  faturamento: number;
}

export interface ResumoVendas {
  total_vendas: number;
  vendas_canceladas: number;
  pecas_vendidas: number;
  faturamento: number;
  ticket_medio: number;
  por_tipo: Record<string, ResumoPorTipo>;
}

export interface DetalheErro {
  codigo: string;
  mensagem: string;
  detalhes?: Array<Record<string, unknown>> | null;
}

export interface ErroSaida {
  erro: DetalheErro;
}

export interface MetadadosResposta {
  status: number;
  requestId: string;
  location?: string;
  duracaoMs: number;
}

export interface RespostaAPI<T> {
  dados: T;
  meta: MetadadosResposta;
}
