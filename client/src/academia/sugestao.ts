import type { ExercicioDaSessao } from './tipos'

export type Sugestao = { cargaKg: number | null; reps: number | null }

// Sugestão para a próxima série: repete a última série válida feita hoje (ignora
// aquecimento); sem nenhuma, a carga da progressão dupla (quando ela manda subir sem saber o
// próximo peso do aparelho, a da última vez), a do plano ou a da primeira série da última
// vez, nessa ordem. As reps só se repetem dentro do mesmo treino.
export function sugerir(item: ExercicioDaSessao): Sugestao {
  const ultima = [...item.series].reverse().find((s) => !s.aquecimento)
  if (ultima) return { cargaKg: ultima.carga_kg, reps: ultima.reps }
  const carga = item.progressao?.carga_kg ?? item.progressao?.carga_anterior_kg ?? item.alvo?.carga_kg ?? item.ultima_vez?.series[0]?.carga_kg ?? null
  return { cargaKg: carga, reps: null }
}

// O peso mostrado é só o número do plano: nenhuma série válida foi feita hoje e não há
// progressão calculada em cima do histórico.
export function pesoEhMetaDoPlano(item: ExercicioDaSessao): boolean {
  return !item.series.some((s) => !s.aquecimento) && !item.progressao && item.alvo?.carga_kg != null
}

// O exercício nunca teve peso anotado num treino anterior.
export function semPesoNoHistorico(item: ExercicioDaSessao): boolean {
  return item.exercicio.unidade_carga === 'kg' && !item.ultima_vez?.series.some((s) => s.carga_kg !== null && !s.aquecimento)
}
