#!/usr/bin/env bash
set -euo pipefail

API_URL="${API_URL:-http://localhost:8080}"

post() {
  curl -sS -X POST "$API_URL/events" -d "$1" -w " -> %{http_code}\n"
}

# event <id> <developer> <ferramenta> <quantidade> <custo> <data>
event() {
  post "{\"event_id\":\"$1\",\"developer_id\":\"$2\",\"tool\":\"$3\",\"quantity\":$4,\"cost_usd\":$5,\"timestamp\":\"$6\"}"
}

echo "== Eventos válidos =="
event 8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c dev-123 devin   12.5   28.13 2026-12-15T10:30:00Z
event 11111111-1111-4111-8111-111111111111 dev-123 copilot 15     0.60  2026-12-10T09:00:00Z
event 22222222-2222-4222-8222-000000000001 dev-123 bedrock 152000 58.08 2026-12-18T14:00:00Z
event 22222222-2222-4222-8222-000000000002 dev-123 devin   2      4.50  2026-12-20T16:45:00Z
event 22222222-2222-4222-8222-000000000003 dev-123 devin   8      18.00 2026-11-25T11:00:00Z

event 33333333-3333-4333-8333-000000000001 dev-456 copilot 120    4.80  2026-11-05T08:15:00Z
event 33333333-3333-4333-8333-000000000002 dev-456 copilot 95     3.80  2026-12-02T13:20:00Z
event 33333333-3333-4333-8333-000000000003 dev-456 bedrock 48000  18.24 2026-12-08T17:05:00Z
event 33333333-3333-4333-8333-000000000004 dev-456 devin   5.5    12.38 2026-12-12T09:40:00Z
event 33333333-3333-4333-8333-000000000005 dev-456 copilot 40     1.60  2026-12-19T10:00:00Z
event 33333333-3333-4333-8333-000000000006 dev-456 bedrock 9500   3.61  2026-12-22T15:30:00Z

event 44444444-4444-4444-8444-000000000001 dev-789 bedrock 210000 79.80 2026-10-28T19:00:00Z
event 44444444-4444-4444-8444-000000000002 dev-789 devin   20     45.00 2026-11-14T12:00:00Z
event 44444444-4444-4444-8444-000000000003 dev-789 devin   3.5    7.88  2026-12-01T09:00:00Z
event 44444444-4444-4444-8444-000000000004 dev-789 copilot 60     2.40  2026-12-07T11:11:00Z
event 44444444-4444-4444-8444-000000000005 dev-789 bedrock 33000  12.54 2026-12-16T18:25:00Z
event 44444444-4444-4444-8444-000000000006 dev-789 copilot 25     1.00  2026-12-23T08:50:00Z

echo "== Histórico do dev-demo (para o gráfico e o \"Carregar mais\") =="
# Cada item é "mês-dia:quantidade de eventos". Datas fixas em 2026.
days="01-12:1 01-26:1 02-09:2 02-23:1 03-05:1 03-18:3 04-07:2 04-22:1
  05-06:2 05-19:4 06-03:1 06-17:2 07-08:3 07-21:1 08-04:2 08-18:5
  09-02:2 09-16:3 10-06:4 10-20:2 11-04:3 11-17:6
  12-01:2 12-03:4 12-08:1 12-11:3 12-15:6 12-18:2 12-22:4 12-23:1"
# "ferramenta quantidade custo", usados em rodízio.
usage=("devin 2 4.50" "copilot 40 1.60" "bedrock 33000 12.54" "copilot 95 3.80" "devin 5.5 12.38")

n=0
for item in $days; do
  day=${item%:*}
  for ((i = 0; i < ${item#*:}; i++)); do
    n=$((n + 1))
    read -r tool quantity cost <<<"${usage[n % ${#usage[@]}]}"
    id=$(printf '66666666-6666-4666-8666-%012d' "$n")
    event "$id" dev-demo "$tool" "$quantity" "$cost" "2026-${day}T1${i}:00:00Z" >/dev/null
  done
done
echo "$n eventos enviados"

echo "== Eventos inválidos (esperado: 400) =="
post '{}'
event 55555555-5555-4555-8555-000000000001 dev-123 cursor 0  -1   2026-12-10T10:00:00Z
event id-invalido                          dev-123 devin  1  1.00 2099-01-01T00:00:00Z