from .calca import Calca
from .camiseta import TAMANHOS, Camiseta
from .estoque import Estoque, ItemEstoque
from .peca_de_roupa import PecaRoupa
from .venda import CANCELADA, CONCLUIDA, Venda


def peca_de_dict(d):
    """Reconstrói a subclasse certa a partir da representação externa (JSON)."""
    tipo = d.get("tipo")
    if tipo == Camiseta.tipo or "tamanho" in d:
        return Camiseta(d["id_peca"], d["nome"], d["preco"], d["tamanho"])
    if tipo == Calca.tipo or "material" in d:
        return Calca(d["id_peca"], d["nome"], d["preco"], d["material"])
    return PecaRoupa(d["id_peca"], d["nome"], d["preco"])


__all__ = ["PecaRoupa", "Camiseta", "Calca", "Estoque", "ItemEstoque", "Venda",
           "TAMANHOS", "CONCLUIDA", "CANCELADA", "peca_de_dict"]
