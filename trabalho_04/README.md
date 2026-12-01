# Trabalho 4 — Web Service REST da Loja de Roupas (Sistemas Distribuídos)

Reimplementação do serviço remoto de uma **loja de roupas** (Trabalho 2) usando o modelo cliente-servidor baseado em **Web Service REST/JSON sobre HTTP**, sem sockets manuais e sem RMI.

O projeto é dividido em **projetos independentes**:

| Componente | Linguagem | Diretório | Papel |
|---|---|---|---|
| **Servidor (Web Service REST)** | Python 3.10+ (FastAPI + Uvicorn) | [`servidor/`](servidor/) | Hospeda os 3 objetos distribuídos (`Catalogo`, `Estoque` e `Vendas`), persistência em JSON e contrato OpenAPI |
| **Cliente 1** | TypeScript (Node.js 22.6+ / Fetch API) | [`cliente/typescript/`](cliente/typescript/) | Consome os 3 objetos distribuídos via HTTP/JSON com proxies tipados, menu interativo e modo `--demo` |
| **Cliente 2** | Go 1.22+ (`net/http`) | [`cliente/go/`](cliente/go/) | Consome os 3 objetos distribuídos via HTTP/JSON com proxies tipados, menu interativo e modo `-demo` |

---

## 1. Atendimento aos Requisitos do Trabalho

Conforme especificado em [`Trabalho_4_WS_API.pdf`](Trabalho_4_WS_API.pdf):

1. **Comunicação cliente-servidor por WS/API (sem sockets manuais nem RMI):** toda comunicação usa HTTP + JSON (`FastAPI`/`Uvicorn` no servidor, `fetch` no cliente TypeScript e `net/http` no cliente Go).
2. **Pelo menos 3 objetos distribuídos no servidor:**
   - **Catalogo** (`/pecas`) — `ServicoCatalogo`
   - **Estoque** (`/estoque`) — `ServicoEstoque`
   - **Vendas** (`/vendas`) — `ServicoVendas`
   - Os três são registrados em um **registro (binder)** publicado em `GET /`, permitindo que os clientes descubram suas URIs dinamicamente.
3. **Servidor e clientes em projetos separados:** o servidor reside em [`servidor/`](servidor/) e os dois clientes em [`cliente/typescript/`](cliente/typescript/) e [`cliente/go/`](cliente/go/).
4. **Clientes em pelo menos 2 linguagens diferentes da linguagem do servidor:**
   - Servidor: **Python**
   - Clientes: **TypeScript** e **Go**
5. **Requisitos do Trabalho 2 preservados:**
   - **Entidades (≥ 4):** `PecaRoupa`, `Camiseta`, `Calca`, `Estoque`, `ItemEstoque`, `Venda`.
   - **Extensão "é-um" (herança):** `Camiseta` → `PecaRoupa` e `Calca` → `PecaRoupa`.
   - **Agregação "tem-um":** `Estoque` → `ItemEstoque` → `PecaRoupa`; `Venda` → `PecaRoupa` (apontando para a mesma instância do catálogo).
   - **Passagem por valor:** entrada e saída trafegam serializadas em JSON (representação externa de dados) validadas por esquemas rígidos.
   - **Passagem por referência:** operações referenciam objetos remotos via `id_peca`, `id_venda`, `href` e cabeçalho `Location` (ex.: `POST /vendas {"id_peca": 1, "quantidade": 2}`).
   - **Concorrência e persistência:** operações críticas são protegidas por trava reentrante no servidor (baixa de estoque + venda é atômica), o preço é congelado no momento da venda (`preco_unitario`) e o estado é persistido atomicamente em `servidor/dados/loja.json`.

---

## 2. Arquitetura Geral

```text
  ┌─────────────────────────┐                             ┌─────────────────────────────────────────────┐
  │   Cliente TypeScript    │                             │          Servidor Python (FastAPI)          │
  │  (cliente/typescript/)  │───┐                         │                Uvicorn :8000                │
  │   X-Request-ID: cli-ts  │   │                         │                                             │
  └─────────────────────────┘   │      HTTP + JSON        │   GET /        ──► RegistroObjetos (binder) │
                                ├────────────────────────►│   /pecas       ──► Catalogo  ──┐            │
  ┌─────────────────────────┐   │   (REST / OpenAPI 3.1)  │   /estoque     ──► Estoque  ◄──┤            │
  │       Cliente Go        │───┘                         │   /vendas      ──► Vendas  ────┘            │
  │     (cliente/go/)       │                             │                        │                    │
  │   X-Request-ID: cli-go  │                             │                        ▼                    │
  └─────────────────────────┘                             │             Persistência (loja.json)        │
                                                          └─────────────────────────────────────────────┘
```

### Protocolo de Requisição/Resposta

| Conceito RPC (Trabalho 2) | Equivalente REST (Trabalho 4) |
|---|---|
| `objectReference` | URI do recurso (`/pecas`, `/estoque`, `/vendas`) e campo `href` |
| `methodID` | Método HTTP + rota (ex.: `POST /vendas`, `PATCH /pecas/{id_peca}`) |
| `arguments` | Corpo JSON (`Content-Type: application/json`), parâmetros de rota e query string |
| `requestID` | Cabeçalho `X-Request-ID` enviado pelo cliente (`cli-ts-N`, `cli-go-N`) e ecoado pelo servidor |
| `result` / erro | Status HTTP (`2xx`, `4xx`) + corpo JSON (em erro: `{"erro": {"codigo", "mensagem", "detalhes"}}`) |
| Criação de objeto | Status `201 Created` + cabeçalho `Location` com a referência do novo objeto |

---

## 3. Estrutura do Repositório

```text
trabalho_04/
├── README.md                          # Documentação geral do projeto (este arquivo)
├── Trabalho_4_WS_API.pdf              # Enunciado oficial do Trabalho 4
│
├── servidor/                          # Projeto do Servidor (Python + FastAPI + Uvicorn)
│   ├── README.md                      # Documentação detalhada do servidor
│   ├── requirements.txt               # Dependências Python (fastapi, uvicorn, httpx)
│   ├── openapi.json                   # Contrato OpenAPI 3.1 exportado
│   ├── loja_api/
│   │   ├── __main__.py                # Entrada CLI: python -m loja_api
│   │   ├── app.py                     # Montagem FastAPI, CORS, middleware X-Request-ID e erros
│   │   ├── erros.py                   # Exceções de domínio -> HTTP + código estável
│   │   ├── persistencia.py            # Gravação atômica em dados/loja.json
│   │   ├── models/                    # Entidades: PecaRoupa, Camiseta, Calca, Estoque, Venda
│   │   ├── servicos/                  # Os 3 objetos distribuídos + RegistroObjetos + trava
│   │   └── api/                       # Rotas REST (pecas, estoque, vendas, raiz) e esquemas
│   ├── scripts/                       # demo_curl.sh e requisicoes.http
│   ├── tests/                         # Testes unitários e HTTP real (unittest)
│   └── dados/                         # Persistência local (loja.json)
│
└── cliente/                           # Pasta contendo os dois projetos clientes
    ├── typescript/                    # Projeto do Cliente 1 (TypeScript / Node.js)
    │   ├── package.json               # Scripts (start, demo, test, typecheck, build)
    │   ├── tsconfig.json              # Configuração estrita do compilador TypeScript
    │   ├── src/
    │   │   ├── tipos.ts               # DTOs e tipos do contrato OpenAPI
    │   │   ├── erros.ts               # ErroAPI e ErroConexao
    │   │   ├── http.ts                # ClienteHTTP (Fetch API, X-Request-ID, Location, timeout)
    │   │   ├── proxies.ts             # ProxyCatalogo, ProxyEstoque, ProxyVendas e LojaCliente
    │   │   ├── formatador.ts          # Formatação de saída para o terminal
    │   │   ├── demo.ts                # Roteiro automatizado (--demo)
    │   │   ├── cli.ts                 # Menu interativo no terminal
    │   │   └── main.ts                # Ponto de entrada e parsing de flags
    │   └── tests/
    │       └── cliente.test.ts        # Testes automatizados com node:test e servidor HTTP local
    │
    └── go/                            # Projeto do Cliente 2 (Go / net/http)
        ├── go.mod                     # Módulo Go (sem dependências externas)
        ├── main.go                    # Ponto de entrada e parsing de flags (-url, -demo, -id)
        └── internal/
            ├── loja/
            │   ├── tipos.go           # Structs JSON do contrato OpenAPI e metadados HTTP
            │   ├── erros.go           # ErroAPI e ErroConexao
            │   ├── http.go            # ClienteHTTP (net/http, X-Request-ID, Location, timeout)
            │   ├── proxies.go         # ProxyCatalogo, ProxyEstoque, ProxyVendas e LojaCliente
            │   └── cliente_test.go    # Testes automatizados com net/http/httptest
            └── ui/
                ├── formatador.go      # Formatação de peças, estoque, vendas, resumo e erros
                ├── demo.go            # Roteiro automatizado (-demo)
                └── cli.go             # Menu interativo no terminal
```

---

## 4. Servidor (Python + FastAPI)

Consulte [`servidor/README.md`](servidor/README.md) para detalhes internos adicionais do servidor.

### 4.1. Pré-requisitos e Execução

- **Python 3.10+**

```bash
cd servidor
python3 -m venv .venv
source .venv/bin/activate            
pip install -r requirements.txt
python -m loja_api --exemplos
```

Documentação interativa (Swagger UI): **`http://localhost:8000/docs`**  
Contrato OpenAPI: **`http://localhost:8000/openapi.json`**

### 4.2. Opções de Linha de Comando do Servidor

| Opção | Descrição |
|---|---|
| `--host 0.0.0.0` | Interface de rede (padrão `0.0.0.0` para conexões remotas) |
| `--port 8000` | Porta HTTP (padrão `8000`) |
| `--dados dados/loja.json` | Caminho do arquivo de persistência JSON |
| `--sem-persistencia` | Mantém os dados somente em memória (útil para demonstrações limpas) |
| `--exemplos` | Popula 4 peças iniciais caso o catálogo esteja vazio |
| `--exportar-openapi arq.json` | Exporta o contrato OpenAPI e encerra |

### 4.3. Resumo dos Endpoints (Métodos Remotos)

#### Serviço (Registro / Saúde)
| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/` | Lista os 3 objetos distribuídos registrados (binder) e links do contrato |
| `GET` | `/saude` | Verificação de saúde (`{"status": "ok"}`) |

#### Objeto Distribuído 1 — Catalogo (`/pecas`)
| Método | Rota | Corpo / Parâmetros | Resposta |
|---|---|---|---|
| `GET` | `/pecas` | `?tipo=camiseta\|calca` (opcional) | `200` lista de peças |
| `GET` | `/pecas/{id_peca}` | — | `200` peça · `404` |
| `POST` | `/pecas/camisetas` | `{"nome","preco","tamanho","quantidade_inicial"?}` | `201` peça + `Location` · `422` |
| `POST` | `/pecas/calcas` | `{"nome","preco","material","quantidade_inicial"?}` | `201` peça + `Location` · `422` |
| `PATCH` | `/pecas/{id_peca}` | Subconjunto de `nome, preco, tamanho, material` | `200` peça · `404` · `422` |
| `DELETE` | `/pecas/{id_peca}` | — | `204` · `404` |

#### Objeto Distribuído 2 — Estoque (`/estoque`)
| Método | Rota | Corpo / Parâmetros | Resposta |
|---|---|---|---|
| `GET` | `/estoque` | `?apenas_disponiveis=true` (opcional) | `200` itens + totais |
| `GET` | `/estoque/{id_peca}` | — | `200` item · `404` |
| `POST` | `/estoque/{id_peca}/entrada` | `{"quantidade": N}` | `200` item · `404` · `422` |
| `POST` | `/estoque/{id_peca}/saida` | `{"quantidade": N}` | `200` item · `404` · `409` |

#### Objeto Distribuído 3 — Vendas (`/vendas`)
| Método | Rota | Corpo / Parâmetros | Resposta |
|---|---|---|---|
| `POST` | `/vendas` | `{"id_peca": ID, "quantidade": N}` | `201` venda + `Location` · `404` · `409` |
| `GET` | `/vendas` | `?id_peca=ID&status=concluida\|cancelada` | `200` lista de vendas |
| `GET` | `/vendas/{id_venda}` | — | `200` venda · `404` |
| `POST` | `/vendas/{id_venda}/cancelar` | — | `200` venda cancelada (devolve ao estoque) · `409` |
| `GET` | `/vendas/resumo` | — | `200` faturamento, ticket médio e por tipo |

### 4.4. Padronização de Erros

Todos os erros seguem o envelope `{"erro": {"codigo": "...", "mensagem": "...", "detalhes"?: [...]}}`:

| Status HTTP | Código | Situação |
|---|---|---|
| `404` | `NAO_ENCONTRADO` | Peça, item, venda ou rota inexistente |
| `405` | `METODO_NAO_PERMITIDO` | Método HTTP incompatível com a rota |
| `409` | `ESTOQUE_INSUFICIENTE` | Venda ou saída maior que o saldo disponível |
| `409` | `OPERACAO_INVALIDA` | Tentativa de cancelar uma venda já cancelada |
| `422` | `VALIDACAO` | JSON inválido, campo obrigatório ausente, campo extra ou fora da faixa |
| `422` | `DADOS_INVALIDOS` | Regra de domínio (ex.: `material` em camiseta, `PATCH` vazio) |

### 4.5. Testes do Servidor

```bash
cd servidor
python -m unittest discover -s tests -t . -v
```

---

## 5. Clientes (`cliente/`)

Ambos os clientes foram construídos com a mesma arquitetura modular e sem dependências externas obrigatórias em tempo de execução:

- **Camada de Tipos (`tipos.ts` / `tipos.go`):** DTOs fiéis ao `openapi.json`.
- **Camada de Erros (`erros.ts` / `erros.go`):** diferencia `ErroAPI` (status HTTP + código de negócio + `X-Request-ID`) de `ErroConexao` (falha de rede/timeout).
- **Transporte HTTP (`http.ts` / `http.go`):** envia `Accept: application/json`, `Content-Type: application/json` (quando há corpo) e `X-Request-ID` sequencial; captura `Location`, `X-Request-ID` de resposta e latência.
- **Proxies dos 3 Objetos Distribuídos (`proxies.ts` / `proxies.go`):** `ProxyCatalogo`, `ProxyEstoque`, `ProxyVendas` e a fachada `LojaCliente` que consulta `GET /` (descoberta dinâmica de URIs).
- **Dois modos de uso:**
  - **Menu interativo (padrão):** permite executar qualquer uma das 17 operações remotas pelo terminal.
  - **Demonstração automatizada (`--demo` / `-demo`):** executa um roteiro completo cobrindo descoberta, saúde, CRUD no catálogo, movimentações de estoque, vendas, congelamento de preço, cancelamento com estorno, resumo financeiro e cenários de erro (`404`, `409 ESTOQUE_INSUFICIENTE`, `409 OPERACAO_INVALIDA`, `422 VALIDACAO`, `422 DADOS_INVALIDOS`).

---

### 5.1. Cliente em TypeScript (`cliente/typescript/`)

#### Pré-requisitos
- **Node.js 22.6+** (testado em Node.js 25, com execução nativa de TypeScript e `fetch` embutido — **não requer `npm install`**).
- Opcionalmente, `npm install` instala `typescript` e `@types/node` para rodar checagem estática (`npm run typecheck`) ou compilar para JavaScript (`npm run build`).

#### Como executar

```bash
cd cliente/typescript
node src/main.ts
node src/main.ts --demo

node src/main.ts --url http://192.168.0.10:8000 --id dupla-ts
node src/main.ts --url http://192.168.0.10:8000 --demo --id dupla-ts
```

Também é possível configurar via variáveis de ambiente (`LOJA_API_URL` e `LOJA_CLIENT_ID`) ou pelos scripts do `package.json`:

```bash
npm start
npm run demo
npm test
```

#### Testes do Cliente TypeScript

```bash
cd cliente/typescript
node --test tests/cliente.test.ts
```

Os testes sobem um servidor HTTP local em memória (`node:http`) implementando o contrato da API e validam descoberta, propagação de `X-Request-ID`, todo o roteiro `--demo` e o tratamento de `ErroAPI` e `ErroConexao`.

---

### 5.2. Cliente em Go (`cliente/go/`)

#### Pré-requisitos
- **Go 1.22+** (usa apenas a biblioteca padrão `net/http`, `encoding/json`, `flag`, etc. — **zero dependências externas**).

#### Como executar

```bash
cd cliente/go
go run .
go run . -demo

# Conectando a um servidor em outra máquina da rede com X-Request-ID personalizado
go run . -url http://192.168.0.10:8000 -id dupla-go
go run . -url http://192.168.0.10:8000 -demo -id dupla-go
```

Para compilar um executável binário independente:

```bash
cd cliente/go
go build -o loja-cliente .
./loja-cliente -url http://192.168.0.10:8000 -demo
```

Também aceita as variáveis de ambiente `LOJA_API_URL` e `LOJA_CLIENT_ID`, além da flag `-timeout <segundos>` (padrão `10`).

#### Testes e Verificação do Cliente Go

```bash
cd cliente/go
go vet ./...
go test -v ./...
```

Os testes usam `net/http/httptest` para validar descoberta de serviços, envio/eco de `X-Request-ID`, o fluxo completo `ui.ExecutarDemo` e o tratamento tipado de `*loja.ErroAPI` e `*loja.ErroConexao`.

---

## 6. Execução em Rede (Apresentação em Dupla)

Para demonstrar a interação cliente-servidor entre os dois estudantes da dupla em máquinas distintas na mesma rede local:

1. **Máquina A (Servidor Python):**
   - Descubra o IP local (`ip addr` no Linux, `ipconfig` no Windows, `ifconfig` no macOS).
   - Libere a porta `8000` no firewall, se necessário.
   - Inicie o servidor:
     ```bash
     cd servidor
     python -m loja_api --host 0.0.0.0 --port 8000 --sem-persistencia
     ```
2. **Máquina B (Clientes TypeScript e Go):**
   - Execute o cliente em TypeScript apontando para o IP da Máquina A:
     ```bash
     cd cliente/typescript
     node src/main.ts --url http://<IP-DA-MAQUINA-A>:8000 --demo
     ```
   - Execute o cliente em Go apontando para o mesmo servidor:
     ```bash
     cd cliente/go
     go run . -url http://<IP-DA-MAQUINA-A>:8000 -demo
     ```
   - Ou rode os dois clientes no **modo interativo** (sem `--demo`/`-demo`) para que um estudante consulte em Go peças cadastradas e vendidas em TypeScript (e vice-versa), demonstrando o estado compartilhado no servidor.
3. **Observando o protocolo no terminal do servidor:**
   Cada requisição aparece registrada com o IP de origem, o `X-Request-ID` de cada cliente, o status HTTP e o tempo de resposta:
   ```text
   18:40:12 INFO [cli-ts-1] 192.168.0.15 GET / -> 200 (1.4 ms)
   18:40:12 INFO [cli-ts-3] 192.168.0.15 POST /pecas/camisetas -> 201 (3.8 ms)
   18:41:05 INFO [cli-go-1] 192.168.0.15 GET / -> 200 (1.1 ms)
   18:41:05 INFO [cli-go-14] 192.168.0.15 POST /vendas -> 201 (4.2 ms)
   ```
