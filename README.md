# NexusOS

App pessoal gamificado que reúne a vida inteira num lugar só: treino, tarefas, finanças,
estudos e viagens. Cada área é um atributo de RPG e tudo rende XP, níveis e conquistas. O
primeiro módulo é a academia.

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

- **Treino ao vivo:** série por série, com o alvo do plano, a última vez, o timer de
  descanso e a sugestão de carga por progressão dupla.
- **Planos:** treinos editáveis, com grupos prioritários. O treino do dia é recomendado pelo histórico (grupo parado há mais tempo, recuperação, prioridades), com o porquê na tela.
- **Progresso:** gráfico por exercício, recordes e histórico.
- **XP e níveis:** treino concluído, registro completo e recorde pessoal rendem XP de Força.
- **Claude pelo MCP:** consultar o treino e registrar séries por conversa no Claude Code.
- **Entrada com passkey**, com códigos de recuperação.

O escopo e o que falta estão no [`docs/ROADMAP.md`](docs/ROADMAP.md).

## 🚀 Rodando localmente

Precisa do Docker. Na raiz do repositório:

```bash
docker compose up --build
```

O `http://localhost:8080/health` responde `{"status":"ok"}`. O compose sobe o
banco, aplica o `sql/` com o `cmd/migrate` e só então sobe o app. Os valores do compose são
de desenvolvimento; nenhum `.env` é necessário.

Abre o app em `http://localhost:8080`. O código do primeiro acesso, no ambiente local, é
`primeiro-acesso-local`.

**Seus dados entram sozinhos:** com o arquivo de importação em `dados-piloto/ppl-piloto.json`
(pasta que o Git ignora), o app importa plano e histórico na primeira vez que a conta estiver
vazia. Depois disso não reimporta, para não desfazer o que for editado no app. Sem o
arquivo, o app sobe vazio. O formato está em
[`docs/exemplos/importacao.exemplo.json`](docs/exemplos/importacao.exemplo.json).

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
