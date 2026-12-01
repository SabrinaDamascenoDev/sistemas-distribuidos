"""Infraestrutura comum aos objetos distribuídos: exclusão mútua e transações simples.

Os três objetos compartilham um único `Contexto`. Ele tem uma trava reentrante (RLock),
então uma venda consegue, de forma atômica, conferir o catálogo, dar baixa no estoque e
registrar a venda: nenhuma outra requisição vê o estado pela metade. Ao fim da transação
mais externa que alterou algo, o estado é gravado em disco (se houver persistência).
"""
import threading
from contextlib import contextmanager


class Contexto:
    def __init__(self):
        self._trava = threading.RLock()
        self._nivel = 0
        self._alterado = False
        self.ao_confirmar = None  # callback chamado ao fim da transação externa (persistência)

    @contextmanager
    def leitura(self):
        with self._trava:
            yield

    @contextmanager
    def transacao(self):
        with self._trava:
            self._nivel += 1
            ok = False
            try:
                yield
                ok = True
            finally:
                self._nivel -= 1
                if ok:
                    self._alterado = True
                if self._nivel == 0:
                    if self._alterado and self.ao_confirmar is not None:
                        self.ao_confirmar()
                    self._alterado = False


class ObjetoDistribuido:
    """Um objeto remoto: tem nome lógico (para o registro) e um caminho (URI) na API."""

    nome = ""
    caminho = ""
    descricao = ""

    def __init__(self, contexto):
        self._ctx = contexto

    def info(self):
        return {"nome": self.nome, "href": self.caminho, "descricao": self.descricao}

    # Estado externo usado pela persistência.
    def exportar(self):
        raise NotImplementedError

    def importar(self, dados):
        raise NotImplementedError
