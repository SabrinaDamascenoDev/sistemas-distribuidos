from ..erros import DadosInvalidos, NaoEncontrado
from ..models import TAMANHOS, Calca, Camiseta, peca_de_dict
from .base import ObjetoDistribuido


class ServicoCatalogo(ObjetoDistribuido):
    """Objeto distribuído 1: cadastro das peças (camisetas e calças) da loja."""

    nome = "Catalogo"
    caminho = "/pecas"
    descricao = "Cadastro, consulta, alteração e remoção de peças (camisetas e calças)."

    def __init__(self, contexto, estoque):
        super().__init__(contexto)
        self._estoque = estoque  # interface requerida: ao cadastrar, a peça entra no estoque
        self.pecas = {}          # id_peca -> PecaRoupa
        self._proximo_id = 1

    # ---- métodos remotos (equivalentes a adicionar_camiseta / adicionar_calca do T2) ----
    def adicionar_camiseta(self, nome, preco, tamanho, quantidade_inicial=0):
        if tamanho not in TAMANHOS:
            raise DadosInvalidos(f"Tamanho inválido: {tamanho}. Use um de {', '.join(TAMANHOS)}.")
        _validar_quantidade_inicial(quantidade_inicial)
        with self._ctx.transacao():
            peca = Camiseta(self._novo_id(), nome, preco, tamanho)
            return self._guardar(peca, quantidade_inicial)

    def adicionar_calca(self, nome, preco, material, quantidade_inicial=0):
        _validar_quantidade_inicial(quantidade_inicial)
        with self._ctx.transacao():
            peca = Calca(self._novo_id(), nome, preco, material)
            return self._guardar(peca, quantidade_inicial)

    def listar_pecas(self, tipo=None):
        with self._ctx.leitura():
            pecas = [self.pecas[k] for k in sorted(self.pecas)]
            if tipo:
                pecas = [p for p in pecas if p.tipo == tipo]
            return [p.to_dict() for p in pecas]

    def consultar_peca(self, id_peca):
        with self._ctx.leitura():
            return self.obter(id_peca).to_dict()

    def atualizar_peca(self, id_peca, campos):
        """Atualização parcial. Só aceita atributos que existem no tipo da peça."""
        with self._ctx.transacao():
            peca = self.obter(id_peca)
            permitidos = {"nome", "preco"} | {"camiseta": {"tamanho"}, "calca": {"material"}}[peca.tipo]
            invalidos = sorted(set(campos) - permitidos)
            if invalidos:
                raise DadosInvalidos(
                    f"Campo(s) {', '.join(invalidos)} não se aplica(m) a uma peça do tipo '{peca.tipo}'.")
            if campos.get("tamanho") is not None and campos["tamanho"] not in TAMANHOS:
                raise DadosInvalidos(f"Tamanho inválido: {campos['tamanho']}.")
            peca.atualizar(**campos)
            return peca.to_dict()

    def remover_peca(self, id_peca):
        with self._ctx.transacao():
            self.obter(id_peca)
            del self.pecas[id_peca]
            self._estoque.remover_peca(id_peca)

    # ---- usados pelos outros objetos distribuídos ---------------------------------
    def obter(self, id_peca):
        """Devolve a REFERÊNCIA ao objeto PecaRoupa (uso interno entre objetos)."""
        peca = self.pecas.get(id_peca)
        if peca is None:
            raise NaoEncontrado(f"Peça {id_peca} não encontrada no catálogo.")
        return peca

    # ---- persistência ----------------------------------------------------------------
    def exportar(self):
        return {"proximo_id": self._proximo_id,
                "pecas": [self.pecas[k].to_dict() for k in sorted(self.pecas)]}

    def importar(self, dados):
        self.pecas = {}
        for d in dados.get("pecas", []):
            peca = peca_de_dict(d)
            self.pecas[peca.id_peca] = peca
        self._proximo_id = max(dados.get("proximo_id", 1), max(self.pecas, default=0) + 1)

    # ---- auxiliares ------------------------------------------------------------------
    def _novo_id(self):
        id_peca = self._proximo_id
        self._proximo_id += 1
        return id_peca

    def _guardar(self, peca, quantidade_inicial):
        self.pecas[peca.id_peca] = peca
        self._estoque.registrar_peca(peca, quantidade_inicial)
        return peca.to_dict()


def _validar_quantidade_inicial(quantidade):
    if not isinstance(quantidade, int) or quantidade < 0:
        raise DadosInvalidos("A quantidade inicial deve ser um inteiro maior ou igual a zero.")
