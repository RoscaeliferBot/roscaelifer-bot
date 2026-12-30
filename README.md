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

## API

Huma + chi + GORM + PostgreSQL, com login pelo OAuth2 do Discord (disgo).

### Primeira execução
1. No [Developer Portal](https://discord.com/developers/applications), em **OAuth2**, copie o Client ID e o Client Secret e cadastre o redirect `http://localhost:8080/auth/discord/callback`.
2. Copie para o seu `.env` o bloco da API e o das migrações que estão no `.env.example`.
3. Suba o banco, aplique as migrações e rode a API:

```sh
docker compose up -d --wait postgres
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 up
go run ./cmd/api
```

| Endereço | O quê |
|---|---|
| http://localhost:8080/docs | Scalar |
| http://localhost:8080/swagger | Swagger UI |
| http://localhost:8080/openapi.json | baixar especificação OpenAPI em JSON |
| http://localhost:8080/openapi.yaml | baixar especificação OpenAPI em YAML |
| http://localhost:8080/auth/discord/login | entrar (abra no navegador) |

Depois de entrar, as rotas privadas funcionam no Scalar e no Swagger, porque o cookie de sessão vai junto.

Defina `APP_ENV=production` no ambiente de produção para desativar Scalar, Swagger, OpenAPI JSON/YAML e schemas. Configure também `LOGIN_REDIRECT` para a página do seu frontend; sem isso a API não inicia em produção. No ambiente local, `APP_ENV=development` (padrão) mantém a documentação e o redirecionamento para `/docs`.

### Migrações
O goose lê as variáveis `GOOSE_*` do `.env`.

```sh
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 status              # ver situação
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 up                  # aplicar pendentes
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 down                # desfazer a última (apaga dados)
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 create nome sql     # criar nova
```

Ao criar uma tabela, escreva a migração e o struct em `internal/shared/model`. Não edite uma migração já aplicada em produção.

### Docker
    docker build -f cmd/api/Dockerfile -t roscaelifer-api .

As variáveis de ambiente são passadas na execução; o `.env` não vai na imagem.

### Testes
    go test ./internal/api

## Configuração por servidor

Fica na tabela `guild_settings` e só o **dono** e **administradores** alteram. O `bot` e o `cards` guardam em cache por 30 s.

Padrão de um servidor novo: só o dono usa o `/moderate`, a ratoeira fica desligada, sem cargo de booster e sem links.

| Rota | O quê |
|---|---|
| `GET /guilds/{guild_id}/settings` | tudo |
| `PUT .../settings/moderation` | cargos e ações do `/moderate` |
| `PUT .../settings/automod` | ratoeira (mousetrap) |
| `PUT .../settings/general` | canal de anúncios e cargo de booster |
| `PUT .../settings/socials` | links do `/social` |

Cada `PUT` substitui a seção inteira. Entre antes em `/auth/discord/login`.

### Valores que estavam nos JSON antigos
`PUT .../moderation`
```json
{"role_ids": ["1254151838287138887", "1254154469428691035"], "actions": ["delete_message", "timeout", "kick", "ban", "unban"]}
```
`PUT .../general`
```json
{"announcement_channel_id": "1273056464705032304", "booster_role_id": "1370417775465467924"}
```
`PUT .../automod`
```json
{"mousetrap_enabled": true, "mousetrap_channel_id": "1463941250464878735", "long_member_days": 7}
```
`PUT .../socials`
```json
{"portfolio": "https://nathanmiguel.discloud.dev/", "youtube": "https://www.youtube.com/@NathanMiguel1", "instagram": "https://www.instagram.com/nathan_cmiguel/", "github": "https://github.com/nathancmiguel", "x": "https://x.com/nathancmig", "fab": "https://www.fab.com/sellers/Nathan%20Miguel"}
```

`bot`, `cards` e `api` agora exigem `DATABASE_URL`; a `api` também exige `BOT_TOKEN`.
