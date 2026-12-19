# 🎮 GAMIFICACAO.md — NexusOS

> Como evento vira XP. Os valores abaixo ficam em `internal/xp/regras.json`, não no código:
> mudar lá muda o XP que vier depois; o que já foi creditado fica.

## Fluxo

1. O módulo grava um evento: `workout.set_logged`, `workout.session_finished`, `task.done`.
2. O motor aplica as regras: quanto XP, em qual atributo, se desbloqueia conquista.
3. O resultado vai para o `xp_ledger`, e o nível é calculado a partir dele.

## Princípios

- **XP premia constância e registro, não volume.** Treinar demais ou gastar dinheiro nunca
  rende XP. Economizar e cumprir metas rendem.
- **Todo treino feito e registrado rende XP, inclusive o importado** (mudou em 17/12/2026, a
  pedido do João): o histórico importado conta com as mesmas regras, no dia em que foi feito.
  O app é de uma pessoa só, e o histórico é o treino dela.
- **Dois níveis:** um geral e um por atributo (Força, Disciplina, Riqueza, Mente, Aventura).
- **Conquistas ficam visíveis mesmo bloqueadas,** para dar objetivo.

## Academia

| Evento | XP | Observação |
|---|---|---|
| Treino concluído | 100 | Só conta um por dia, para não premiar volume |
| Treino registrado série por série | +20 | Premia o registro exato |
| Recorde pessoal batido | 50 | Maior carga com as mesmas reps, ou mais reps com a mesma carga |
| Meta da semana cumprida | 150 | Meta de dias definida pelo usuário (padrão 4). Vai para Disciplina |
| Missão da semana cumprida | 60 a 80 | 3 por semana. Vai para Disciplina |
| Atividade fora do plano | 20 | Cardio, exercícios avulsos (abdominal), alongamento... Só a 1ª do dia rende, mesmo em dia com treino. Vai para Força |

## Como está implementado (academia)

- **Um evento por treino concluído:** `workout.session_finished`, com chave `sessao:<id>`.
  A tabela `events` tem `UNIQUE (user_id, type, source_key)`, então concluir duas vezes o
  mesmo treino não credita duas vezes.
- **Um treino por dia rende XP:** o dia é o do fuso `America/Sao_Paulo`. O segundo treino
  do dia grava o evento, mas não credita nada.
- **Registro exato (+20):** toda série tem reps e, quando o exercício é medido em kg, carga.
- **Recorde pessoal (+50 cada, até 3 por treino):** comparado com todas as séries anteriores
  do mesmo exercício, inclusive as importadas.
  - Mais carga com as mesmas reps, ou mais reps com a mesma carga.
  - A primeira vez que o exercício aparece não é recorde (não há com o que comparar).
  - No máximo um recorde por exercício por treino (o de maior carga).
  - Exercício de peso corporal compara só reps.
- **Importação conta como registro feito depois:** cada sessão nova passa pelo motor, em ordem
  de data. Na subida do servidor, sessões concluídas sem evento (importadas antes desta
  regra) passam também, então ninguém precisa importar de novo.
- **"Anterior" é pela data do treino:** recorde e "melhorou" comparam só com treinos que
  aconteceram antes, mesmo que tenham sido registrados depois.
- **Atividade fora do plano (+20, uma por dia):** evento `activity.logged` com chave
  `dia:AAAA-MM-DD`, então a segunda atividade do mesmo dia não gera evento nem XP. Não entra
  na meta de dias nem nas missões (que contam musculação). Apagar a atividade não tira o XP.
  Atividades registradas antes desta regra (até 17/12/2026) ficaram sem XP.
- **Segundo treino do mesmo dia conta como a atividade extra:** exercícios avulsos (abdominal
  de manhã no dia do Pull B, registrados com séries e reps) e qualquer outro treino depois do
  primeiro não rendem o XP de treino de novo, mas geram o `activity.logged` do dia (+20, se
  ainda não houve atividade naquele dia).
- Treino vai para a Força; meta e missões da semana, para a Disciplina (constância).

## Patente

Leitura do nível geral em faixas (`regras.json`, `patentes`), como o rank F → SS do AniDeck.
Não é uma moeda à parte e não tem cálculo próprio.

| Rank | Título | Nível |
|---|---|---|
| F | Iniciante | 1 |
| E | Aprendiz | 5 |
| D | Dedicado | 10 |
| C | Veterano | 15 |
| B | Atleta | 20 |
| A | Elite | 28 |
| S | Mestre | 36 |
| SS | Lenda | 45 |

## Semana: meta, missões e liga

A semana vai de segunda a domingo, no fuso das regras. Tudo compara o usuário com ele mesmo:
o app tem um usuário só, então "ranking" é contra as próprias semanas.

- **Meta de dias:** escolhida em Ajustes (1 a 7, padrão 4). Vale a partir da semana em que
  foi escolhida; as semanas passadas mantêm a meta delas (`weekly_goals`). Conta dia com
  treino que teve ao menos uma série; cardio não entra (é descanso ativo).
- **Missões:** 3 por semana, sorteadas do catálogo (`regras.json`, `missoes`). O sorteio é
  fixo para cada semana, não repete as missões da semana anterior e não põe duas do mesmo
  tipo juntas. Premiam qualidade e constância, nunca volume:
  - `treinos_exatos`: treinos com carga e reps em todas as séries.
  - `recordes`: recordes pessoais na semana.
  - `melhorados`: exercícios com mais carga ou mais reps que na última vez.
  - `grupos_do_plano`: grupos musculares do plano ativo treinados na semana (meta 0 = todos).
  - `treinos_completos`: treinos do plano com todas as séries previstas.
  Não há missão diária: ela empurraria a treinar todo dia, contra o descanso que a
  recomendação respeita.
- **Liga pessoal:** Bronze, Prata, Ouro, Platina e Diamante. Cada semana fechada: bateu a
  meta, sobe; ficou 2 dias ou mais abaixo dela, desce; perto, fica. Começa no Bronze na
  semana do primeiro treino, e essa semana de estreia só conta se subir. A divisão não é
  guardada: sai das semanas fechadas.
- Meta e missão creditadas ficam, mesmo que um treino da semana seja apagado depois.

## Níveis

- Todo mundo começa no nível 1.
- Passar do nível N para o N+1 custa `base + incremento × (N − 1)`: 300, 400, 500...
- O nível geral soma o XP de todos os atributos; cada atributo tem o seu nível com a mesma
  curva.

## Conquistas da academia

Marcos permanentes configurados em `internal/xp/regras.json` (`conquistas`) e calculados
diretamente dos eventos já gravados (treinos concluídos, registros exatos, treinos do plano
completos, recordes pessoais, metas semanais, missões cumpridas e nível).

- Não rendem XP extra: servem para mostrar a trajetória de constância e qualidade de registro.
- Aparecem todas na tela inicial (desbloqueadas e em progresso com barra até a meta).
- Nenhuma conquista premia volume de um único dia.
