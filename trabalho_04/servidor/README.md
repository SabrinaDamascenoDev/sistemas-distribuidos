# Trabalho 4 — Servidor (Web Service REST da loja de roupas)

Reimplementação do serviço remoto do [Trabalho 2](../../trabalho_02) como **API REST/JSON sobre HTTP**.
Não há sockets nem RMI escritos à mão: o transporte é HTTP (servidor Uvicorn) e a interface
remota é declarada com **FastAPI**, que também publica o contrato **OpenAPI** usado pelos clientes.

- Linguagem do servidor: **Python 3.10+** (testado com 3.13).
- Os clientes ficam em outro projeto (`../clientes/`) e devem usar **2 linguagens diferentes de Python**.

## 1. Como executar

```bash
cd trabalho_04/servidor
python -m venv .venv
source .venv/bin/activate          # Windows: .venv\Scripts\activate
pip install -r requirements.txt

python -m loja_api --exemplos      # sobe em 0.0.0.0:8000 já com 4 peças de exemplo
```

Abra **http://localhost:8000/docs** para ver e testar todos os métodos remotos no navegador (Swagger).

| Opção | Efeito |
|---|---|
| `--host 0.0.0.0` | interface de rede (padrão: aceita conexões de outras máquinas) |
| `--port 8000` | porta HTTP |
| `--dados dados/loja.json` | arquivo onde o estado é salvo (padrão) |
| `--sem-persistencia` | estado só em memória (começa vazio a cada execução) |
| `--exemplos` | cadastra 4 peças se o catálogo estiver vazio |
| `--exportar-openapi openapi.json` | grava o contrato e sai |

**Cliente em outra máquina (apresentação em dupla):** as duas máquinas na mesma rede; descubra o IP do
servidor (`ipconfig` no Windows, `ip addr` no Linux, `ifconfig` no macOS) e o cliente usa
`http://<IP>:8000`. Se não conectar, libere a porta 8000 no firewall.

## 2. Os três objetos distribuídos

Cada objeto distribuído é uma classe Python (o "servente") com sua própria URI e sua própria interface
remota (um *router* do FastAPI). Eles se encontram por meio de um **registro** (`RegistroObjetos`),
que faz o papel do *binder* do Trabalho 2 e é publicado em `GET /`.

| # | Objeto | Classe | URI | Interface requerida |
|---|---|---|---|---|
| 1 | **Catalogo** | `servicos/catalogo.py` → `ServicoCatalogo` | `/pecas` | Estoque (a peça nova entra no estoque) |
| 2 | **Estoque** | `servicos/estoque.py` → `ServicoEstoque` | `/estoque` | — |
| 3 | **Vendas** | `servicos/vendas.py` → `ServicoVendas` | `/vendas` | Catalogo (acha a peça) e Estoque (baixa/devolução) |

```
 Cliente Java ─┐                      ┌── /pecas   ──► Catalogo ──┐
               ├── HTTP + JSON ──► API├── /estoque ──► Estoque ◄──┤
 Cliente JS  ──┘   (Uvicorn)          └── /vendas  ──► Vendas ────┘ (usa Catalogo e Estoque)
```

## 3. Métodos remotos

### Catalogo — `/pecas`
| Método | Rota | Corpo | Resposta |
|---|---|---|---|
| GET | `/pecas` (`?tipo=camiseta\|calca`) | — | 200 lista de peças |
| GET | `/pecas/{id_peca}` | — | 200 peça · 404 |
| POST | `/pecas/camisetas` | `{"nome","preco","tamanho","quantidade_inicial"?}` | 201 peça + `Location` · 422 |
| POST | `/pecas/calcas` | `{"nome","preco","material","quantidade_inicial"?}` | 201 peça + `Location` · 422 |
| PATCH | `/pecas/{id_peca}` | qualquer subconjunto de `nome, preco, tamanho, material` | 200 peça · 404 · 422 |
| DELETE | `/pecas/{id_peca}` | — | 204 · 404 |

`tamanho` ∈ `PP, P, M, G, GG, XG` (aceita minúsculas). `tamanho` só vale para camisetas e `material` só
para calças. `quantidade_inicial` é opcional (padrão 0).

### Estoque — `/estoque`
| Método | Rota | Corpo | Resposta |
|---|---|---|---|
| GET | `/estoque` (`?apenas_disponiveis=true`) | — | 200 itens + `total_itens`, `total_pecas`, `valor_total` |
| GET | `/estoque/{id_peca}` | — | 200 item · 404 |
| POST | `/estoque/{id_peca}/entrada` | `{"quantidade": 5}` | 200 item · 404 · 422 |
| POST | `/estoque/{id_peca}/saida` | `{"quantidade": 1}` | 200 item · 404 · 409 `ESTOQUE_INSUFICIENTE` |

### Vendas — `/vendas`
| Método | Rota | Corpo | Resposta |
|---|---|---|---|
| POST | `/vendas` | `{"id_peca": 1, "quantidade": 2}` | 201 venda + `Location` · 404 · 409 `ESTOQUE_INSUFICIENTE` |
| GET | `/vendas` (`?id_peca=1&status=concluida\|cancelada`) | — | 200 lista de vendas |
| GET | `/vendas/{id_venda}` | — | 200 venda · 404 |
| POST | `/vendas/{id_venda}/cancelar` | — | 200 venda cancelada (peças voltam ao estoque) · 409 se já cancelada |
| GET | `/vendas/resumo` | — | 200 `total_vendas`, `vendas_canceladas`, `pecas_vendidas`, `faturamento`, `ticket_medio`, `por_tipo` |

### Serviço
| Método | Rota | Resposta |
|---|---|---|
| GET | `/` | objetos distribuídos registrados (nome, URI, descrição) |
| GET | `/saude` | `{"status": "ok"}` |
| GET | `/openapi.json` · `/docs` | contrato OpenAPI · documentação interativa |

### Exemplos de representação

```jsonc
// POST /pecas/camisetas  {"nome": "Camiseta Polo", "preco": 89.90, "tamanho": "M", "quantidade_inicial": 10}
// ← 201 Created, Location: /pecas/1
{"id_peca": 1, "tipo": "camiseta", "nome": "Camiseta Polo", "preco": 89.9, "tamanho": "M", "href": "/pecas/1"}

// POST /vendas  {"id_peca": 1, "quantidade": 2}
// ← 201 Created, Location: /vendas/1
{"id_venda": 1,
 "peca_roupa": {"id_peca": 1, "tipo": "camiseta", "nome": "Camiseta Polo", "preco": 89.9, "tamanho": "M", "href": "/pecas/1"},
 "quantidade": 2, "preco_unitario": 89.9, "total": 179.8,
 "data_hora": "2026-12-01T16:00:00-03:00", "status": "concluida", "href": "/vendas/1"}
```

## 4. Protocolo de requisição/resposta

| Trabalho 2 (RPC manual) | Trabalho 4 (REST) |
|---|---|
| `objectReference` no corpo | URI do recurso (`/pecas`, `/estoque`, `/vendas`) |
| `methodID` no corpo | método HTTP + rota (`POST /vendas`) |
| `arguments` | corpo JSON e parâmetros da URI/consulta |
| `requestID` | cabeçalho `X-Request-ID` (o servidor devolve o mesmo valor ou gera `srv-N`) |
| `result` / `{"erro": ...}` | corpo JSON + **código de status HTTP** |
| `doOperation` / `getRequest` / `sendReply` | requisição HTTP do cliente / rota do FastAPI / resposta HTTP |

**Erros** sempre no mesmo formato, para os clientes tratarem igual em qualquer linguagem:

```json
{"erro": {"codigo": "ESTOQUE_INSUFICIENTE",
          "mensagem": "Estoque insuficiente para 'Calça Social': pedido 5, disponível 4.",
          "detalhes": [{"id_peca": 4, "disponivel": 4, "solicitado": 5}]}}
```

| Status | `codigo` | Quando |
|---|---|---|
| 404 | `NAO_ENCONTRADO` | peça, item ou venda inexistente; rota inexistente |
| 405 | `METODO_NAO_PERMITIDO` | método HTTP errado para a rota |
| 409 | `ESTOQUE_INSUFICIENTE` | venda ou saída maior que o disponível |
| 409 | `OPERACAO_INVALIDA` | cancelar venda já cancelada |
| 422 | `VALIDACAO` | JSON inválido, campo faltando/sobrando, tipo ou faixa errados (lista em `detalhes`) |
| 422 | `DADOS_INVALIDOS` | regra de negócio (ex.: `material` numa camiseta, PATCH vazio) |

Cada requisição aparece no terminal do servidor com o IP do cliente, o `X-Request-ID`, o status e o tempo:

```
16:09:28 INFO [cli-java-1] 192.168.0.12 POST /pecas/camisetas -> 201 (12.7 ms)
```

## 5. Requisitos do Trabalho 2 mantidos

- **Entidades (≥ 4):** `PecaRoupa`, `Camiseta`, `Calca`, `Venda`, `Estoque`, `ItemEstoque` (`loja_api/models/`).
- **Extensão "é-um" (2):** `Camiseta` → `PecaRoupa` e `Calca` → `PecaRoupa`.
- **Agregação "tem-um" (2+):** `Venda` tem uma `PecaRoupa`; `Estoque` tem vários `ItemEstoque`, e cada um tem uma `PecaRoupa`.
  O item de estoque e a venda apontam para o **mesmo objeto** que está no catálogo.
- **Passagem por referência:** o cliente indica o objeto remoto pela referência (`id_peca` / URI `href`),
  e o servidor age sobre o objeto que já está lá (ex.: `POST /vendas {"id_peca": 1}` não envia a peça,
  só a referência). Toda resposta traz o `href` do objeto, e criações trazem o cabeçalho `Location`.
- **Passagem por valor:** os dados vão e voltam como cópias em **JSON** (representação externa de dados),
  validados pelos esquemas de `loja_api/api/esquemas.py`.

## 6. Concorrência e persistência

- O Uvicorn atende várias requisições ao mesmo tempo. Os três objetos compartilham uma **trava reentrante**:
  registrar uma venda (conferir peça → dar baixa → gravar a venda) é atômico. O teste
  `tests/test_http_real.py` dispara 20 compras simultâneas da mesma peça com 5 unidades: exatamente 5 dão 201.
- O estado é gravado em `dados/loja.json` ao fim de cada operação que altera algo, de forma atômica
  (arquivo temporário + `os.replace`). Reiniciar o servidor não perde peças, estoque nem vendas.
- O preço é **congelado** na venda (`preco_unitario`): mudar o preço no catálogo não altera vendas antigas.

## 7. Testes e demonstração

```bash
python -m unittest discover -s tests -t . -v      # 23 testes (API + servidor HTTP real)

python -m loja_api --sem-persistencia             # terminal 1
./scripts/demo_curl.sh http://localhost:8000      # terminal 2: roteiro completo com curl
```

`scripts/requisicoes.http` tem as mesmas chamadas para a extensão *REST Client* do VS Code.

## 8. Guia rápido para quem implementa os clientes

- URL base: `http://<IP-do-servidor>:8000`. Sempre envie `Content-Type: application/json` nos POST/PATCH.
- O contrato completo está em [`openapi.json`](openapi.json) (também em `/openapi.json` com o servidor no ar);
  dá para gerar classes de cliente com o *OpenAPI Generator*, mas uma biblioteca HTTP comum basta
  (Java: `java.net.http.HttpClient`; JavaScript: `fetch`; Go: `net/http`; C#: `HttpClient`).
- Decida pelo **status HTTP** (2xx = sucesso) e, em erro, leia `erro.codigo` e `erro.mensagem`.
- Campos desconhecidos no corpo são rejeitados (422) — ajuda a pegar erro de digitação.
- Mande um `X-Request-ID` próprio (ex.: `java-1`, `js-1`) para mostrar no vídeo qual cliente fez cada chamada.

## 9. Estrutura

```text
servidor/
├── loja_api/
│   ├── __main__.py          # python -m loja_api (linha de comando)
│   ├── app.py               # monta a API: registro, middleware do protocolo, tratamento de erros, CORS
│   ├── erros.py             # erros de negócio → status HTTP + código
│   ├── persistencia.py      # gravação atômica em JSON
│   ├── models/              # entidades: PecaRoupa, Camiseta, Calca, Estoque, ItemEstoque, Venda
│   ├── servicos/            # objetos distribuídos: Catalogo, Estoque, Vendas + registro e trava
│   └── api/                 # interfaces remotas (rotas) e esquemas JSON
├── tests/                   # unittest
├── scripts/                 # demo_curl.sh e requisicoes.http
├── dados/                   # loja.json (gerado; fora do git)
├── openapi.json             # contrato exportado
└── requirements.txt
```
