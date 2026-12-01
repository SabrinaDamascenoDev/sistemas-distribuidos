"""Descoberta dos objetos distribuídos e verificação de saúde."""
from fastapi import APIRouter, Request

from .. import VERSAO
from .esquemas import RaizSaida

router = APIRouter(tags=["Servico"])


@router.get("/", response_model=RaizSaida, summary="Objetos distribuídos disponíveis")
def raiz(request: Request):
    """Funciona como o registro (binder) do Trabalho 2: lista os objetos remotos e onde estão."""
    return {
        "servico": "Loja de Roupas — Web Service REST",
        "versao": VERSAO,
        "objetos_distribuidos": request.app.state.loja.registro.listar(),
        "documentacao": "/docs",
        "contrato_openapi": "/openapi.json",
    }


@router.get("/saude", summary="Verificação de saúde")
def saude():
    return {"status": "ok"}
