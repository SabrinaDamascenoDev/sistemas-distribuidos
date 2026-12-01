"""Teste ponta a ponta: sobe o servidor de verdade (uvicorn) numa porta livre e faz
requisições HTTP reais, inclusive concorrentes, como fariam os clientes da dupla."""
import json
import threading
import time
import unittest
import urllib.error
import urllib.request
from concurrent.futures import ThreadPoolExecutor

import uvicorn

from loja_api.app import criar_app


class ServidorReal:
    def __init__(self):
        self.app = criar_app()
        self.servidor = uvicorn.Server(uvicorn.Config(self.app, host="127.0.0.1", port=0, log_level="warning"))
        self.thread = threading.Thread(target=self.servidor.run, daemon=True)

    def __enter__(self):
        self.thread.start()
        limite = time.time() + 10
        while not self.servidor.started:
            if time.time() > limite:
                raise RuntimeError("servidor não subiu")
            time.sleep(0.02)
        porta = self.servidor.servers[0].sockets[0].getsockname()[1]
        self.base = f"http://127.0.0.1:{porta}"
        return self

    def __exit__(self, *exc):
        self.servidor.should_exit = True
        self.thread.join(timeout=10)

    def chamar(self, metodo, caminho, corpo=None):
        dados = None if corpo is None else json.dumps(corpo).encode()
        req = urllib.request.Request(self.base + caminho, data=dados, method=metodo,
                                     headers={"Content-Type": "application/json"})
        try:
            with urllib.request.urlopen(req, timeout=10) as r:
                return r.status, json.loads(r.read() or b"null")
        except urllib.error.HTTPError as e:
            return e.code, json.loads(e.read())


class TestHttpReal(unittest.TestCase):
    def test_fluxo_completo_e_vendas_concorrentes(self):
        with ServidorReal() as s:
            status, peca = s.chamar("POST", "/pecas/camisetas",
                                    {"nome": "Última Leva", "preco": 50, "tamanho": "M", "quantidade_inicial": 5})
            self.assertEqual(status, 201)

            # 20 clientes tentam comprar 1 unidade ao mesmo tempo: só 5 podem conseguir.
            def comprar(_):
                return s.chamar("POST", "/vendas", {"id_peca": peca["id_peca"], "quantidade": 1})[0]

            with ThreadPoolExecutor(max_workers=20) as pool:
                resultados = list(pool.map(comprar, range(20)))

            self.assertEqual(resultados.count(201), 5)
            self.assertEqual(resultados.count(409), 15)
            self.assertEqual(s.chamar("GET", f"/estoque/{peca['id_peca']}")[1]["quantidade"], 0)
            ids = sorted(v["id_venda"] for v in s.chamar("GET", "/vendas")[1])
            self.assertEqual(ids, [1, 2, 3, 4, 5])
            self.assertEqual(s.chamar("GET", "/vendas/resumo")[1]["faturamento"], 250.0)


if __name__ == "__main__":
    unittest.main()
