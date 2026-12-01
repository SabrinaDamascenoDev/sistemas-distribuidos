"""Interface remota do objeto distribuído Catalogo (/pecas)."""
from typing import Optional

from fastapi import APIRouter, Depends, Query, Response

from ..erros import DadosInvalidos
from ..servicos import ServicoCatalogo
from .dependencias import obter_catalogo
from .esquemas import RESPOSTAS_ERRO, CalcaEntrada, CamisetaEntrada, PecaAtualizacao, PecaSaida, TipoPeca

router = APIRouter(prefix="/pecas", tags=["Catalogo"], responses=RESPOSTAS_ERRO)
SAIDA = {"response_model": PecaSaida, "response_model_exclude_none": True}


@router.get("", response_model=list[PecaSaida], response_model_exclude_none=True,
            summary="Listar peças do catálogo")
def listar_pecas(tipo: Optional[TipoPeca] = Query(None, description="Filtra por tipo"),
                 catalogo: ServicoCatalogo = Depends(obter_catalogo)):
    return catalogo.listar_pecas(tipo)


@router.get("/{id_peca}", summary="Consultar uma peça", **SAIDA)
def consultar_peca(id_peca: int, catalogo: ServicoCatalogo = Depends(obter_catalogo)):
    return catalogo.consultar_peca(id_peca)


@router.post("/camisetas", status_code=201, summary="Cadastrar camiseta", **SAIDA)
def adicionar_camiseta(dados: CamisetaEntrada, response: Response,
                       catalogo: ServicoCatalogo = Depends(obter_catalogo)):
    """Cria a camiseta e já a registra no Estoque com `quantidade_inicial` unidades.
    O cabeçalho `Location` traz a referência do novo objeto."""
    peca = catalogo.adicionar_camiseta(**dados.model_dump())
    response.headers["Location"] = peca["href"]
    return peca


@router.post("/calcas", status_code=201, summary="Cadastrar calça", **SAIDA)
def adicionar_calca(dados: CalcaEntrada, response: Response,
                    catalogo: ServicoCatalogo = Depends(obter_catalogo)):
    """Cria a calça e já a registra no Estoque com `quantidade_inicial` unidades."""
    peca = catalogo.adicionar_calca(**dados.model_dump())
    response.headers["Location"] = peca["href"]
    return peca


@router.patch("/{id_peca}", summary="Alterar dados de uma peça", **SAIDA)
def atualizar_peca(id_peca: int, dados: PecaAtualizacao,
                   catalogo: ServicoCatalogo = Depends(obter_catalogo)):
    campos = dados.model_dump(exclude_unset=True, exclude_none=True)
    if not campos:
        raise DadosInvalidos("Envie ao menos um campo para alterar (nome, preco, tamanho ou material).")
    return catalogo.atualizar_peca(id_peca, campos)


@router.delete("/{id_peca}", status_code=204, summary="Remover peça do catálogo e do estoque")
def remover_peca(id_peca: int, catalogo: ServicoCatalogo = Depends(obter_catalogo)):
    """As vendas já feitas com esta peça continuam no histórico."""
    catalogo.remover_peca(id_peca)
    return Response(status_code=204)
