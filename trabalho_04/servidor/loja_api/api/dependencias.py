"""Injeção de dependência: cada rota pede ao registro o objeto distribuído de que precisa."""
from fastapi import Request

from ..servicos import ServicoCatalogo, ServicoEstoque, ServicoVendas


def obter_catalogo(request: Request) -> ServicoCatalogo:
    return request.app.state.loja.registro.obter("Catalogo")


def obter_estoque(request: Request) -> ServicoEstoque:
    return request.app.state.loja.registro.obter("Estoque")


def obter_vendas(request: Request) -> ServicoVendas:
    return request.app.state.loja.registro.obter("Vendas")
