"""Registro dos objetos distribuídos (o papel do "binder"/rmiregistry no Trabalho 2).

`criar_loja` monta os três objetos, liga as dependências entre eles (interfaces
requeridas) e, se houver arquivo de dados, recupera o estado e liga a persistência.
A raiz da API (`GET /`) publica este registro para os clientes descobrirem os objetos.
"""
from ..persistencia import Persistencia
from .base import Contexto
from .catalogo import ServicoCatalogo
from .estoque import ServicoEstoque
from .vendas import ServicoVendas


class RegistroObjetos:
    def __init__(self):
        self._objetos = {}

    def registrar(self, objeto):
        self._objetos[objeto.nome] = objeto
        return objeto

    def obter(self, nome):
        return self._objetos[nome]

    def listar(self):
        return [o.info() for o in self._objetos.values()]


class Loja:
    """Agrupa o contexto compartilhado, os três objetos e a persistência."""

    def __init__(self, arquivo_dados=None):
        self.contexto = Contexto()
        self.estoque = ServicoEstoque(self.contexto)
        self.catalogo = ServicoCatalogo(self.contexto, self.estoque)
        self.vendas = ServicoVendas(self.contexto, self.catalogo, self.estoque)

        self.registro = RegistroObjetos()
        for objeto in (self.catalogo, self.estoque, self.vendas):
            self.registro.registrar(objeto)

        self.persistencia = Persistencia(arquivo_dados) if arquivo_dados else None
        if self.persistencia:
            estado = self.persistencia.carregar()
            if estado:
                self.importar(estado)
            self.contexto.ao_confirmar = self.salvar

    def exportar(self):
        return {
            "catalogo": self.catalogo.exportar(),
            "estoque": self.estoque.exportar(),
            "vendas": self.vendas.exportar(),
        }

    def importar(self, estado):
        with self.contexto.leitura():
            self.catalogo.importar(estado.get("catalogo", {}))
            self.estoque.importar(estado.get("estoque", {}), self.catalogo)
            self.vendas.importar(estado.get("vendas", {}))

    def salvar(self):
        if self.persistencia:
            self.persistencia.salvar(self.exportar())

    def carregar_exemplos(self):
        """Peças de exemplo para a demonstração (só se o catálogo estiver vazio)."""
        if self.catalogo.pecas:
            return False
        with self.contexto.transacao():
            self.catalogo.adicionar_camiseta("Camiseta Polo", 89.90, "M", 10)
            self.catalogo.adicionar_camiseta("Camiseta Básica", 49.90, "G", 25)
            self.catalogo.adicionar_calca("Calça Jeans", 120.50, "Denim", 8)
            self.catalogo.adicionar_calca("Calça Social", 159.00, "Linho", 4)
        return True
