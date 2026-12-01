"""Erros de negócio da loja.

Cada erro carrega um código estável (usado pelos clientes para decidir o que fazer)
e o status HTTP correspondente. A camada `api` converte qualquer `ErroLoja` em uma
resposta JSON no formato:

    {"erro": {"codigo": "ESTOQUE_INSUFICIENTE", "mensagem": "..."}}
"""


class ErroLoja(Exception):
    status_http = 400
    codigo = "ERRO_LOJA"

    def __init__(self, mensagem, detalhes=None):
        super().__init__(mensagem)
        self.mensagem = mensagem
        self.detalhes = detalhes


class NaoEncontrado(ErroLoja):
    status_http = 404
    codigo = "NAO_ENCONTRADO"


class EstoqueInsuficiente(ErroLoja):
    status_http = 409
    codigo = "ESTOQUE_INSUFICIENTE"


class OperacaoInvalida(ErroLoja):
    """A requisição é bem formada, mas não faz sentido no estado atual (ex.: cancelar duas vezes)."""
    status_http = 409
    codigo = "OPERACAO_INVALIDA"


class DadosInvalidos(ErroLoja):
    status_http = 422
    codigo = "DADOS_INVALIDOS"
