"""Interface remota do objeto distribuído Estoque (/estoque)."""
from fastapi import APIRouter, Depends, Query

from ..servicos import ServicoEstoque
from .dependencias import obter_estoque
from .esquemas import RESPOSTAS_ERRO, EstoqueSaida, ItemEstoqueSaida, MovimentacaoEstoque

router = APIRouter(prefix="/estoque", tags=["Estoque"], responses=RESPOSTAS_ERRO)
SAIDA = {"response_model": ItemEstoqueSaida, "response_model_exclude_none": True}


@router.get("", response_model=EstoqueSaida, response_model_exclude_none=True,
            summary="Consultar o estoque completo")
def consultar_estoque(apenas_disponiveis: bool = Query(False, description="Esconde itens zerados"),
                      estoque: ServicoEstoque = Depends(obter_estoque)):
    return estoque.consultar_estoque(apenas_disponiveis)


@router.get("/{id_peca}", summary="Consultar o estoque de uma peça", **SAIDA)
def consultar_item(id_peca: int, estoque: ServicoEstoque = Depends(obter_estoque)):
    return estoque.consultar_item(id_peca)


@router.post("/{id_peca}/entrada", summary="Repor unidades (entrada)", **SAIDA)
def entrada(id_peca: int, dados: MovimentacaoEstoque, estoque: ServicoEstoque = Depends(obter_estoque)):
    return estoque.entrada(id_peca, dados.quantidade)


@router.post("/{id_peca}/saida", summary="Dar baixa manual (saída)", **SAIDA)
def saida(id_peca: int, dados: MovimentacaoEstoque, estoque: ServicoEstoque = Depends(obter_estoque)):
    """Para perdas/avarias. Vendas dão baixa sozinhas via POST /vendas.
    Responde 409 ESTOQUE_INSUFICIENTE se não houver unidades suficientes."""
    return estoque.saida(id_peca, dados.quantidade)
