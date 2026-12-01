"""Montagem da aplicação: registra os 3 objetos distribuídos e define o protocolo HTTP.

Protocolo de requisição/resposta (equivalente ao doOperation/getRequest/sendReply do T2):
  * Requisição: método HTTP + URI do objeto remoto + corpo JSON (argumentos).
  * Resposta:   status HTTP + corpo JSON (resultado ou erro padronizado).
  * `X-Request-ID`: o cliente pode mandar um identificador; o servidor devolve o mesmo
    valor (ou gera um), como o `requestID` das mensagens do T2.
"""
import itertools
import logging
import time

from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import JSONResponse
from starlette.exceptions import HTTPException as StarletteHTTPException

from . import VERSAO
from .api import estoque, pecas, raiz, vendas
from .erros import ErroLoja
from .servicos import Loja

log = logging.getLogger("loja_api")

DESCRICAO = """
Reimplementação do serviço da loja de roupas (Trabalho 2) como **Web Service REST**.

Três objetos distribuídos, cada um com sua URI:

| Objeto | Recurso | Papel |
|---|---|---|
| Catalogo | `/pecas` | cadastro de camisetas e calças |
| Estoque | `/estoque` | quantidades, entrada e saída |
| Vendas | `/vendas` | vendas com baixa automática no estoque |

Erros sempre vêm como `{"erro": {"codigo": "...", "mensagem": "..."}}`.
"""

TAGS = [
    {"name": "Servico", "description": "Descoberta dos objetos distribuídos."},
    {"name": "Catalogo", "description": "Objeto distribuído 1 — peças (camisetas e calças)."},
    {"name": "Estoque", "description": "Objeto distribuído 2 — quantidades em estoque."},
    {"name": "Vendas", "description": "Objeto distribuído 3 — vendas e faturamento."},
]

CODIGOS_HTTP = {404: "NAO_ENCONTRADO", 405: "METODO_NAO_PERMITIDO"}


def _erro(status, codigo, mensagem, detalhes=None, headers=None):
    corpo = {"codigo": codigo, "mensagem": mensagem}
    if detalhes:
        corpo["detalhes"] = detalhes
    return JSONResponse(status_code=status, content={"erro": corpo}, headers=headers)


# Mensagens de validação do Pydantic traduzidas (as demais seguem em inglês).
TRADUCOES = {
    "missing": "Campo obrigatório.",
    "extra_forbidden": "Campo não reconhecido.",
    "json_invalid": "O corpo da requisição não é um JSON válido.",
    "model_attributes_type": "O corpo deve ser um objeto JSON.",
    "dict_type": "O corpo deve ser um objeto JSON.",
    "int_type": "Deve ser um número inteiro.",
    "int_parsing": "Deve ser um número inteiro.",
    "int_from_float": "Deve ser um número inteiro.",
    "float_type": "Deve ser um número.",
    "float_parsing": "Deve ser um número.",
    "string_type": "Deve ser um texto.",
    "bool_type": "Deve ser true ou false.",
    "bool_parsing": "Deve ser true ou false.",
    "string_too_short": "Não pode ser vazio.",
    "string_too_long": "Texto longo demais (máximo {max_length} caracteres).",
    "greater_than": "Deve ser maior que {gt}.",
    "greater_than_equal": "Deve ser maior ou igual a {ge}.",
    "less_than_equal": "Deve ser menor ou igual a {le}.",
    "literal_error": "Valor inválido. Use um de: {expected}.",
}


def _detalhe_validacao(e):
    loc = [str(p) for p in e.get("loc", ())]
    tipo = e.get("type", "")
    # loc vem como ("body", "preco"), ("path", "id_peca"), ("query", "tipo") ou só ("body",)
    if len(loc) > 1 and tipo != "json_invalid":
        campo = ".".join(loc[1:])
    else:
        campo = "corpo" if (not loc or loc[0] == "body") else loc[0]
    ctx = {}
    for chave, valor in (e.get("ctx") or {}).items():
        if isinstance(valor, float) and valor.is_integer():
            valor = int(valor)                       # "maior que 0" em vez de "maior que 0.0"
        elif isinstance(valor, str):
            valor = valor.replace(" or ", ", ")      # lista de valores do Literal
        ctx[chave] = valor
    try:
        mensagem = TRADUCOES[tipo].format(**ctx)
    except (KeyError, IndexError):
        mensagem = e.get("msg", "")
    return {"campo": campo, "mensagem": mensagem, "tipo": tipo}


def criar_app(arquivo_dados=None, exemplos=False):
    """Cria a aplicação. Sem `arquivo_dados`, o estado fica só em memória."""
    loja = Loja(arquivo_dados)
    if exemplos:
        loja.carregar_exemplos()

    app = FastAPI(title="Loja de Roupas — API", version=VERSAO, description=DESCRICAO,
                  openapi_tags=TAGS)
    app.state.loja = loja

    for modulo in (raiz, pecas, estoque, vendas):
        app.include_router(modulo.router)

    # Permite clientes rodando no navegador (JavaScript) de outra origem.
    app.add_middleware(CORSMiddleware, allow_origins=["*"], allow_methods=["*"],
                       allow_headers=["*"], expose_headers=["Location", "X-Request-ID"])

    contador = itertools.count(1)

    @app.middleware("http")
    async def protocolo_requisicao_resposta(request: Request, call_next):
        id_req = request.headers.get("X-Request-ID") or f"srv-{next(contador)}"
        inicio = time.perf_counter()
        resposta = await call_next(request)
        resposta.headers["X-Request-ID"] = id_req
        cliente = request.client.host if request.client else "?"
        log.info("[%s] %s %s %s -> %d (%.1f ms)", id_req, cliente, request.method,
                 request.url.path, resposta.status_code, (time.perf_counter() - inicio) * 1000)
        return resposta

    @app.exception_handler(ErroLoja)
    async def erro_loja(_request: Request, exc: ErroLoja):
        return _erro(exc.status_http, exc.codigo, exc.mensagem, exc.detalhes)

    @app.exception_handler(RequestValidationError)
    async def erro_validacao(_request: Request, exc: RequestValidationError):
        detalhes = [_detalhe_validacao(e) for e in exc.errors()]
        return _erro(422, "VALIDACAO", "Requisição com dados inválidos.", detalhes)

    @app.exception_handler(StarletteHTTPException)
    async def erro_http(request: Request, exc: StarletteHTTPException):
        codigo = CODIGOS_HTTP.get(exc.status_code, f"HTTP_{exc.status_code}")
        mensagem = exc.detail if isinstance(exc.detail, str) else str(exc.detail)
        if exc.status_code == 404 and mensagem == "Not Found":
            mensagem = f"Rota não encontrada: {request.method} {request.url.path}"
        elif exc.status_code == 405:
            mensagem = f"Método {request.method} não permitido em {request.url.path}"
        return _erro(exc.status_code, codigo, mensagem, headers=getattr(exc, "headers", None))

    return app
