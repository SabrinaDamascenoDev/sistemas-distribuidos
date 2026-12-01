class PecaRoupa:
    """Entidade base: uma peça do catálogo da loja (herdada do Trabalho 2)."""

    tipo = "peca"

    def __init__(self, id_peca, nome, preco):
        self.id_peca = id_peca
        self.nome = nome
        self.preco = preco

    @property
    def href(self):
        """Referência remota da peça: é por ela que os clientes apontam para este objeto."""
        return f"/pecas/{self.id_peca}"

    def atualizar(self, nome=None, preco=None):
        if nome is not None:
            self.nome = nome
        if preco is not None:
            self.preco = preco

    def to_dict(self):
        return {
            "id_peca": self.id_peca,
            "tipo": self.tipo,
            "nome": self.nome,
            "preco": self.preco,
            "href": self.href,
        }
