from .peca_de_roupa import PecaRoupa


class Calca(PecaRoupa):
    """Extensão ("é-um"): uma Calca é uma PecaRoupa com material."""

    tipo = "calca"

    def __init__(self, id_peca, nome, preco, material):
        super().__init__(id_peca, nome, preco)
        self.material = material

    def atualizar(self, nome=None, preco=None, material=None):
        super().atualizar(nome, preco)
        if material is not None:
            self.material = material

    def to_dict(self):
        d = super().to_dict()
        d["material"] = self.material
        return d
