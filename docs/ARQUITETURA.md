# 🏗️ ARQUITETURA.md — como o Overworld funciona

> Como o sistema funciona **hoje**, por dentro. Mudou o funcionamento, muda este arquivo no
> mesmo commit. O porquê de cada escolha está no [`DECISIONS.md`](DECISIONS.md).

> 🕐 **Arquitetura planejada.** Nada abaixo existe em código ainda.

## Visão geral

```
celular ou navegador ──Tailscale──> proxy (HTTPS) ──rede interna──> nexus-os:8080 ──> PostgreSQL
Claude ──MCP──> servidor MCP (mesmo binário, mesmas regras de domínio) ──> PostgreSQL
```

- **Monolito modular:** cada área da vida é um módulo do mesmo app (academia, depois
  tarefas, finanças...). Os módulos gravam eventos; o motor de gamificação transforma os
  eventos em XP ([`GAMIFICACAO.md`](GAMIFICACAO.md)).
- **Um binário Go** serve a API e os arquivos do frontend (PWA), como no AniDeck.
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

Toda tabela de dado de usuário tem `user_id`. Carga sempre em kg, no total.

## Rotas

| Método | Rota | Autenticação | O que faz |
|---|---|---|---|
| GET | `/health` | Nenhuma | Confere se o servidor e o banco respondem |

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
| **Portas** | Só o app publica porta | Nenhuma: acesso pela rede privada |
| **Variáveis** | `.env` local, ou valores de desenvolvimento no compose | O `.env` do servidor |

Deploy desligado: o projeto ainda não roda no servidor.
