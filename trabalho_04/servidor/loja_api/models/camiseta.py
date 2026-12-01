from .peca_de_roupa import PecaRoupa

TAMANHOS = ("PP", "P", "M", "G", "GG", "XG")


class Camiseta(PecaRoupa):
    """Extensão ("é-um"): uma Camiseta é uma PecaRoupa com tamanho."""

    tipo = "camiseta"

    def __init__(self, id_peca, nome, preco, tamanho):
        super().__init__(id_peca, nome, preco)
        self.tamanho = tamanho

    def atualizar(self, nome=None, preco=None, tamanho=None):
        super().atualizar(nome, preco)
        if tamanho is not None:
            self.tamanho = tamanho

    def to_dict(self):
        d = super().to_dict()
        d["tamanho"] = self.tamanho
        return d
