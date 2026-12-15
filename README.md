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

- Ainda nada com dado: existem o esqueleto do backend (servidor, migrations e o schema da
  academia) e o do frontend (layout para celular e desktop, tema claro e escuro, telas
  vazias). O escopo está no
  [`docs/ROADMAP.md`](docs/ROADMAP.md).

## 🚀 Rodando localmente

Precisa do Docker. Na raiz do repositório:

```bash
docker compose up --build
```

O `http://localhost:8080/health` responde `{"status":"ok"}`. O compose sobe o
banco, aplica o `sql/` com o `cmd/migrate` e só então sobe o app. Os valores do compose são
de desenvolvimento; nenhum `.env` é necessário.

Abre o app em `http://localhost:8080`.

Para mexer no frontend com recarga na hora, com o compose rodando (precisa do Node 24):

```bash
cd client
npm install
npm run dev
```

Testes:

```bash
go test ./...                              # Go, na raiz (versão do go.mod)
cd client && npm run lint && npm test      # frontend
```

Os testes que aplicam o `sql/` num banco de verdade só rodam com `TEST_DATABASE_URL`
apontando para um banco descartável: eles apagam o schema `public`.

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
