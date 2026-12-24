import { CalendarDays, Plus } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'
import { Cartao } from '../components/ui/Cartao'
import { botaoSecundario } from '../components/ui/classes'
import { duracaoEstimada, quando, tituloDoTreino } from './formato'
import { LinhaDoExercicio } from './LinhaDoExercicio'
import type { Recomendacao, TreinoDoPlano } from './tipos'

// Hoje já teve treino: mostra o próximo e o dia dele, sem botão de começar em destaque. Quem
// quiser treinar outra vez ainda consegue, mas a tela não sugere isso.
export function ProximoTreino({
  rec,
  treinos,
  ocupado,
  aoComecar,
}: {
  rec: Recomendacao
  treinos: TreinoDoPlano[]
  ocupado: boolean
  aoComecar: (treinoId: number | null) => void
}) {
  const [deNovo, setDeNovo] = useState(false)
  const montado = rec.treino.id === 0
  const exercicios = rec.exercicios.filter((e) => !e.tirar)
  const n = exercicios.length
  const dia = rec.data ? quando(rec.data) : 'próximo dia'
  const aviso = rec.prontidao && rec.prontidao.nivel !== 'normal' ? rec.prontidao : null
  return (
    <Cartao titulo="Próximo treino">
      <p className="font-semibold text-xp first-letter:uppercase">{dia}</p>
      <p className="font-display text-2xl font-bold tracking-wide">{tituloDoTreino(montado ? [] : rec.grupos, rec.treino.nome)}</p>
      <p className="text-sm text-text-muted">
        {montado ? 'Treino desta semana' : rec.treino.nome} · {n === 1 ? '1 exercício' : `${n} exercícios`} · {duracaoEstimada(exercicios.map((e) => e.alvo))}
      </p>
      <p className="mt-3 text-sm">
        {aviso ? (
          <>
            <strong>{aviso.titulo}.</strong> {aviso.porque}
          </>
        ) : (
          rec.motivo
        )}
      </p>

      <details className="mt-3 border-t border-border">
        <summary className="flex cursor-pointer items-center justify-between gap-2 py-3 text-sm font-semibold">
          Ver os exercícios
        </summary>
        <ol>
          {exercicios.map((e, i) => (
            <LinhaDoExercicio key={`${e.exercicio.id}-${i}`} numero={i + 1} item={e} />
          ))}
        </ol>
      </details>

      <div className="flex flex-wrap items-center justify-between gap-x-4 border-t border-border pt-2 text-sm">
        <Link to="/agenda" className="inline-flex items-center gap-1.5 py-2 font-semibold text-xp">
          <CalendarDays aria-hidden="true" className="size-4" />
          Ver a agenda
        </Link>
        <button type="button" aria-expanded={deNovo} className="py-2 text-text-muted hover:text-text" onClick={() => setDeNovo((v) => !v)}>
          Treinar de novo hoje
        </button>
      </div>
      {deNovo && (
        <div className="mt-2 flex flex-wrap gap-2">
          {montado && (
            <button type="button" className={botaoSecundario} disabled={ocupado} onClick={() => aoComecar(rec.treino.id)}>
              {rec.treino.nome}
            </button>
          )}
          {treinos.map((t) => (
            <button key={t.id} type="button" className={botaoSecundario} disabled={ocupado} onClick={() => aoComecar(t.id)}>
              {t.nome}
            </button>
          ))}
          <button type="button" className={botaoSecundario} disabled={ocupado} onClick={() => aoComecar(null)}>
            <Plus aria-hidden="true" className="size-5" />
            Treino livre
          </button>
          <Link to="/treino/registrar" className={botaoSecundario}>
            Já fiz, só anotar
          </Link>
        </div>
      )}
    </Cartao>
  )
}
