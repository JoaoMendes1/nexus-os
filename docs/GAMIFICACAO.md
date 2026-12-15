# 🎮 GAMIFICACAO.md — Overworld

> Como evento vira XP. Os valores abaixo são o ponto de partida e ficam em configuração, não
> no código.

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
| Sequência semanal cumprida | 150 | Meta de dias definida pelo usuário, não fixa |
