import { Trophy } from 'lucide-react'
import type { ReactNode } from 'react'
import { CheckDesenhado } from '../components/movimento/BotaoAcao'
import { NumeroAnimado } from '../components/movimento/NumeroAnimado'
import { nomeDoMotivo } from '../xp/tipos'
import { formatarDuracao, formatarNumero, tituloDoTreino } from './formato'
import type { Estado, TreinoDeHoje } from './tipos'

// O resultado do treino de hoje. `concluido` só existe logo depois de terminar; `feito` vem
// sempre que o app abre. Treino que passou da meia-noite só tem o primeiro.
export function ResultadoDoTreino({ feito, concluido }: { feito: TreinoDeHoje | null; concluido: Estado['concluido'] }) {
  const creditos = feito?.creditos ?? concluido?.creditos ?? []
  const recordes = feito?.recordes ?? concluido?.recordes ?? []
  const xp = creditos.reduce((s, c) => s + c.xp, 0)
  const semXP = concluido !== undefined && concluido.creditos.length === 0
  const titulo = feito && feito.treinos.length > 0 ? `${tituloDoTreino(feito.grupos, feito.treinos[0])} feito` : 'Treino concluído'
  return (
    <section
      role={concluido ? 'status' : undefined}
      aria-label="Treino concluído"
      className="rounded-2xl border border-xp bg-surface p-5"
    >
      <div className="flex items-center gap-3">
        <span aria-hidden="true" className="flex size-10 shrink-0 items-center justify-center rounded-xl bg-riqueza text-bg">
          <CheckDesenhado className="size-5" />
        </span>
        <div className="min-w-0">
          <p className="font-display text-2xl leading-tight font-bold tracking-wide">{titulo}</p>
          {feito && feito.treinos.length > 0 && <p className="text-sm text-text-muted">{feito.treinos.join(' e ')} · hoje</p>}
        </div>
      </div>

      <dl className="mt-4 flex gap-2">
        {feito?.minutos != null && <Numero rotulo="de treino">{formatarDuracao(feito.minutos)}</Numero>}
        {feito && <Numero rotulo={feito.series === 1 ? 'série' : 'séries'}>{feito.series}</Numero>}
        {xp > 0 && (
          <Numero rotulo="XP" destaque>
            +<NumeroAnimado valor={xp} />
          </Numero>
        )}
      </dl>
      {semXP && <p className="mt-3 text-sm text-text-muted">Já houve um treino hoje: este fica registrado, sem XP.</p>}

      {recordes.length > 0 && (
        <div className="mt-4">
          <p className="flex items-center gap-2 text-sm font-semibold">
            <Trophy aria-hidden="true" className="size-4 text-xp" />
            {recordes.length === 1 ? '1 recorde pessoal' : `${recordes.length} recordes pessoais`}
          </p>
          <ul className="mt-1 text-sm">
            {recordes.map((r) => (
              <li key={r.exercicio_id} className="flex justify-between gap-3 py-1">
                <span className="min-w-0">{r.exercicio}</span>
                <span className="numero shrink-0 font-semibold">
                  {r.carga_kg !== null ? `${formatarNumero(r.carga_kg)} kg × ${r.reps}` : `${r.reps} reps`}
                </span>
              </li>
            ))}
          </ul>
        </div>
      )}

      {xp > 0 && (
        <details className="mt-3 border-t border-border text-sm text-text-muted">
          <summary className="flex cursor-pointer items-center justify-between gap-2 pt-3">
            De onde veio o XP
          </summary>
          <ul className="mt-2">
            {creditos.map((c, i) => (
              <li key={i} className="flex justify-between gap-3 py-0.5">
                {nomeDoMotivo(c.motivo)} <span className="numero">+{c.xp}</span>
              </li>
            ))}
          </ul>
        </details>
      )}
    </section>
  )
}

function Numero({ rotulo, destaque = false, children }: { rotulo: string; destaque?: boolean; children: ReactNode }) {
  return (
    <div className="flex flex-1 flex-col-reverse rounded-xl bg-surface-2 px-2 py-2.5 text-center">
      <dt className="text-xs text-text-muted">{rotulo}</dt>
      <dd className={`numero font-display text-xl font-bold ${destaque ? 'text-xp' : ''}`}>{children}</dd>
    </div>
  )
}
