# AGENTS.md

> Regras para quem trabalha neste repositório, pessoa ou IA. Ferramentas de IA (Claude Code,
> Cursor, Codex CLI etc.) leem este arquivo antes de qualquer tarefa.

## Este repositório

**NexusOS** é um app pessoal gamificado que centraliza a vida (treino,
tarefas, finanças, viagens) num lugar só. O MVP é o módulo de academia.

- **Endereço:** `nexus.joaomendes.dev.br`, no ar desde 16/12/2026. Push na `main` publica.
- **Stack:** Go com chi · PostgreSQL em container · React 19, TypeScript, Vite e Tailwind 4
  como PWA, servido pelo Go · servidor MCP com o SDK oficial em Go.
- **Documentação em `docs/`.** Na raiz ficam só este `AGENTS.md`, que as ferramentas de IA
  procuram ali, e o `README.md`, a porta de entrada do repositório.
- **Repositório público.** Nada de IP, nome de usuário do servidor, conteúdo de `.env`, regra
  de firewall ou porta aberta para a internet entra aqui, nem em documentação, nem em
  comentário. Portas internas dos containers podem aparecer: só existem na rede do compose.
- **Dado pessoal nunca entra no Git:** perfil, peso, treinos, plano real, histórico e
  extratos. O app é de uso pessoal, mas o código é público. Os dados do piloto ficam em
  `dados-piloto/`, que o `.gitignore` exclui, ou fora do repositório; testes e exemplos usam
  dados inventados, marcados como tal.
- **A infraestrutura do servidor é mantida no repositório privado `infra`:** compose de
  produção e proxy. DNS, backup e variáveis do servidor também ficam fora daqui. Não proponha
  criar nada disso neste repositório; quando uma mudança exigir algo no servidor (serviço no
  compose, subdomínio, variável nova), indique o que precisa mudar lá.
- **O mesmo compose roda nos dois lados.** O `docker-compose.yml` deste repositório roda o
  projeto localmente e no servidor; lá, um `docker-compose.override.yml` (fora do Git) põe
  domínio e rede do proxy. Mudança no compose ou no `Dockerfile` vale para os dois lados.
  Detalhes no `docs/ARQUITETURA.md`.

## Regras deste projeto

Valem só aqui. Cada uma com o motivo, para não ser quebrada sem saber o custo.

- **O nome do app vive num lugar só** (`client/src/app/nome.ts`, que também gera o manifest
  do PWA). Trocar o nome não pode exigir busca no código.
- **Toda tabela de dado de usuário tem `user_id`,** mesmo com um usuário só. Abrir o app a
  outras pessoas não pode exigir refazer o banco.
- **O registro guarda o que foi feito, exatamente como informado.** Nunca supor nem completar
  carga ou reps; na dúvida, perguntar. `set_logs` é a fonte da verdade, e resumos ("4 x 8")
  são calculados, nunca gravados no lugar dele.
- **Carga sempre em kg, no total.** Aparelho com carga por lado é marcado em `per_side`; a
  tela mostra "26 kg em cada halter" (halter) ou "30 kg de cada lado (60 kg no total)".
- **Plano separado do registro.** Mudar o plano nunca altera o histórico.
- **Módulos emitem eventos e não sabem de XP.** Só o motor de gamificação transforma evento
  em XP, para um módulo novo ganhar gamificação sem mudar o motor.
- **XP premia constância e registro, nunca volume.** Treinar demais ou gastar dinheiro nunca
  rende XP. Histórico importado rende XP com as mesmas regras, no dia em que foi feito: o app
  é de uma pessoa só, e o histórico é o treino dela.
- **Valores de XP ficam em configuração,** não no código.
- **Componente nunca usa cor fixa,** só token semântico (`docs/DESIGN_TOKENS.md`). O hex
  existe só no bloco onde é definido; opacidade usa `color-mix`.
- **O servidor MCP usa as mesmas regras do app** (mesmo código de domínio), com token
  próprio, escopo limitado e registro de cada ação.

## Lições de outros projetos que valem aqui

Cada uma já custou caro em outro repositório.

- **Erro de serviço de terceiro é `503`, nunca `500`.** `500` diz "o meu código quebrou";
  `503`, "um serviço do qual eu dependo está fora". O motivo vai no corpo da resposta.
- **Variável de ambiente obrigatória faltando derruba o boot**, com o nome dela no log. Falha
  tardia, no meio de uma requisição, esconde que a causa era configuração.
- **Identidade vem do token.** O id e o perfil do usuário saem do token validado, nunca do
  corpo, da URL ou da query string.
- **Recurso de outro usuário responde `404`, não `403`.** O `403` confirma que o recurso
  existe.
- **Schema versionado em arquivos numerados** (`sql/` ou as migrations da ORM), e arquivo
  aplicado nunca é editado. Nunca `CREATE TABLE IF NOT EXISTS` no boot: cria, mas nunca
  altera, e esconde a diferença entre o código e o banco.
- **No servidor, nenhum container publica porta com `ports`.** O proxy alcança a aplicação
  pela rede interna (`expose`); porta publicada fica aberta mesmo sem regra no firewall.
  Localmente, só o ponto de entrada publica porta.
- **Fim de linha LF em todos os arquivos**, pelo `.gitattributes`. Script com CRLF quebra no
  container Linux com um erro que não aponta a causa.
- **Texto do usuário nunca vira HTML sem escape.** HTML permitido só por lista fechada, com
  biblioteca de sanitização, nunca com regex própria.
- **Segredo fica no servidor.** O que vai para o navegador, qualquer visitante lê, inclusive
  as variáveis que o build do frontend embute.

## Fluxo de trabalho obrigatório

1. **Toda alteração com decisão nasce de uma issue**, escrita antes do código, por um dos
   modelos em `.github/ISSUE_TEMPLATE/`: **Funcionalidade** ou **Bug**. A issue é
   obrigatória quando a alteração:
   - mexe em schema, dado de usuário, autenticação ou regra de negócio;
   - corrige bug, de qualquer tamanho: a causa é o que mais ensina, e some se não for escrita;
   - envolve escolha estrutural: biblioteca nova, padrão de componente, navegação;
   - muda como o projeto sobe ou é publicado: compose, `Dockerfile`, CI, deploy.

   Dispensam issue: texto de interface, ajuste visual dentro do padrão, documentação,
   configuração do repositório, refatoração sem mudança de comportamento e atualização de
   dependência sem mudança de código (`chore(deps)`). Na dúvida: daqui a três meses, alguém
   vai perguntar "por que foi feito assim?"? Se sim, abre issue.

2. **Toda alteração entra primeiro na branch `staging`**, nunca direto na `main`. A `main` é
   a versão publicada: com o deploy ligado, o push nela publica. O CI roda a cada push na
   `staging`; enquanto ele estiver desligado, a promoção depende de conferência local, com o
   sistema rodando.

3. **Commits:** `tipo(escopo): descrição curta (closes #NN)`. Tipos: `feat`, `fix`,
   `refactor`, `docs`, `chore`. O escopo é a label de área (`backend`, `frontend`...);
   documentação e configuração fora de uma área de código usam `infra`. O `closes #NN` só
   fecha a issue quando o commit chega à `main`.

**Labels:** catálogo do `modelo-projeto`, nome em inglês e descrição em português. Toda issue
recebe um tipo e uma ou mais áreas. Os modelos de issue aplicam `feature` e `bug` pelo nome
exato: renomear uma delas faz o modelo deixar de aplicá-la, sem erro. Label que só serve a
este projeto é criada só aqui, com descrição, e listada em "Regras deste projeto".

| Grupo | Labels |
|---|---|
| Tipo | `feature`, `enhancement`, `bug`, `security`, `refactor`, `documentation`, `chore`, `decision` |
| Área | `backend`, `frontend`, `database`, `auth`, `infra`, `integration`, `ai`, `mobile`, `ui/ux` |

**Milestones:** opcionais, para projeto com prazo ou fase com muitas issues. A fase do
`docs/ROADMAP.md` vira um milestone com o mesmo nome; o escopo continua no roadmap.

**Quadro** (GitHub Projects): **Todo → In Progress → Staging Done → Done**.

- A issue nova entra sozinha em Todo, pelo auto-add; a fechada vai sozinha para Done.
- A passagem para Staging Done é manual: o `closes` só age na `main`.
- Nunca arraste um cartão para Done à mão: isso fecha a issue antes de o código chegar à
  `main`.

```bash
# 1. Staging local atualizada
git checkout staging
git pull origin staging

# 2. Preparar e conferir, numa passada só, o que vai entrar no commit
git add -A && git status && git --no-pager diff --cached -M

# 3. Commitar e subir para a staging
git commit -m "tipo(escopo): descrição curta (closes #NN)"
git push origin staging

# 4. Com o CI verde (ou a conferência local): promover e voltar à staging
git checkout main
git pull origin main
git merge staging --no-edit
git push origin main
git checkout staging
```

- `--no-edit` evita que o merge abra o Vim.
- **Revert sempre pelo código do commit** (`git revert a1b2c3d`), nunca por `HEAD`.
- **Action verde não garante código novo.** Antes de acusar o deploy, confira o commit na
  `main` do GitHub e no `git log --oneline -3` do servidor.
- **Em mais de uma máquina:** push antes de sair de uma, pull antes de começar na outra.

## Regras de código

Prefira a solução simples e defensável à mais abstrata: todo código daqui precisa poder ser
explicado, linha por linha, por quem o mantém.

4. **Comentários explicam o quê e o porquê**, em tom formal e impessoal, numa linha sempre
   que possível, e só onde o porquê não é óbvio. Número de issue não entra no código.

5. **Segurança não é uma fase separada.** Entrada de usuário, autenticação e dado sensível já
   nascem com validação.

6. **Verificação de dependências.** Antes de propor pacote, SDK, API ou versão de Action,
   confira se é a versão atual e mantida. Pacote obsoleto ou em fim de vida não entra. Sem
   certeza, pesquise antes de gerar o código.

7. **Suspeita não é achado.** Não aponte problema sem o arquivo na mão. Peça o arquivo, ou o
   `grep` que localiza os pontos de uso, e só então conclua.

8. **Revisão antes do commit** em mudança não trivial (feature nova, autenticação, dado
   sensível): a saída de `git diff --cached` é lida antes do commit.

## Regras de documentação

9. **Um fato, um lugar.** Nada é copiado de um documento para outro; um aponta para o outro.

   | Arquivo | O que mora nele |
   |---|---|
   | `docs/ROADMAP.md` | Escopo: fases, MVP, dívidas, ideias. A cada entrega, no mesmo push: itens marcados com `[x]` e a issue, e a tabela de status |
   | `docs/DECISIONS.md` | Decisões estruturais, com o porquê e o custo aceito. Não é log de commit |
   | `docs/PITFALLS.md` | Falhas silenciosas que já aconteceram. Corrigida é marcada, nunca apagada |
   | `docs/ARQUITETURA.md` | Como o sistema funciona hoje. Mudou o funcionamento, muda no mesmo commit |
   | `docs/PAGES.md` | Estado de cada tela |
   | `docs/DESIGN_TOKENS.md` | Cores, tipografia, temas e layout por tamanho de tela |
   | `docs/GAMIFICACAO.md` | Eventos, regras de XP, níveis e conquistas |
   | `sql/` | Schema versionado. Arquivo aplicado nunca é editado |

10. **Fase nova não vai para o fim da fila.** Dívida ou requisito descoberto no caminho vira
    fase intermediária (ex.: 3.5), entre as duas que a originaram.

11. **Armadilha conhecida tem pergunta obrigatória.** Tarefa que toca a área de uma armadilha
    do `docs/PITFALLS.md` responde a pergunta dela, com o arquivo real na mão.

## Este projeto no portfólio

Este projeto aparece no portfólio **JVM Systems** (`joaomendes.dev.br`, repositório
`jvm-systems`), por um arquivo em `src/content/projetos/`. O site não afirma nada que o
código não sustente: entrega que muda o estado, a fase, a stack ou a capa muda também o
estudo de caso.
