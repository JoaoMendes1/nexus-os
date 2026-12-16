import type { ExercicioDaSessao } from './tipos'

export type Sugestao = { cargaKg: number | null; reps: number | null }

// Sugestão para a próxima série: repete a última feita hoje; sem nenhuma, a carga da
// progressão dupla, a do plano ou a da primeira série da última vez, nessa ordem. As reps só
// se repetem dentro do mesmo treino.
export function sugerir(item: ExercicioDaSessao): Sugestao {
  const ultima = item.series.at(-1)
  if (ultima) return { cargaKg: ultima.carga_kg, reps: ultima.reps }
  const carga = item.progressao?.carga_kg ?? item.alvo?.carga_kg ?? item.ultima_vez?.series[0]?.carga_kg ?? null
  return { cargaKg: carga, reps: null }
}
