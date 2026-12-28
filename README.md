# NexusOS

App pessoal gamificado que reúne a vida inteira num lugar só: treino, tarefas, finanças,
estudos e viagens. Cada área é um atributo de RPG e tudo rende XP, níveis e conquistas. O
primeiro módulo é a academia.

🌐 **No ar:** `nexus.joaomendes.dev.br`, em produção desde 16/12/2026.

## 🛠 Stack

| Camada | O que é |
|---|---|
| **Backend** | Go com chi |
| **Banco** | PostgreSQL 18 em container (`sqlc` + `pgx`) |
| **Frontend** | React 19, TypeScript, Vite e Tailwind 4, como PWA offline-ready servido pelo Go |
| **IA & MCP** | Cascata 100% gratuita (Groq → OpenRouter → Gemini) com fallback local, RAG híbrido (RRF) e servidor MCP oficial em Go (35 ferramentas, 3 Resources, 2 Prompts) |
| **Hospedagem** | VPS própria em container Docker |

## ✨ O que ele faz hoje

- **Treino ao vivo (celular e desktop):** série por série, aquecimento isolado da progressão/recordes/volume, chips clicáveis para pular aparelho ocupado, calculadora de anilhas, Screen Wake Lock, timer de descanso com som (Web Audio API) e fila offline com sincronização automática.
- **Referências visuais em 3 camadas:** mapa muscular SVG original, link de vídeo sob demanda com assistente de IA e foto própria do aparelho salva fora do banco (`MEDIA_DIR`) + notas de regulagem.
- **Planos completos:** criar planos do zero, renomear/apagar planos e treinos, arrastar-e-soltar no computador, prioridades e recomendação inteligente do treino do dia.
- **Agenda inteligente:** feito, cardio, faltou, descanso manual/automático e compensação automática de falta quando a meta semanal é cumprida no dia de descanso.
- **Treinador ativo, corpo do dia e avisos:** percebe faltas, adapta o treino a esporte, sono, dor ou lesão, monta treinos para semanas de 3 ou 4 dias, enxuga excessos por músculo e envia lembrete diário no celular (Web Push).
- **Corpo 3D:** registro de peso, altura e 14 contornos corporais num humanoide 3D animado com evolução ao longo do tempo.
- **Progresso e análise:** evolução geral em %, gráficos por exercício (peso + repetições, maior peso e volume) com filtros de período, painel de volume semanal por grupo vs plano, detector de platôs com RIR, mapa anual de 52 semanas e revisão semanal em cache.
- **Voz, RAG e MCP:** comandos por voz/texto com confirmação em 1 toque, busca híbrida nas notas de treino e integração completa com o Claude (desktop e celular via OAuth).
- **Gamificação:** XP por constância e registro, patentes F → SS, missões semanais, liga pessoal e conquistas da academia.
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
