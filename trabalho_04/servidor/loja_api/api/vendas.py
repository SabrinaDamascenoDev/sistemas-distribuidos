"""Interface remota do objeto distribuído Vendas (/vendas)."""
from typing import Optional

from fastapi import APIRouter, Depends, Query, Response

from ..servicos import ServicoVendas
from .dependencias import obter_vendas
from .esquemas import RESPOSTAS_ERRO, ResumoVendas, StatusVenda, VendaEntrada, VendaSaida

router = APIRouter(prefix="/vendas", tags=["Vendas"], responses=RESPOSTAS_ERRO)
SAIDA = {"response_model": VendaSaida, "response_model_exclude_none": True}


@router.post("", status_code=201, summary="Registrar venda", **SAIDA)
def registrar_venda(dados: VendaEntrada, response: Response, vendas: ServicoVendas = Depends(obter_vendas)):
    """Confere a peça no Catalogo, dá baixa no Estoque e registra a venda, tudo de forma
    atômica. Responde 404 se a peça não existe e 409 ESTOQUE_INSUFICIENTE se faltar unidade."""
    venda = vendas.registrar_venda(dados.id_peca, dados.quantidade)
    response.headers["Location"] = venda["href"]
    return venda


@router.get("", response_model=list[VendaSaida], response_model_exclude_none=True,
            summary="Listar vendas")
def listar_vendas(id_peca: Optional[int] = Query(None, description="Só vendas desta peça"),
                  status: Optional[StatusVenda] = Query(None),
                  vendas: ServicoVendas = Depends(obter_vendas)):
    return vendas.listar_vendas(id_peca, status)


# Declarada antes de /{id_venda} para "resumo" não ser lido como id.
@router.get("/resumo", response_model=ResumoVendas, summary="Resumo do faturamento")
def resumo(vendas: ServicoVendas = Depends(obter_vendas)):
    return vendas.resumo()


@router.get("/{id_venda}", summary="Consultar uma venda", **SAIDA)
def consultar_venda(id_venda: int, vendas: ServicoVendas = Depends(obter_vendas)):
    return vendas.consultar_venda(id_venda)


@router.post("/{id_venda}/cancelar", summary="Cancelar venda (devolve ao estoque)", **SAIDA)
def cancelar_venda(id_venda: int, vendas: ServicoVendas = Depends(obter_vendas)):
    """Responde 409 OPERACAO_INVALIDA se a venda já estiver cancelada."""
    return vendas.cancelar_venda(id_venda)
