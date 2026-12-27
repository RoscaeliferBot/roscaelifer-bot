# Roscalifer

Dois serviços, o mesmo token, sem comunicação entre eles:

| Serviço | Faz | Rodar |
|---|---|---|
| `bot` | slash commands, modais, automod, remove o cargo de booster | `go run ./cmd/bot` |
| `cards` | entrada, saída, ban e boost: fila e geração de cards | `go run ./cmd/cards` |

Rode os dois. No portal do Discord, os intents **Server Members** e **Message Content** precisam estar ativos.

## Antiratelimit
- disgo: buckets por rota e espera nos 429.
- `internal/shared/ratelimit`: teto de requisições por segundo por serviço e bloqueio ao acumular respostas 401/403/429.
- `internal/cards/queue`: um card por vez, intervalo mínimo, limite de tamanho, sem duplicados, expiração e novas tentativas.

A fila fica em memória: reiniciar o `cards` descarta o que não foi enviado a tempo.

## Deploy
    go run ./tools/package bot     # dist/bot.zip
    go run ./tools/package cards   # dist/cards.zip

Os zips incluem o `.env`: não compartilhe.

## Prévia dos cards
    CARD_PREVIEW=/tmp go test ./internal/cards/render
