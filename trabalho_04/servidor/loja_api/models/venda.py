from datetime import datetime

from ..erros import OperacaoInvalida

CONCLUIDA = "concluida"
CANCELADA = "cancelada"


def _agora():
    return datetime.now().astimezone().isoformat(timespec="seconds")


class Venda:
    """Agregação ("tem-um"): a venda guarda a referência para a PecaRoupa vendida.

    O preço é congelado em `preco_unitario` no momento da venda, para que uma mudança
    de preço no catálogo não altere vendas antigas.
    """

    def __init__(self, id_venda, peca_roupa, quantidade, preco_unitario=None,
                 data_hora=None, status=CONCLUIDA):
        self.id_venda = id_venda
        self.peca_roupa = peca_roupa
        self.quantidade = quantidade
        self.preco_unitario = peca_roupa.preco if preco_unitario is None else preco_unitario
        self.data_hora = data_hora or _agora()
        self.status = status

    @property
    def total(self):
        return round(self.preco_unitario * self.quantidade, 2)

    @property
    def href(self):
        return f"/vendas/{self.id_venda}"

    def cancelar(self):
        if self.status == CANCELADA:
            raise OperacaoInvalida(f"A venda {self.id_venda} já está cancelada.")
        self.status = CANCELADA

    def to_dict(self):
        return {
            "id_venda": self.id_venda,
            "peca_roupa": self.peca_roupa.to_dict(),
            "quantidade": self.quantidade,
            "preco_unitario": self.preco_unitario,
            "total": self.total,
            "data_hora": self.data_hora,
            "status": self.status,
            "href": self.href,
        }
