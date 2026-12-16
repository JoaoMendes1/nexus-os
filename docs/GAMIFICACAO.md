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
- **Histórico importado não rende XP.** O passado entra como dado; o XP conta o que acontece
  daqui para frente.
- **Dois níveis:** um geral e um por atributo (Força, Disciplina, Riqueza, Mente, Aventura).
- **Conquistas ficam visíveis mesmo bloqueadas,** para dar objetivo.

## Academia

| Evento | XP | Observação |
|---|---|---|
| Treino concluído | 100 | Só conta um por dia, para não premiar volume |
| Treino registrado série por série | +20 | Premia o registro exato |
| Recorde pessoal batido | 50 | Maior carga com as mesmas reps, ou mais reps com a mesma carga |
| Sequência semanal cumprida | 150 | Meta de dias definida pelo usuário, não fixa (ainda não implementado) |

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
- **Importação não grava evento,** então não rende XP.
- Tudo vai para a Força por enquanto. Os outros atributos aparecem na tela como "em breve".

## Níveis

- Todo mundo começa no nível 1.
- Passar do nível N para o N+1 custa `base + incremento × (N − 1)`: 300, 400, 500...
- O nível geral soma o XP de todos os atributos; cada atributo tem o seu nível com a mesma
  curva.
