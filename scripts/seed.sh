#!/usr/bin/env bash

set -euo pipefail

API_URL="${API_URL:-http://localhost:8080}"

response_file=$(mktemp)
trap 'rm -f "$response_file"' EXIT

post_event() {
    local expected_status="$1"
    local description="$2"
    local payload="$3"
    local status

    status=$(curl -sS \
        --max-time 15 \
        -o "$response_file" \
        -w "%{http_code}" \
        -X POST \
        -H "Content-Type: application/json" \
        -d "$payload" \
        "$API_URL/events")
    
    if [[ "$expected_status" == "201" && "$status" == "409" ]]; then
        echo "IGNORADO: $description - Evento já cadastrado"
        return 0
    fi

    if [[ "$status" != "$expected_status" ]]; then
        echo "ERRO: $description"
        echo "Esperado: $expected_status | Recebido: $status"
        cat "$response_file"
        exit 1    
    fi

    echo "OK: $description - HTTP $status"
}

seed_event() {
    local sequence="$1"
    local developer="$2"
    local tool="$3"
    local quantity="$4"
    local cost="$5"
    local timestamp="$6"
    local event_id
    local payload

    printf -v event_id '00000000-0000-4000-8000-%012d' "$sequence"

    printf -v payload \
        '{"event_id":"%s","developer_id":"%s","tool":"%s","quantity":%s,"cost_usd":%s,"timestamp":"%s"}' \
        "$event_id" "$developer" "$tool" "$quantity" "$cost" "$timestamp"

    post_event 201 "$developer / $tool" "$payload"
}

echo "Verificando disponibilidade da API..."
curl -fsS "$API_URL/health" > /dev/null

echo "Cadastrando eventos válidos..."

# Desenvolvedor 1
seed_event 1 dev-123 devin 12.5 28.13 2026-11-10T10:00:00Z
seed_event 2 dev-123 copilot 30 1.20 2026-11-20T11:00:00Z
seed_event 3 dev-123 bedrock 15000 2.50 2026-12-10T12:00:00Z
seed_event 4 dev-123 devin 8 18.00 2026-12-15T13:00:00Z
seed_event 5 dev-123 copilot 50 2.00 2026-12-20T14:00:00Z

# Desenvolvedor 2
seed_event 6 dev-456 copilot 40 1.60 2026-11-05T09:00:00Z
seed_event 7 dev-456 bedrock 20000 3.00 2026-11-15T10:00:00Z
seed_event 8 dev-456 devin 10 22.50 2026-12-05T11:00:00Z
seed_event 9 dev-456 copilot 60 2.40 2026-12-12T12:00:00Z
seed_event 10 dev-456 bedrock 35000 5.25 2026-12-22T13:00:00Z

# Desenvolvedor 3
seed_event 11 dev-789 devin 6 13.50 2026-11-08T09:00:00Z
seed_event 12 dev-789 bedrock 10000 1.50 2026-11-18T10:00:00Z
seed_event 13 dev-789 copilot 25 1.00 2026-12-08T11:00:00Z
seed_event 14 dev-789 devin 15 33.75 2026-12-16T12:00:00Z
seed_event 15 dev-789 bedrock 40000 6.00 2026-12-23T13:00:00Z

echo "Testando eventos inválidos..."

post_event 400 "UUID inválido" \
    '{"event_id":"abc","developer_id":"dev-123","tool":"devin","quantity":10,"cost_usd":5,"timestamp":"2026-12-15T12:00:00Z"}'

post_event 400 "Ferramenta inválida" \
    '{"event_id":"00000000-0000-4000-8000-000000000016","developer_id":"dev-123","tool":"chatgpt","quantity":10,"cost_usd":5,"timestamp":"2026-12-15T12:00:00Z"}'

post_event 400 "Quantidade e custo inválidos" \
    '{"event_id":"00000000-0000-4000-8000-000000000017","developer_id":"dev-123","tool":"devin","quantity":0,"cost_usd":-5,"timestamp":"2026-12-15T12:00:00Z"}'

post_event 409 "UUID duplicado" \
    '{"event_id":"00000000-0000-4000-8000-000000000001","developer_id":"dev-456","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-20T10:00:00Z"}'

echo "Seed concluído: 15 eventos válidos processados, 3 inválidos e 1 duplicado rejeitados."
