"""Testes da API pelos três objetos distribuídos (sem abrir porta: usa o TestClient)."""
import json
import os
import tempfile
import unittest

from fastapi.testclient import TestClient

from loja_api.app import criar_app


def nova_api(arquivo=None, exemplos=False):
    return TestClient(criar_app(arquivo, exemplos=exemplos))


class TestServico(unittest.TestCase):
    def test_raiz_publica_os_tres_objetos(self):
        r = nova_api().get("/")
        self.assertEqual(r.status_code, 200)
        nomes = {o["nome"]: o["href"] for o in r.json()["objetos_distribuidos"]}
        self.assertEqual(nomes, {"Catalogo": "/pecas", "Estoque": "/estoque", "Vendas": "/vendas"})

    def test_request_id_e_devolvido(self):
        api = nova_api()
        self.assertEqual(api.get("/saude", headers={"X-Request-ID": "abc-1"}).headers["X-Request-ID"], "abc-1")
        self.assertTrue(api.get("/saude").headers["X-Request-ID"].startswith("srv-"))

    def test_rota_inexistente_e_metodo_errado_usam_formato_de_erro(self):
        api = nova_api()
        r = api.get("/nao-existe")
        self.assertEqual((r.status_code, r.json()["erro"]["codigo"]), (404, "NAO_ENCONTRADO"))
        r = api.put("/pecas/1", json={})
        self.assertEqual((r.status_code, r.json()["erro"]["codigo"]), (405, "METODO_NAO_PERMITIDO"))

    def test_contrato_openapi_tem_as_rotas(self):
        caminhos = nova_api().get("/openapi.json").json()["paths"]
        for c in ["/pecas", "/pecas/camisetas", "/pecas/calcas", "/pecas/{id_peca}", "/estoque",
                  "/estoque/{id_peca}/entrada", "/estoque/{id_peca}/saida", "/vendas",
                  "/vendas/resumo", "/vendas/{id_venda}/cancelar"]:
            self.assertIn(c, caminhos)


class TestCatalogo(unittest.TestCase):
    def setUp(self):
        self.api = nova_api()

    def test_cadastrar_camiseta_e_calca(self):
        r = self.api.post("/pecas/camisetas", json={"nome": "Camiseta Polo", "preco": 89.9, "tamanho": "m"})
        self.assertEqual(r.status_code, 201)
        self.assertEqual(r.headers["Location"], "/pecas/1")
        self.assertEqual(r.json(), {"id_peca": 1, "tipo": "camiseta", "nome": "Camiseta Polo",
                                    "preco": 89.9, "tamanho": "M", "href": "/pecas/1"})
        r = self.api.post("/pecas/calcas", json={"nome": "Calça Jeans", "preco": 120.5,
                                                 "material": "Denim", "quantidade_inicial": 4})
        self.assertEqual(r.status_code, 201)
        self.assertNotIn("tamanho", r.json())
        self.assertEqual(self.api.get("/estoque/2").json()["quantidade"], 4)

    def test_listar_com_filtro(self):
        self.api.post("/pecas/camisetas", json={"nome": "A", "preco": 10, "tamanho": "P"})
        self.api.post("/pecas/calcas", json={"nome": "B", "preco": 20, "material": "Linho"})
        self.assertEqual(len(self.api.get("/pecas").json()), 2)
        self.assertEqual([p["nome"] for p in self.api.get("/pecas?tipo=calca").json()], ["B"])
        self.assertEqual(self.api.get("/pecas?tipo=sapato").status_code, 422)

    def test_validacao(self):
        r = self.api.post("/pecas/camisetas", json={"nome": "", "preco": -5, "tamanho": "XXL", "cor": "azul"})
        self.assertEqual(r.status_code, 422)
        erro = r.json()["erro"]
        self.assertEqual(erro["codigo"], "VALIDACAO")
        self.assertEqual({d["campo"] for d in erro["detalhes"]}, {"nome", "preco", "tamanho", "cor"})
        r = self.api.post("/pecas/calcas", content="não é json", headers={"Content-Type": "application/json"})
        self.assertEqual(r.json()["erro"]["detalhes"][0]["campo"], "corpo")

    def test_atualizar_parcial(self):
        self.api.post("/pecas/camisetas", json={"nome": "A", "preco": 10, "tamanho": "P"})
        r = self.api.patch("/pecas/1", json={"preco": 15.5, "tamanho": "gg"})
        self.assertEqual((r.status_code, r.json()["preco"], r.json()["tamanho"]), (200, 15.5, "GG"))
        r = self.api.patch("/pecas/1", json={"material": "Algodão"})
        self.assertEqual((r.status_code, r.json()["erro"]["codigo"]), (422, "DADOS_INVALIDOS"))
        self.assertEqual(self.api.patch("/pecas/1", json={}).status_code, 422)
        self.assertEqual(self.api.patch("/pecas/99", json={"nome": "X"}).status_code, 404)

    def test_remover_tira_do_estoque(self):
        self.api.post("/pecas/camisetas", json={"nome": "A", "preco": 10, "tamanho": "P"})
        self.assertEqual(self.api.delete("/pecas/1").status_code, 204)
        self.assertEqual(self.api.get("/pecas/1").status_code, 404)
        self.assertEqual(self.api.get("/estoque/1").status_code, 404)
        self.assertEqual(self.api.delete("/pecas/1").status_code, 404)


class TestEstoque(unittest.TestCase):
    def setUp(self):
        self.api = nova_api()
        self.api.post("/pecas/calcas", json={"nome": "Jeans", "preco": 100, "material": "Denim",
                                             "quantidade_inicial": 2})

    def test_entrada_e_saida(self):
        r = self.api.post("/estoque/1/entrada", json={"quantidade": 3})
        self.assertEqual((r.json()["quantidade"], r.json()["subtotal"]), (5, 500.0))
        r = self.api.post("/estoque/1/saida", json={"quantidade": 5})
        self.assertEqual((r.json()["quantidade"], r.json()["disponivel"]), (0, False))

    def test_saida_maior_que_o_disponivel(self):
        r = self.api.post("/estoque/1/saida", json={"quantidade": 3})
        self.assertEqual((r.status_code, r.json()["erro"]["codigo"]), (409, "ESTOQUE_INSUFICIENTE"))
        self.assertEqual(self.api.get("/estoque/1").json()["quantidade"], 2)

    def test_quantidade_invalida(self):
        for q in (0, -1, 1.5, "2", True):
            self.assertEqual(self.api.post("/estoque/1/entrada", json={"quantidade": q}).status_code, 422, q)

    def test_totais_e_filtro(self):
        self.api.post("/pecas/camisetas", json={"nome": "Polo", "preco": 50, "tamanho": "M"})
        e = self.api.get("/estoque").json()
        self.assertEqual((e["total_itens"], e["total_pecas"], e["valor_total"]), (2, 2, 200.0))
        self.assertEqual(self.api.get("/estoque?apenas_disponiveis=true").json()["total_itens"], 1)


class TestVendas(unittest.TestCase):
    def setUp(self):
        self.api = nova_api(exemplos=True)  # peça 1: Camiseta Polo 89.90, 10 unidades

    def test_venda_da_baixa_no_estoque(self):
        r = self.api.post("/vendas", json={"id_peca": 1, "quantidade": 3})
        self.assertEqual(r.status_code, 201)
        v = r.json()
        self.assertEqual((v["id_venda"], v["total"], v["status"], v["href"]), (1, 269.7, "concluida", "/vendas/1"))
        self.assertEqual(v["peca_roupa"]["href"], "/pecas/1")
        self.assertEqual(r.headers["Location"], "/vendas/1")
        self.assertEqual(self.api.get("/estoque/1").json()["quantidade"], 7)

    def test_venda_sem_estoque_nao_muda_nada(self):
        r = self.api.post("/vendas", json={"id_peca": 4, "quantidade": 50})
        self.assertEqual((r.status_code, r.json()["erro"]["codigo"]), (409, "ESTOQUE_INSUFICIENTE"))
        self.assertEqual(self.api.get("/vendas").json(), [])
        self.assertEqual(self.api.get("/estoque/4").json()["quantidade"], 4)

    def test_venda_de_peca_inexistente(self):
        r = self.api.post("/vendas", json={"id_peca": 99, "quantidade": 1})
        self.assertEqual(r.status_code, 404)

    def test_preco_fica_congelado(self):
        self.api.post("/vendas", json={"id_peca": 1, "quantidade": 1})
        self.api.patch("/pecas/1", json={"preco": 200})
        v = self.api.get("/vendas/1").json()
        self.assertEqual((v["preco_unitario"], v["total"]), (89.9, 89.9))

    def test_cancelar_devolve_ao_estoque(self):
        self.api.post("/vendas", json={"id_peca": 1, "quantidade": 4})
        r = self.api.post("/vendas/1/cancelar")
        self.assertEqual(r.json()["status"], "cancelada")
        self.assertEqual(self.api.get("/estoque/1").json()["quantidade"], 10)
        r = self.api.post("/vendas/1/cancelar")
        self.assertEqual((r.status_code, r.json()["erro"]["codigo"]), (409, "OPERACAO_INVALIDA"))

    def test_venda_continua_no_historico_apos_remover_peca(self):
        self.api.post("/vendas", json={"id_peca": 3, "quantidade": 1})
        self.api.delete("/pecas/3")
        self.assertEqual(self.api.get("/vendas/1").json()["peca_roupa"]["nome"], "Calça Jeans")
        self.assertEqual(self.api.post("/vendas/1/cancelar").status_code, 200)

    def test_filtros_e_resumo(self):
        self.api.post("/vendas", json={"id_peca": 1, "quantidade": 2})   # 179.80
        self.api.post("/vendas", json={"id_peca": 3, "quantidade": 1})   # 120.50
        self.api.post("/vendas", json={"id_peca": 1, "quantidade": 1})   # 89.90 (será cancelada)
        self.api.post("/vendas/3/cancelar")
        self.assertEqual(len(self.api.get("/vendas?id_peca=1").json()), 2)
        self.assertEqual(len(self.api.get("/vendas?status=cancelada").json()), 1)
        r = self.api.get("/vendas/resumo").json()
        self.assertEqual((r["total_vendas"], r["vendas_canceladas"], r["pecas_vendidas"]), (2, 1, 3))
        self.assertEqual((r["faturamento"], r["ticket_medio"]), (300.3, 150.15))
        self.assertEqual(r["por_tipo"]["calca"], {"vendas": 1, "pecas": 1, "faturamento": 120.5})
        self.assertEqual(self.api.get("/vendas/999").status_code, 404)


class TestPersistencia(unittest.TestCase):
    def test_estado_sobrevive_ao_reinicio(self):
        with tempfile.TemporaryDirectory() as d:
            arq = os.path.join(d, "loja.json")
            api = nova_api(arq, exemplos=True)
            api.post("/vendas", json={"id_peca": 1, "quantidade": 2})
            api.delete("/pecas/2")
            api.post("/pecas/calcas", json={"nome": "Nova", "preco": 10, "material": "Lã"})  # id 5

            api2 = nova_api(arq, exemplos=True)  # exemplos não duplicam: catálogo já tem peças
            self.assertEqual([p["id_peca"] for p in api2.get("/pecas").json()], [1, 3, 4, 5])
            self.assertEqual(api2.get("/estoque/1").json()["quantidade"], 8)
            self.assertEqual(api2.get("/vendas/1").json()["total"], 179.8)
            # contadores continuam de onde pararam
            r = api2.post("/pecas/camisetas", json={"nome": "X", "preco": 1, "tamanho": "P"})
            self.assertEqual(r.json()["id_peca"], 6)
            self.assertEqual(api2.post("/vendas", json={"id_peca": 1, "quantidade": 1}).json()["id_venda"], 2)
            with open(arq, encoding="utf-8") as f:
                self.assertEqual(json.load(f)["versao"], 1)

    def test_erro_nao_grava(self):
        with tempfile.TemporaryDirectory() as d:
            arq = os.path.join(d, "loja.json")
            api = nova_api(arq, exemplos=True)
            antes = os.path.getmtime(arq)
            os.utime(arq, (antes - 10, antes - 10))
            api.post("/vendas", json={"id_peca": 4, "quantidade": 999})  # 409
            self.assertEqual(os.path.getmtime(arq), antes - 10)


if __name__ == "__main__":
    unittest.main()
