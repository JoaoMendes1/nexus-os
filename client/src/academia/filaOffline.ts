import type { ValoresSerie } from './tipos'

// Fila local de séries gravadas quando o celular perde o sinal dentro da academia.
// Ao voltar a conexão, as séries são reenviadas na ordem exata em que foram registradas.
const CHAVE = 'nexus.filaSeriesOffline.v1'

export type SerieNaFila = {
  id: string
  sessao: number
  item: number
  valores: ValoresSerie
  criadaEm: number
}

export function lerFilaOffline(): SerieNaFila[] {
  try {
    const bruto = localStorage.getItem(CHAVE)
    if (!bruto) return []
    const lista = JSON.parse(bruto)
    return Array.isArray(lista) ? (lista as SerieNaFila[]) : []
  } catch {
    return []
  }
}

export function salvarFilaOffline(lista: SerieNaFila[]) {
  try {
    if (lista.length === 0) localStorage.removeItem(CHAVE)
    else localStorage.setItem(CHAVE, JSON.stringify(lista))
  } catch {
    // armazenamento indisponível
  }
}

export function enfileirarSerieOffline(sessao: number, item: number, valores: ValoresSerie): SerieNaFila[] {
  const nova: SerieNaFila = {
    id: `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
    sessao,
    item,
    valores,
    criadaEm: Date.now(),
  }
  const atual = [...lerFilaOffline(), nova]
  salvarFilaOffline(atual)
  return atual
}

// Erro de rede (offline/sem sinal) é TypeError no fetch ou navegador marcando offline.
export function ehErroDeRede(err: unknown): boolean {
  if (typeof navigator !== 'undefined' && navigator.onLine === false) return true
  return err instanceof TypeError
}
