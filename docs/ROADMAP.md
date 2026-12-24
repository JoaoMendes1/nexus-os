# 🗺️ Roadmap do NexusOS

Este documento mapeia a evolução do projeto: o que já está de pé, o que está em andamento
e o que vem depois.

> **Decisão de arquitetura não mora aqui.** Escopo é o que vai ser feito; o porquê vai
> para o [`DECISIONS.md`](DECISIONS.md).

> **Um módulo por vez.** Cada fase começa quando a anterior está em uso diário, não numa
> data fixa. Um app com "a vida toda" é onde projetos pessoais morrem.

## 📍 Status (22/12/2026)

| Fase | Status |
|---|---|
| 0 · Planejamento: protótipo e documentação | ✅ Concluída |
| 1 · MVP: academia, XP, IA gratuita e MCP | 🚀 Em andamento (em produção em `nexus.joaomendes.dev.br`) |
| 2 · Tarefas e hábitos | 🕐 Planejada |
| 3 · Finanças | 🕐 Planejada |
| 4 · Hobbies, estudos e código | 🕐 Planejada |
| 5 · Viagens | 🕐 Planejada |

---

## 🎯 Onde está o MVP

O MVP é a Fase 1. **Está pronto quando o dono treinar uma semana inteira registrando tudo
pelo app, sem anotar em outro lugar.**

---

## 🧭 Fase 0: Planejamento (✅ Concluída)

- [x] Protótipo navegável das telas principais
- [x] Documentação-base criada a partir do `modelo-projeto`
- [x] Decisões de stack registradas no `DECISIONS.md`
- [x] Domínio definitivo decidido: `nexus.joaomendes.dev.br` (as passkeys ficam presas a ele)

## 🏗️ Fase 1: MVP, academia + XP + IA + MCP (🚀 Em andamento)

Base:

- [x] Esqueleto: servidor Go com `/health`, PostgreSQL no compose local, migrations (#1)
- [x] Frontend: tokens, temas claro e escuro, layout por tamanho de tela, manifest do PWA (#2)
- [x] Service worker (uso offline) e fila local de séries com sincronização automática ao reconectar (#51)
- [x] Login com passkeys, sessões curtas e revogáveis (#3)
- [x] Reserva para quando as passkeys se perderem (códigos de recuperação) (#6)

Academia:

- [x] Cadastro e edição de exercícios com grupo muscular, músculos secundários, equipamento, incremento, regulagem, instruções e vídeo (#17)
- [x] Planos de treino (PPL A/B) com séries, faixa de reps e carga alvo por exercício (#10)
- [x] Criar plano do zero, renomear/apagar planos e treinos, distribuição de séries por ciclo e arrastar e soltar no desktop (#17)
- [x] Sessão ao vivo: cada série com carga e reps, séries de aquecimento isoladas da progressão/recordes/volume, chips clicáveis no celular, calculadora de anilhas, Screen Wake Lock e troca priorizando mesmo grupo (#4, #51)
- [x] Timer de descanso com alerta sonoro (Web Audio API) e botão de silenciar (#4, #51)
- [x] "Última vez": as séries do mesmo exercício no treino anterior, compacto/colapsável no celular (#4, #51)
- [x] Histórico e gráfico por exercício (Maior peso, 1RM estimado e Volume) com filtros de período e recordes (#8, #52)
- [x] Painel de análise geral: volume semanal por grupo vs plano, detector de platôs com RIR e mapa anual de 52 semanas (#52)
- [x] Sugestão de carga por progressão dupla, desligável por exercício do plano (#9)
- [x] Próximo treino pela sequência, não pelo dia da semana (#4)
- [x] Registrar treino já feito de uma vez, pela tela ou pelo Claude (#15)
- [x] Agenda do mês: feito, faltou, descanso (marcado, automático após ciclo e folga da semana: 7 dias menos a meta) e previsto pela recomendação do dia (#21, #50)
- [x] Cardio (bicicleta, corrida...) com tipo e duração, na agenda como atividade e pelo MCP `registrar_cardio` (#23)
- [x] Histórico e agenda pelo Claude: ferramentas `historico` (período) e `agenda` (mês) no MCP (#28)
- [x] Editar treino já registrado (séries, peso, reps, exercícios, dia), pela Agenda e pelo MCP `corrigir_treino` (#31)
- [x] Pelo Claude, tudo o que o app faz: editar o plano, cadastrar exercício, concluir e descartar treino, corrigir série, marcar descanso, XP e meta (#38)
- [x] Pular exercício com motivo e juntar dois cadastros do mesmo aparelho, no app e no MCP (#63)
- [x] Observação por exercício no treino ao vivo, que volta como lembrete e aparece na Agenda; no MCP, `anotar_observacao` (#76)
- [x] Referência visual em 3 camadas por exercício: mapa muscular SVG, vídeo sob demanda + assistente de IA e foto própria do aparelho em disco (#17)
- [x] Treino do dia recomendado pelo histórico (grupo parado há mais tempo, recuperação, prioridades), com o porquê na tela e no MCP (#14)
- [x] Medidas do corpo num humanoide 3D animado: 14 contornos, peso e altura, linha do tempo e formulário guiado; pelo Claude, `medidas_corpo` e `registrar_medidas` (#57)
- [x] Treinador ativo no Início: percebe as faltas, pergunta o motivo e reage (descanso, dor com grupo em pausa), plano da semana até a meta com folgas, feriados nacionais e versão curta do treino (#55)
- [x] Treino incompleto: lista o que faltou, repõe só o que a semana não cobre (até 1 exercício por treino) e diz o porquê (#67)
- [x] Corpo do dia: futebol, corrida, vôlei e outros esportes (tempo e esforço), sono, disposição, dor e lesão mudam o treino do dia seguinte (normal, leve ou descanso); esporte marcado poupa os músculos na véspera; lesão volta aos poucos (#73)
- [x] Semana adaptada: a pessoa diz quantos treinos cabem na semana e, com 4 ou menos, o app monta treinos com os exercícios do plano (corpo todo, ou superior e inferior); a previsão da agenda folga quando a meta fecha (#75)
- [x] Excesso por músculo: o app tira do treino de hoje o exercício que passa do ponto, diz por quê e devolve em um toque; avisa também no Plano e na análise da semana (#79)
- [x] Progresso mostra as repetições: mesmo peso com mais repetições conta como evolução no gráfico, no detalhe e na lista (#81)
- [x] Evolução geral de todos os exercícios em %, e uma linha só por exercício juntando peso e repetições, no lugar das barras (#83)
- [x] Trocas aprovadas: até 3 substitutos com o motivo ao trocar um exercício que depende de aparelho, banco ou polia (#85)
- [x] Análise geral clara: cada aviso diz o que aconteceu, o que fazer e abre no lugar da correção (treino aberto, treino já feito ou plano); o treino aberto entra na conta das séries (#87)
- [x] Tela depois do treino: resultado do dia, próximo treino com a data da Agenda e só o que precisa voltar (#89)
- [x] Recomendação pelo foco do treino: exercício principal parado, descanso de anteontem e motivo em uma linha (#91)
- [x] Aviso diário no celular (Web Push), com hora escolhida em Ajustes (#55)
- [x] Importação do plano e do histórico do piloto, a partir de um arquivo fora do
      repositório (#5)

Gamificação e IA:

- [x] Motor de eventos e XP, níveis geral e por atributo, recorde pessoal (#7)
- [x] Treinos importados rendem XP (#32)
- [x] Patente F → SS, missões da semana e liga pessoal com meta de dias (#33)
- [x] Conquistas da academia (marcos permanentes de constância e registro) (#52)
- [x] Servidor MCP: 35 ferramentas (incluindo `analise_semanal` e `buscar_memoria_treino`), 3 MCP Resources (`nexus://plano/ativo`, `nexus://analise/semana`, `nexus://memoria/notas`) e 2 MCP Prompts (`revisar-semana`, `analisar-plato`) (#12, #53)
- [x] MCP no app do Claude (celular, claude.ai): login OAuth no NexusOS (#16)
- [x] Assistente de comando por voz e texto (cascata gratuita Groq → OpenRouter → Gemini + fallback local), RAG híbrido sobre notas de treino (RRF), revisão semanal em cache e suíte de AI Evals (#53)

Publicação:

- [x] Serviço e banco no compose do `infra`, no ar em `nexus.joaomendes.dev.br`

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
- Corpo 3D feminino: o script já lê o mesmo acervo; falta gerar o segundo modelo e a escolha em Ajustes.
- Temas extras além de claro e escuro.

## 🗑️ Avaliado e descartado

- **XP por série registrada** (protótipo inicial): premia volume e incentiva série a mais.
  Substituído por XP de treino concluído e de registro completo.
- **Microsserviços:** para um usuário só, somam complexidade sem ganho.

## 🔧 Manutenção

### 15/12/2026 — Projeto criado

Repositório criado a partir do `modelo-projeto`, com a documentação-base e o fluxo
`staging` → `main` iguais aos outros projetos.
