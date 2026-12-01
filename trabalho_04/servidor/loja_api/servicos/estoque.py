from ..erros import DadosInvalidos
from ..models import Estoque
from .base import ObjetoDistribuido


class ServicoEstoque(ObjetoDistribuido):
    """Objeto distribuído 2: quantidades em estoque de cada peça do catálogo."""

    nome = "Estoque"
    caminho = "/estoque"
    descricao = "Quantidades disponíveis, entrada (reposição) e saída (baixa) de peças."

    def __init__(self, contexto):
        super().__init__(contexto)
        self.estoque = Estoque()

    # ---- usados pelos outros objetos distribuídos ---------------------------------
    def registrar_peca(self, peca, quantidade=0):
        with self._ctx.transacao():
            return self.estoque.adicionar_item(peca, quantidade)

    def remover_peca(self, id_peca):
        with self._ctx.transacao():
            self.estoque.remover_item(id_peca)

    def possui(self, id_peca):
        with self._ctx.leitura():
            return id_peca in self.estoque.itens

    # ---- métodos remotos -----------------------------------------------------------
    def consultar_estoque(self, apenas_disponiveis=False):
        with self._ctx.leitura():
            itens = self.estoque.listar()
            if apenas_disponiveis:
                itens = [i for i in itens if i.quantidade > 0]
            return self.estoque.to_dict(itens)

    def consultar_item(self, id_peca):
        with self._ctx.leitura():
            return self.estoque.obter(id_peca).to_dict()

    def entrada(self, id_peca, quantidade):
        _validar_quantidade(quantidade)
        with self._ctx.transacao():
            item = self.estoque.obter(id_peca)
            item.entrada(quantidade)
            return item.to_dict()

    def saida(self, id_peca, quantidade):
        _validar_quantidade(quantidade)
        with self._ctx.transacao():
            item = self.estoque.obter(id_peca)
            item.saida(quantidade)
            return item.to_dict()

    # ---- persistência ----------------------------------------------------------------
    def exportar(self):
        return {"itens": [{"id_peca": i.peca.id_peca, "quantidade": i.quantidade}
                          for i in self.estoque.listar()]}

    def importar(self, dados, catalogo):
        self.estoque = Estoque()
        for d in dados.get("itens", []):
            peca = catalogo.pecas.get(d["id_peca"])
            if peca is not None:
                self.estoque.adicionar_item(peca, d["quantidade"])


def _validar_quantidade(quantidade):
    if not isinstance(quantidade, int) or isinstance(quantidade, bool) or quantidade <= 0:
        raise DadosInvalidos("A quantidade deve ser um inteiro maior que zero.")
