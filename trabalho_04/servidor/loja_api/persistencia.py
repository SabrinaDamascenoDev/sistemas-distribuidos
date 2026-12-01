"""Gravação do estado da loja em um arquivo JSON.

A gravação é atômica: escreve em um arquivo temporário na mesma pasta e depois troca
pelo definitivo com `os.replace`. Se o servidor cair no meio, o arquivo antigo continua
inteiro. Assim o servidor pode ser reiniciado durante a apresentação sem perder dados.
"""
import json
import os
import tempfile
from pathlib import Path

VERSAO_FORMATO = 1


class Persistencia:
    def __init__(self, arquivo):
        self.arquivo = Path(arquivo)

    def carregar(self):
        if not self.arquivo.exists():
            return None
        with open(self.arquivo, encoding="utf-8") as f:
            return json.load(f)

    def salvar(self, estado):
        self.arquivo.parent.mkdir(parents=True, exist_ok=True)
        dados = {"versao": VERSAO_FORMATO, **estado}
        fd, tmp = tempfile.mkstemp(prefix=".loja-", suffix=".json", dir=self.arquivo.parent)
        try:
            with os.fdopen(fd, "w", encoding="utf-8") as f:
                json.dump(dados, f, ensure_ascii=False, indent=2)
                f.flush()
                os.fsync(f.fileno())
            os.replace(tmp, self.arquivo)
        except BaseException:
            if os.path.exists(tmp):
                os.remove(tmp)
            raise
