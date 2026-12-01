from ..erros import EstoqueInsuficiente, NaoEncontrado


class ItemEstoque:
    """Agregação ("tem-um"): o item de estoque aponta para o MESMO objeto PecaRoupa do catálogo."""

    def __init__(self, peca, quantidade=0):
        self.peca = peca
        self.quantidade = quantidade

    @property
    def href(self):
        return f"/estoque/{self.peca.id_peca}"

    @property
    def subtotal(self):
        return round(self.peca.preco * self.quantidade, 2)

    def entrada(self, quantidade):
        self.quantidade += quantidade

    def saida(self, quantidade):
        if quantidade > self.quantidade:
            raise EstoqueInsuficiente(
                f"Estoque insuficiente para '{self.peca.nome}': "
                f"pedido {quantidade}, disponível {self.quantidade}.",
                detalhes=[{"id_peca": self.peca.id_peca, "disponivel": self.quantidade,
                           "solicitado": quantidade}],
            )
        self.quantidade -= quantidade

    def to_dict(self):
        return {
            "peca": self.peca.to_dict(),
            "quantidade": self.quantidade,
            "subtotal": self.subtotal,
            "disponivel": self.quantidade > 0,
            "href": self.href,
        }


class Estoque:
    """Agregação ("tem-um"): o estoque possui uma coleção de itens, cada um com sua PecaRoupa."""

    def __init__(self):
        self.itens = {}  # id_peca -> ItemEstoque

    def adicionar_item(self, peca, quantidade=0):
        item = ItemEstoque(peca, quantidade)
        self.itens[peca.id_peca] = item
        return item

    def remover_item(self, id_peca):
        self.itens.pop(id_peca, None)

    def obter(self, id_peca):
        item = self.itens.get(id_peca)
        if item is None:
            raise NaoEncontrado(f"A peça {id_peca} não está no estoque.")
        return item

    def listar(self):
        return [self.itens[k] for k in sorted(self.itens)]

    def to_dict(self, itens=None):
        itens = self.listar() if itens is None else itens
        return {
            "itens": [i.to_dict() for i in itens],
            "total_itens": len(itens),
            "total_pecas": sum(i.quantidade for i in itens),
            "valor_total": round(sum(i.subtotal for i in itens), 2),
        }
