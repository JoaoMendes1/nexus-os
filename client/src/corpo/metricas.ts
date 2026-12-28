import type { Sitio, Valores } from './medidas'

// Métricas derivadas das medidas corporais: proporções, estimativa de % de gordura
// (fórmula da Marinha dos EUA) e assimetrias entre os dois lados.

export type Assimetria = {
  nome: string
  direito: number
  esquerdo: number
  diferenca: number
  maior: 'direito' | 'esquerdo'
  sitioMenor: Sitio
}

export type MetricasCorpo = {
  vTaper: { valor: number; faixa: string } | null
  cinturaQuadril: number | null
  gordura: { percentual: number; usouCintura: boolean } | null
  faltamGordura: ('altura' | 'pescoco' | 'abdomen')[]
  assimetrias: Assimetria[]
}

const PARES: { nome: string; dir: Sitio; esq: Sitio }[] = [
  { nome: 'Braços', dir: 'braco_d', esq: 'braco_e' },
  { nome: 'Antebraços', dir: 'antebraco_d', esq: 'antebraco_e' },
  { nome: 'Coxas', dir: 'coxa_d', esq: 'coxa_e' },
  { nome: 'Panturrilhas', dir: 'panturrilha_d', esq: 'panturrilha_e' },
]

const arred = (n: number, casas = 2) => Math.round(n * 10 ** casas) / 10 ** casas

export function calcularMetricas(v: Valores): MetricasCorpo {
  const vTaper =
    v.ombros && v.cintura
      ? (() => {
          const valor = arred(v.ombros / v.cintura, 2)
          const faixa = valor >= 1.45 ? 'Atlético' : valor >= 1.3 ? 'Equilibrado' : 'Em construção'
          return { valor, faixa }
        })()
      : null

  const cinturaQuadril = v.cintura && v.quadril ? arred(v.cintura / v.quadril, 2) : null

  const tronco = v.abdomen ?? v.cintura
  const faltamGordura: ('altura' | 'pescoco' | 'abdomen')[] = []
  if (!v.altura) faltamGordura.push('altura')
  if (!v.pescoco) faltamGordura.push('pescoco')
  if (!tronco) faltamGordura.push('abdomen')

  let gordura: MetricasCorpo['gordura'] = null
  if (v.altura && v.pescoco && tronco && tronco > v.pescoco + 2) {
    // Fórmula da Marinha dos EUA (em cm): estimativa por perímetros, não exame clínico.
    const denom = 1.0324 - 0.19077 * Math.log10(tronco - v.pescoco) + 0.15456 * Math.log10(v.altura)
    if (denom > 0) {
      const pct = 495 / denom - 450
      if (Number.isFinite(pct) && pct >= 3 && pct <= 55) {
        gordura = { percentual: arred(pct, 1), usouCintura: v.abdomen === undefined }
      }
    }
  }

  const assimetrias: Assimetria[] = []
  for (const p of PARES) {
    const d = v[p.dir]
    const e = v[p.esq]
    if (d === undefined || e === undefined) continue
    const diferenca = arred(Math.abs(d - e), 1)
    if (diferenca < 1) continue
    assimetrias.push({
      nome: p.nome,
      direito: d,
      esquerdo: e,
      diferenca,
      maior: d > e ? 'direito' : 'esquerdo',
      sitioMenor: d > e ? p.esq : p.dir,
    })
  }

  return { vTaper, cinturaQuadril, gordura, faltamGordura, assimetrias }
}
