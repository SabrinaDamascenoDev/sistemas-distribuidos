#!/usr/bin/env bash
# Roteiro de demonstração do servidor usando só curl (útil para o vídeo).
# Uso:  ./scripts/demo_curl.sh [http://IP-DO-SERVIDOR:8000]
# Rode com o servidor iniciado SEM --exemplos e com o estado limpo, para os ids baterem:
#   python -m loja_api --sem-persistencia
set -u
BASE="${1:-http://localhost:8000}"

if command -v python3 >/dev/null 2>&1; then PY=python3; else PY=python; fi
formatar() { "$PY" -c 'import sys,json; t=sys.stdin.read(); print(json.dumps(json.loads(t),indent=2,ensure_ascii=False) if t.strip() else "(sem corpo)")' 2>/dev/null || cat; }

n=0
chamar() {  # chamar METODO CAMINHO [CORPO_JSON]
  n=$((n+1))
  echo
  echo "── [$n] $1 $2 ${3:-}"
  if [ $# -ge 3 ]; then
    resp=$(curl -s -w '\n%{http_code}' -X "$1" "$BASE$2" -H 'Content-Type: application/json' -H "X-Request-ID: demo-$n" -d "$3")
  else
    resp=$(curl -s -w '\n%{http_code}' -X "$1" "$BASE$2" -H "X-Request-ID: demo-$n")
  fi
  echo "   HTTP $(echo "$resp" | tail -n1)"
  echo "$resp" | sed '$d' | formatar | sed 's/^/   /'
}

echo "Servidor: $BASE"
chamar GET  /                                    # objetos distribuídos registrados

echo; echo "===== Catalogo (/pecas) ====="
chamar POST /pecas/camisetas '{"nome":"Camiseta Polo","preco":89.90,"tamanho":"M","quantidade_inicial":10}'
chamar POST /pecas/calcas    '{"nome":"Calça Jeans","preco":120.50,"material":"Denim","quantidade_inicial":3}'
chamar GET  /pecas
chamar PATCH /pecas/1        '{"preco":79.90}'
chamar POST /pecas/camisetas '{"nome":"","preco":-1,"tamanho":"XXL"}'          # 422 validação

echo; echo "===== Estoque (/estoque) ====="
chamar POST /estoque/2/entrada '{"quantidade":2}'
chamar GET  /estoque

echo; echo "===== Vendas (/vendas) ====="
chamar POST /vendas '{"id_peca":1,"quantidade":2}'
chamar POST /vendas '{"id_peca":2,"quantidade":99}'                              # 409 sem estoque
chamar POST /vendas '{"id_peca":42,"quantidade":1}'                              # 404 peça inexistente
chamar POST /vendas '{"id_peca":2,"quantidade":1}'
chamar POST /vendas/1/cancelar
chamar GET  /vendas
chamar GET  /vendas/resumo
chamar GET  /estoque/1
