# 🗺️ Roadmap do NexusOS

Este documento mapeia a evolução do projeto: o que já está de pé, o que está em andamento
e o que vem depois.

> **Decisão de arquitetura não mora aqui.** Escopo é o que vai ser feito; o porquê vai
> para o [`DECISIONS.md`](DECISIONS.md).

> **Um módulo por vez.** Cada fase começa quando a anterior está em uso diário, não numa
> data fixa. Um app com "a vida toda" é onde projetos pessoais morrem.

## 📍 Status (15/12/2026)

| Fase | Status |
|---|---|
| 0 · Planejamento: protótipo e documentação | 🚀 Em andamento |
| 1 · MVP: academia, XP e MCP | 🚀 Em andamento |
| 2 · Tarefas e hábitos | 🕐 Planejada |
| 3 · Finanças | 🕐 Planejada |
| 4 · Hobbies, estudos e código | 🕐 Planejada |
| 5 · Viagens | 🕐 Planejada |

---

## 🎯 Onde está o MVP

O MVP é a Fase 1. **Está pronto quando o dono treinar uma semana inteira registrando tudo
pelo app, sem anotar em outro lugar.**

---

## 🧭 Fase 0: Planejamento (🚀 Em andamento)

- [x] Protótipo navegável das telas principais
- [x] Documentação-base criada a partir do `modelo-projeto`
- [x] Decisões de stack registradas no `DECISIONS.md`
- [ ] Perguntas em aberto dos dados piloto respondidas (fora do repositório)
- [x] Domínio definitivo decidido: `nexus.joaomendes.dev.br` (as passkeys ficam presas a ele)

## 🏗️ Fase 1: MVP, academia + XP + MCP (🚀 Em andamento)

Base:

- [x] Esqueleto: servidor Go com `/health`, PostgreSQL no compose local, migrations (#1)
- [x] Frontend: tokens, temas claro e escuro, layout por tamanho de tela, manifest do PWA (#2)
- [ ] Service worker (uso offline), quando houver dado para guardar
- [x] Login com passkeys, sessões curtas e revogáveis (#3)
- [x] Reserva para quando as passkeys se perderem (códigos de recuperação) (#6)

Academia:

- [ ] Cadastro de exercícios, com grupo muscular, equipamento e incremento da carga (já dá
      para criar durante o treino; falta a tela do catálogo)
- [x] Planos de treino (PPL A/B) com séries, faixa de reps e carga alvo por exercício (#10)
- [ ] Criar plano do zero, renomear treinos e arrastar e soltar no desktop
- [x] Sessão ao vivo: cada série com carga e reps, troca de carga no meio do exercício e
      troca de exercício por substituto (#4)
- [x] Timer de descanso (#4)
- [x] "Última vez": as séries do mesmo exercício no treino anterior (#4)
- [x] Histórico e gráfico por exercício, com recordes (#8)
- [x] Sugestão de carga por progressão dupla, desligável por exercício do plano (#9)
- [x] Próximo treino pela sequência, não pelo dia da semana (#4)
- [x] Registrar treino já feito de uma vez, pela tela ou pelo Claude (#15)
- [x] Agenda do mês: feito, faltou, descanso (marcado ou depois de um ciclo seguido) e previsto pela recomendação do dia (#21)
- [x] Cardio (bicicleta, corrida...) com tipo e duração, na agenda como atividade e pelo MCP `registrar_cardio` (#23)
- [x] Histórico e agenda pelo Claude: ferramentas `historico` (período) e `agenda` (mês) no MCP (#28)
- [x] Editar treino já registrado (séries, peso, reps, exercícios, dia), pela Agenda e pelo MCP `corrigir_treino` (#31)
- [x] Pelo Claude, tudo o que o app faz: editar o plano, cadastrar exercício, concluir e descartar treino, corrigir série, marcar descanso, XP e meta (#38)
- [ ] Fotos de referência por exercício, tiradas pelo próprio celular (#17)
- [x] Treino do dia recomendado pelo histórico (grupo parado há mais tempo, recuperação, prioridades), com o porquê na tela e no MCP (#14)
- [x] Importação do plano e do histórico do piloto, a partir de um arquivo fora do
      repositório (#5)

Gamificação e IA:

- [x] Motor de eventos e XP, níveis geral e por atributo, recorde pessoal (#7)
- [x] Treinos importados rendem XP (#32)
- [x] Patente F → SS, missões da semana e liga pessoal com meta de dias (#33)
- [ ] Conquistas da academia
- [x] Servidor MCP: registrar série, consultar última vez, consultar treino do dia, pelo Claude Code no computador (#12)
- [x] MCP no app do Claude (celular, claude.ai): login OAuth no NexusOS (#16)

Publicação:

- [ ] Serviço e banco no compose do `infra`, backup diário criptografado, acesso pelo
      Tailscale

## ✅ Fase 2: Tarefas e hábitos (🕐 Planejada)

- [ ] Tarefas diárias estilo Habitica, com XP de Disciplina
- [ ] Ouro e loja de recompensas reais (ideia do protótipo inicial)

## 💰 Fase 3: Finanças (🕐 Planejada)

- [ ] Importação de extrato OFX/CSV
- [ ] Metas de economia, com conquistas por meta atingida

## 🎮 Fase 4: Hobbies, estudos e código (🕐 Planejada)

- [ ] Integração com GitHub e GitLab
- [ ] XP por hobby e estudo

## ✈️ Fase 5: Viagens (🕐 Planejada)

- [ ] Busca de passagens por período, com alertas de preço. Nenhuma API garante o preço
      exato: as tarifas vêm de cache e o alerta vai errar às vezes

---

## 🧹 Dívida técnica conhecida

Nenhuma ainda.

## 💡 Ideias, sem compromisso

- Nutrição (calorias e proteína), que aparece no protótipo inicial.
- Comando de IA dentro do próprio app, além do MCP.
- Temas extras além de claro e escuro.

## 🗑️ Avaliado e descartado

- **XP por série registrada** (protótipo inicial): premia volume e incentiva série a mais.
  Substituído por XP de treino concluído e de registro completo.
- **Microsserviços:** para um usuário só, somam complexidade sem ganho.

## 🔧 Manutenção

### 15/12/2026 — Projeto criado

Repositório criado a partir do `modelo-projeto`, com a documentação-base e o fluxo
`staging` → `main` iguais aos outros projetos.
