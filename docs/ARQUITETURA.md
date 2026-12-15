# 🏗️ ARQUITETURA.md — como o Overworld funciona

> Como o sistema funciona **hoje**, por dentro. Mudou o funcionamento, muda este arquivo no
> mesmo commit. O porquê de cada escolha está no [`DECISIONS.md`](DECISIONS.md).

> 🚧 **Em construção.** Existem o servidor com `/health`, o `cmd/migrate`, o schema da
> academia (`sql/001`) e o esqueleto do frontend (layout, temas e telas vazias). O resto
> desta página é o plano.

## Visão geral

```
celular ou navegador ──Tailscale──> proxy (HTTPS) ──rede interna──> nexus-os:8080 ──> PostgreSQL
Claude ──MCP──> servidor MCP (mesmo binário, mesmas regras de domínio) ──> PostgreSQL
```

- **Monolito modular:** cada área da vida é um módulo do mesmo app (academia, depois
  tarefas, finanças...). Os módulos gravam eventos; o motor de gamificação transforma os
  eventos em XP ([`GAMIFICACAO.md`](GAMIFICACAO.md)).
- **Um binário Go** serve a API e os arquivos do frontend (PWA), como no AniDeck.

| Pasta | O que guarda |
|---|---|
| `cmd/server/` | O servidor HTTP: lê a configuração, abre o pool do banco e desliga com calma no `SIGTERM` |
| `cmd/migrate/` | Aplica os arquivos de `sql/` que faltam, um por transação, com checksum e trava |
| `internal/config/` | Lê as variáveis de ambiente; obrigatória faltando derruba o boot com o nome dela |
| `internal/httpapi/` | Rotas e middlewares (chi) |
| `sql/` | Schema versionado |
| `client/` | Frontend: React 19, Vite, Tailwind 4. `src/app/` (nome, rotas, navegação), `src/tema/`, `src/components/`, `src/pages/` |

**Frontend no servidor:** o build (`client/dist`) vai para a imagem, e o Go o serve quando
`STATIC_DIR` está preenchida. Caminho que não é arquivo recebe o `index.html`, porque quem
resolve `/treino` é o roteador do React; arquivo com extensão que não existe é `404`. Os
arquivos de `assets/` têm hash no nome e ficam em cache por um ano; o `index.html`, nunca.

**Frontend em desenvolvimento:** `npm run dev` no `client/` (Vite, com recarga na hora), que
repassa `/api` e `/health` para o Go em `localhost:8080`.
- **Tarefas em segundo plano** (alertas, importações, resumos) rodam como worker: mesma
  imagem, outro comando, sem porta.

## Autenticação

Passkeys, com 2FA como reserva. Sessões curtas e revogáveis. O `user_id` sai sempre da
sessão validada. O servidor MCP usa um token próprio, com escopo limitado aos módulos
liberados, e registra cada ação.

## Banco

O plano (o que se pretende fazer) fica separado do registro (o que foi feito). Mudar o plano
nunca altera o histórico.

| Grupo | Tabelas | Para quê |
|---|---|---|
| Catálogo | `exercises` | Exercícios, com equipamento, incremento de carga e `per_side` |
| Plano | `workout_plans`, `plan_workouts`, `plan_exercises` | O que se pretende fazer, com a ordem da sequência |
| Registro | `workout_sessions`, `session_exercises`, `set_logs` | O que foi feito, série por série. `set_logs` é a fonte da verdade |
| Gamificação | `events`, `xp_ledger`, `achievements`, `user_achievements` | Compartilhadas por todos os módulos |

- **Toda tabela de dado de usuário tem `user_id`,** inclusive as filhas. A chave
  estrangeira das filhas usa o par `(id, user_id)` do pai: o banco recusa ligar um registro
  a um pai de outro usuário, mesmo que o código erre.
- **`NULL` quer dizer "não informado".** Nada é completado com zero.
- **Carga sempre em kg, no total,** com duas casas. `per_side` marca aparelho com carga por
  lado; `load_unit` e `reps_unit` cobrem peso do corpo e exercício por tempo.
- **`workout_sessions.imported`** marca a sessão vinda da importação do histórico, que não
  rende XP.
- **Acesso ao banco:** `pgx` (driver). As consultas vão ser geradas pelo `sqlc` a partir de
  SQL escrito à mão, quando a primeira existir.
- **Gamificação** (`events`, `xp_ledger`, `achievements`) entra num arquivo próprio, junto
  com o motor.

## Rotas

| Método | Rota | Autenticação | O que faz |
|---|---|---|---|
| GET | `/*` | Nenhuma | Build do frontend (só com `STATIC_DIR`); o login entra antes dos dados |
| GET | `/health` | Nenhuma | `200` com o banco no ar; `503` (dependência fora), com o motivo, quando ele não responde em 2 s |

## Integrações externas

Nenhuma no MVP.

## Variáveis de ambiente

Os nomes estão no [`.env.example`](../.env.example). Variável obrigatória faltando derruba o
boot, com o nome dela no log.

## Onde o projeto roda

| | Local | Servidor |
|---|---|---|
| **Para quê** | Desenvolver | Uso diário |
| **Compose** | O `docker-compose.yml` deste repositório | O do repositório privado `infra` |
| **Containers** | `db` (PostgreSQL 18), `migrate` (roda e sai) e `app` | Os mesmos, no compose do `infra` |
| **Portas** | Só o app publica, em `127.0.0.1:8080` | Nenhuma: acesso pela rede privada |
| **Variáveis** | `.env` local, ou valores de desenvolvimento no compose | O `.env` do servidor |

Deploy desligado: o projeto ainda não roda no servidor.
