import type { ReactNode } from 'react'
import { formatarCarga, formatarMeta, resumirSerie } from './formato'
import type { ItemDoDia } from './tipos'

// Um exercício do treino que ainda não começou: a meta e o peso.
export function LinhaDoExercicio({ numero, item }: { numero: number; item: ItemDoDia }) {
  const { exercicio: ex, alvo, progressao: p, ultima_vez: u } = item
  const meta = formatarMeta(alvo, ex)
  let carga: ReactNode = formatarCarga(p?.carga_kg ?? alvo.carga_kg, ex)
  if (p?.acao === 'subir' && p.carga_kg === null) {
    carga = (
      <>
        {formatarCarga(p.carga_anterior_kg, ex)} ·{' '}
        <span className="font-semibold text-riqueza">pode subir o peso</span> (chegou ao máximo da última vez)
      </>
    )
  } else if (p?.acao === 'subir' && u) {
    carga = (
      <>
        <span className="font-semibold text-riqueza">suba para {formatarCarga(p.carga_kg, ex)}</span>
        {' '}(da última vez: {u.series.map((s) => resumirSerie(s, ex)).join(', ')})
      </>
    )
  }
  return (
    <li className="flex break-inside-avoid gap-3 border-t border-border py-2.5">
      <span className="numero w-5 shrink-0 font-display font-semibold text-text-muted">{numero}</span>
      <span className="min-w-0">
        <span className="block font-semibold">{ex.nome}</span>
        <span className="block text-sm text-text-muted">
          {meta}
          {carga && <> · {carga}</>}
        </span>
        {item.segurar_carga && <span className="block text-sm font-semibold text-xp">Voltando aos poucos: menos séries, mesmo peso</span>}
        {item.repor && <span className="block text-sm font-semibold text-xp">Faltou no {item.repor.treino}</span>}
      </span>
    </li>
  )
}
