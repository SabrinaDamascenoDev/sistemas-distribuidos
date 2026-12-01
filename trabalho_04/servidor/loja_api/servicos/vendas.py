from ..erros import DadosInvalidos, NaoEncontrado
from ..models import CANCELADA, CONCLUIDA, Venda, peca_de_dict
from .base import ObjetoDistribuido


class ServicoVendas(ObjetoDistribuido):
    """Objeto distribuído 3: registro, consulta e cancelamento de vendas.

    Interfaces requeridas: Catalogo (para achar a peça) e Estoque (para dar baixa/devolver).
    """

    nome = "Vendas"
    caminho = "/vendas"
    descricao = "Registro de vendas com baixa no estoque, cancelamento e resumo do faturamento."

    def __init__(self, contexto, catalogo, estoque):
        super().__init__(contexto)
        self._catalogo = catalogo
        self._estoque = estoque
        self.vendas = {}  # id_venda -> Venda
        self._proximo_id = 1

    # ---- métodos remotos ---------------------------------------------------------------
    def registrar_venda(self, id_peca, quantidade):
        if not isinstance(quantidade, int) or quantidade <= 0:
            raise DadosInvalidos("A quantidade deve ser um inteiro maior que zero.")
        # Uma única transação: ou tudo acontece (baixa + venda) ou nada muda.
        with self._ctx.transacao():
            peca = self._catalogo.obter(id_peca)          # referência ao objeto remoto
            self._estoque.saida(id_peca, quantidade)      # pode lançar EstoqueInsuficiente
            venda = Venda(self._proximo_id, peca, quantidade)
            self._proximo_id += 1
            self.vendas[venda.id_venda] = venda
            return venda.to_dict()

    def listar_vendas(self, id_peca=None, status=None):
        with self._ctx.leitura():
            vendas = [self.vendas[k] for k in sorted(self.vendas)]
            if id_peca is not None:
                vendas = [v for v in vendas if v.peca_roupa.id_peca == id_peca]
            if status:
                vendas = [v for v in vendas if v.status == status]
            return [v.to_dict() for v in vendas]

    def consultar_venda(self, id_venda):
        with self._ctx.leitura():
            return self._obter(id_venda).to_dict()

    def cancelar_venda(self, id_venda):
        """Cancela a venda e devolve as peças ao estoque (se a peça ainda existir)."""
        with self._ctx.transacao():
            venda = self._obter(id_venda)
            venda.cancelar()
            id_peca = venda.peca_roupa.id_peca
            if self._estoque.possui(id_peca):
                self._estoque.entrada(id_peca, venda.quantidade)
            return venda.to_dict()

    def resumo(self):
        with self._ctx.leitura():
            concluidas = [v for v in self.vendas.values() if v.status == CONCLUIDA]
            faturamento = round(sum(v.total for v in concluidas), 2)
            por_tipo = {}
            for v in concluidas:
                t = por_tipo.setdefault(v.peca_roupa.tipo, {"vendas": 0, "pecas": 0, "faturamento": 0.0})
                t["vendas"] += 1
                t["pecas"] += v.quantidade
                t["faturamento"] = round(t["faturamento"] + v.total, 2)
            return {
                "total_vendas": len(concluidas),
                "vendas_canceladas": sum(1 for v in self.vendas.values() if v.status == CANCELADA),
                "pecas_vendidas": sum(v.quantidade for v in concluidas),
                "faturamento": faturamento,
                "ticket_medio": round(faturamento / len(concluidas), 2) if concluidas else 0.0,
                "por_tipo": por_tipo,
            }

    # ---- persistência ----------------------------------------------------------------
    def exportar(self):
        return {"proximo_id": self._proximo_id,
                "vendas": [self.vendas[k].to_dict() for k in sorted(self.vendas)]}

    def importar(self, dados):
        self.vendas = {}
        for d in dados.get("vendas", []):
            snapshot = d["peca_roupa"]
            # Mantém a agregação: se a peça ainda está no catálogo, a venda aponta para o mesmo objeto.
            peca = self._catalogo.pecas.get(snapshot["id_peca"]) or peca_de_dict(snapshot)
            venda = Venda(d["id_venda"], peca, d["quantidade"], d["preco_unitario"],
                          d["data_hora"], d["status"])
            self.vendas[venda.id_venda] = venda
        self._proximo_id = max(dados.get("proximo_id", 1), max(self.vendas, default=0) + 1)

    def _obter(self, id_venda):
        venda = self.vendas.get(id_venda)
        if venda is None:
            raise NaoEncontrado(f"Venda {id_venda} não encontrada.")
        return venda
