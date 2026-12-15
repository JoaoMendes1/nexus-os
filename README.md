# __NOME__

<!-- MODELO: comentários como este são instruções do modelo. Faça o que pedem e apague.

1. FICHA DE ADAPTAÇÃO. Preenchida a partir da proposta do projeto, antes de qualquer arquivo
mudar. Cada resposta decide uma peça:

| Pergunta | Sim | Não |
|---|---|---|
| Tem telas? | Fica docs/PAGES.md | Apague docs/PAGES.md |
| Outro projeto, ou quem avalia, consome a API? | Fica docs/API.md | Apague docs/API.md |
| Tem banco com SQL à mão? | Fica sql/ | Apague sql/ (com ORM, as migrations dela são o schema) |
| Alguém roda o projeto fora da VPS? | Ficam "Duas formas de rodar" no AGENTS.md e a coluna Local no ARQUITETURA.md | Apague os dois |
| Vai para a VPS? | Fica o deploy.yml, desligado até o servidor estar pronto | Apague o deploy.yml |
| É entregue a terceiros (teste técnico, cliente)? | Tire do comentário as três regras de "Regras deste projeto" e crie a label optional | Apague as três |

Também da proposta: as convenções de código da stack (em "Regras deste projeto"), as fases
do ROADMAP.md e as decisões de stack no DECISIONS.md.

2. PASSOS, nesta ordem, no terminal (Git Bash no Windows):

- Branch staging: git checkout -b staging && git push -u origin staging
- Marcadores, com Ctrl+Shift+H no VS Code. __NOME__ é o nome de exibição (ex.: JVM Console),
  __SLUG__ o nome do repositório, da pasta no servidor e do container (ex.: jvm-console),
  __DATA__ a data de criação (dd/mm/aaaa).
- Ficha aplicada: o que saiu é apagado com git rm, e as linhas dele na tabela
  "Documentação" abaixo também.
- Labels (precisa do GitHub CLI logado):
  gh label clone JoaoMendes1/modelo-projeto --force
  for l in accessibility duplicate "good first issue" "help wanted" invalid question wontfix; do gh label delete "$l" --yes; done
- Quadro: "Make a copy" do projeto "Modelo de quadro", ligado a este repositório. O auto-add
  não vem na cópia: em Workflows, ligue "Auto-add to project" com o filtro is:issue.
- Milestones, só com prazo ou fase com muitas issues.
- Primeiro commit na staging: chore(infra): inicia o projeto a partir do modelo -->

Uma frase sobre o que o projeto é e para quem ele serve.

🌐 **No ar:** ainda não. <!-- MODELO: quando estiver, troque pelo endereço real. -->

## 🛠 Stack

| Camada | O que é |
|---|---|
| **Backend** | |
| **Banco** | |
| **Frontend** | |
| **Hospedagem** | VPS própria, em container Docker atrás do Caddy |

<!-- MODELO: apague as camadas que o projeto não tem. Se ainda não está no servidor, troque a
hospedagem por "VPS própria (planejado)". -->

## ✨ O que ele faz hoje

- Ainda nada: o projeto está em planejamento. O escopo está no
  [`docs/ROADMAP.md`](docs/ROADMAP.md).

## 🚀 Rodando localmente

<!-- MODELO: escreva quando houver código. O mínimo: o que precisa estar instalado, o
comando, o endereço que abre no navegador e, se houver, quais variáveis copiar do
.env.example. Quem clona tem que conseguir rodar só com isto. -->

## 🤖 Uso de IA

<!-- MODELO: ajuste ao que foi de fato usado. Seja específico e não exagere em nenhum dos
sentidos. -->

Este projeto é desenvolvido com apoio de assistentes de IA (<!-- MODELO: quais -->), usados
como par de programação.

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
| [`docs/API.md`](docs/API.md) | O contrato da API com quem a consome |
| [`sql/README.md`](sql/README.md) | Como o schema do banco é versionado |

Faz parte do portfólio [JVM Systems](https://joaomendes.dev.br).
