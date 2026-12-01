"""Ponto de entrada do servidor:  python -m loja_api [opções]

Exemplos:
    python -m loja_api                      # 0.0.0.0:8000, dados em dados/loja.json
    python -m loja_api --exemplos           # já cadastra 4 peças se o catálogo estiver vazio
    python -m loja_api --port 9000 --sem-persistencia
    python -m loja_api --exportar-openapi openapi.json
"""
import argparse
import json
import logging
from pathlib import Path

import uvicorn

from .app import criar_app

RAIZ_PROJETO = Path(__file__).resolve().parent.parent
ARQUIVO_PADRAO = RAIZ_PROJETO / "dados" / "loja.json"


def main(argv=None):
    p = argparse.ArgumentParser(prog="python -m loja_api", description="Servidor REST da loja de roupas.")
    p.add_argument("--host", default="0.0.0.0",
                   help="Interface de rede (padrão 0.0.0.0: aceita conexões de outras máquinas)")
    p.add_argument("--port", type=int, default=8000, help="Porta HTTP (padrão 8000)")
    p.add_argument("--dados", default=str(ARQUIVO_PADRAO), help="Arquivo JSON onde o estado é salvo")
    p.add_argument("--sem-persistencia", action="store_true", help="Mantém o estado só em memória")
    p.add_argument("--exemplos", action="store_true", help="Cadastra peças de exemplo se o catálogo estiver vazio")
    p.add_argument("--exportar-openapi", metavar="ARQUIVO",
                   help="Só grava o contrato OpenAPI (JSON) no arquivo e sai")
    args = p.parse_args(argv)

    if args.exportar_openapi:
        app = criar_app()
        Path(args.exportar_openapi).write_text(
            json.dumps(app.openapi(), ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        print(f"Contrato OpenAPI salvo em {args.exportar_openapi}")
        return

    logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s", datefmt="%H:%M:%S")
    arquivo = None if args.sem_persistencia else args.dados
    app = criar_app(arquivo, exemplos=args.exemplos)

    loja = app.state.loja
    print("=" * 64)
    print(" Loja de Roupas — Web Service REST")
    print(f" Escutando em http://{args.host}:{args.port}")
    print(f" Documentação interativa: http://localhost:{args.port}/docs")
    print(f" Estado: {arquivo or 'somente em memória'}")
    print(f" Peças: {len(loja.catalogo.pecas)} | Vendas: {len(loja.vendas.vendas)}")
    print(" Objetos distribuídos:")
    for o in loja.registro.listar():
        print(f"   - {o['nome']:<9} {o['href']}")
    print("=" * 64)

    # access_log desligado: o middleware já registra cada requisição com o X-Request-ID.
    uvicorn.run(app, host=args.host, port=args.port, access_log=False, log_level="info")


if __name__ == "__main__":
    main()
