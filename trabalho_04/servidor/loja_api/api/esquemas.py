"""Representação externa dos dados (JSON) — o contrato que os clientes seguem.

Os modelos de ENTRADA rejeitam campos desconhecidos (`extra="forbid"`), para que um
erro de digitação no cliente vire um 422 claro em vez de ser ignorado em silêncio.
Estes modelos também geram o `openapi.json` e a documentação em /docs.
"""
from typing import Annotated, Literal, Optional

from pydantic import BaseModel, ConfigDict, Field, field_validator

from ..models import TAMANHOS

Tamanho = Literal["PP", "P", "M", "G", "GG", "XG"]
TipoPeca = Literal["camiseta", "calca"]
StatusVenda = Literal["concluida", "cancelada"]

Nome = Annotated[str, Field(min_length=1, max_length=100, examples=["Camiseta Polo"])]
Preco = Annotated[float, Field(gt=0, le=1_000_000, examples=[89.90])]
Material = Annotated[str, Field(min_length=1, max_length=50, examples=["Denim"])]
QuantidadePositiva = Annotated[int, Field(strict=True, gt=0, le=100_000, examples=[2])]
QuantidadeInicial = Annotated[int, Field(strict=True, ge=0, le=100_000)]


class _Entrada(BaseModel):
    model_config = ConfigDict(extra="forbid", str_strip_whitespace=True)


def _tamanho_maiusculo(valor):
    return valor.strip().upper() if isinstance(valor, str) else valor


# ---------------------------------------------------------------- entradas (requisições)
class CamisetaEntrada(_Entrada):
    nome: Nome
    preco: Preco
    tamanho: Tamanho = Field(description=f"Um de: {', '.join(TAMANHOS)} (aceita minúsculas).")
    quantidade_inicial: QuantidadeInicial = Field(0, description="Unidades que já entram no estoque.")

    _normalizar = field_validator("tamanho", mode="before")(_tamanho_maiusculo)


class CalcaEntrada(_Entrada):
    nome: Nome = Field(examples=["Calça Jeans"])
    preco: Preco = Field(examples=[120.50])
    material: Material
    quantidade_inicial: QuantidadeInicial = Field(0, description="Unidades que já entram no estoque.")


class PecaAtualizacao(_Entrada):
    """Atualização parcial: envie só os campos que mudam. `tamanho` só vale para camisetas
    e `material` só para calças."""
    nome: Optional[Nome] = None
    preco: Optional[Preco] = None
    tamanho: Optional[Tamanho] = None
    material: Optional[Material] = None

    _normalizar = field_validator("tamanho", mode="before")(_tamanho_maiusculo)


class MovimentacaoEstoque(_Entrada):
    quantidade: QuantidadePositiva


class VendaEntrada(_Entrada):
    id_peca: Annotated[int, Field(strict=True, gt=0, examples=[1],
                                  description="Referência à peça (o objeto em /pecas/{id_peca}).")]
    quantidade: QuantidadePositiva


# ---------------------------------------------------------------- saídas (respostas)
class PecaSaida(BaseModel):
    id_peca: int
    tipo: TipoPeca
    nome: str
    preco: float
    tamanho: Optional[str] = Field(None, description="Só em camisetas.")
    material: Optional[str] = Field(None, description="Só em calças.")
    href: str = Field(description="Referência remota do objeto, ex.: /pecas/1")


class ItemEstoqueSaida(BaseModel):
    peca: PecaSaida
    quantidade: int
    subtotal: float = Field(description="preco x quantidade")
    disponivel: bool
    href: str


class EstoqueSaida(BaseModel):
    itens: list[ItemEstoqueSaida]
    total_itens: int = Field(description="Quantidade de peças diferentes")
    total_pecas: int = Field(description="Soma das unidades")
    valor_total: float


class VendaSaida(BaseModel):
    id_venda: int
    peca_roupa: PecaSaida
    quantidade: int
    preco_unitario: float = Field(description="Preço congelado no momento da venda")
    total: float
    data_hora: str = Field(description="ISO 8601 com fuso, ex.: 2026-12-01T16:00:00-03:00")
    status: StatusVenda
    href: str


class ResumoPorTipo(BaseModel):
    vendas: int
    pecas: int
    faturamento: float


class ResumoVendas(BaseModel):
    total_vendas: int = Field(description="Vendas concluídas (não conta as canceladas)")
    vendas_canceladas: int
    pecas_vendidas: int
    faturamento: float
    ticket_medio: float
    por_tipo: dict[str, ResumoPorTipo]


class ObjetoInfo(BaseModel):
    nome: str
    href: str
    descricao: str


class RaizSaida(BaseModel):
    servico: str
    versao: str
    objetos_distribuidos: list[ObjetoInfo]
    documentacao: str
    contrato_openapi: str


class DetalheErro(BaseModel):
    codigo: str = Field(examples=["ESTOQUE_INSUFICIENTE"])
    mensagem: str
    detalhes: Optional[list[dict]] = None


class ErroSaida(BaseModel):
    erro: DetalheErro


RESPOSTAS_ERRO = {
    404: {"model": ErroSaida, "description": "Recurso não encontrado (NAO_ENCONTRADO)"},
    409: {"model": ErroSaida, "description": "Conflito com o estado atual (ESTOQUE_INSUFICIENTE, OPERACAO_INVALIDA)"},
    422: {"model": ErroSaida, "description": "Dados inválidos (VALIDACAO, DADOS_INVALIDOS)"},
}
