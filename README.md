# Overworld

App pessoal gamificado que reúne a vida inteira num lugar só: treino, tarefas, finanças,
estudos e viagens. Cada área é um atributo de RPG e tudo rende XP, níveis e conquistas. O
primeiro módulo é a academia. "Overworld" é um nome provisório.

🌐 **No ar:** ainda não. Uso privado, só pela rede do dono, até estar pronto.

## 🛠 Stack

| Camada | O que é |
|---|---|
| **Backend** | Go com chi |
| **Banco** | PostgreSQL em container |
| **Frontend** | React 19, TypeScript, Vite e Tailwind 4, como PWA servido pelo Go |
| **IA** | Servidor MCP próprio, com o SDK oficial em Go |
| **Hospedagem** | VPS própria (planejado), em container Docker, acessível só pelo Tailscale |

## ✨ O que ele faz hoje

- Ainda nada: o projeto está em planejamento. O escopo está no
  [`docs/ROADMAP.md`](docs/ROADMAP.md).

## 🚀 Rodando localmente

Ainda não há código.

## 🤖 Uso de IA

Este projeto é desenvolvido com apoio de assistentes de IA (Claude), usados como par de
programação.

- **Onde a IA entra:** discutir arquitetura e alternativas, propor a primeira versão de
  trechos de código, revisar mudanças antes do commit e redigir documentação.
- **O que não é delegado:** as decisões, registradas no
  [`docs/DECISIONS.md`](docs/DECISIONS.md); a revisão de cada mudança antes do commit; e a
  conferência com o sistema rodando.
- **As regras que a IA segue** estão no [`AGENTS.md`](AGENTS.md).

## 📚 Documentação

| Arquivo | Para quê |
|---|---|
| [`AGENTS.md`](AGENTS.md) | Regras para quem (pessoa ou IA) mexe neste repositório |
| [`docs/ROADMAP.md`](docs/ROADMAP.md) | Fases, onde está o MVP e o que vem depois |
| [`docs/DECISIONS.md`](docs/DECISIONS.md) | O que foi decidido, por quê e o custo aceito |
| [`docs/PITFALLS.md`](docs/PITFALLS.md) | Falhas silenciosas que já aconteceram |
| [`docs/ARQUITETURA.md`](docs/ARQUITETURA.md) | Como o sistema funciona por dentro |
| [`docs/PAGES.md`](docs/PAGES.md) | O estado de cada tela |
| [`docs/DESIGN_TOKENS.md`](docs/DESIGN_TOKENS.md) | Cores, tipografia e temas |
| [`docs/GAMIFICACAO.md`](docs/GAMIFICACAO.md) | Eventos, XP, níveis e conquistas |
| [`sql/README.md`](sql/README.md) | Como o schema do banco é versionado |
