import { ArrowRight, CircleCheck } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'
import { resumirSerie } from '../academia/formato'
import type { Exercicio } from '../academia/tipos'
import { Cartao } from '../components/ui/Cartao'
import { correcaoDoPlato } from './enderecos'
import type { Analise, Plato } from './tipos'

type Aviso = { chave: string; titulo: string; fato: string; fazer?: string; para: string; rotulo: string; soVer?: boolean }

const VISIVEIS = 2

// Os avisos da semana, cada um com o que aconteceu, o que fazer e o caminho até o lugar certo.
// Só os primeiros aparecem: uma lista longa de problemas ninguém resolve.
export function ValeAjustar({ dados, exercicios }: { dados: Analise; exercicios: Exercicio[] }) {
  const [todos, setTodos] = useState(false)
  const avisos: Aviso[] = [
    ...dados.platos.map((p) => ({
      chave: `parado-${p.exercicio_id}`,
      titulo: `${p.exercicio} ${p.caiu ? 'está caindo' : 'parou de evoluir'}`,
      fato: fatoDoPlato(p, exercicios.find((e) => e.id === p.exercicio_id)),
      fazer: p.causa === 'sobra_forca' && !p.a_fazer ? `${p.sugestao} O app lembra você no próximo treino.` : p.sugestao,
      ...correcaoDoPlato(p),
    })),
    ...(dados.excessos ?? []).map((e) => ({
      chave: `excesso-${e.musculo}`,
      titulo: `Séries demais de ${e.musculo}`,
      fato: e.texto,
      ...(e.na_semana ? { para: '/treino', rotulo: 'Ver o treino de hoje' } : { para: '/planos', rotulo: 'Ver no plano' }),
    })),
  ]

  return (
    <Cartao>
      <h2 className="font-display text-lg font-bold">Vale ajustar</h2>
      {avisos.length === 0 ? (
        <p className="mt-2 flex items-center gap-2 text-sm text-text-muted">
          <CircleCheck aria-hidden="true" className="size-4 shrink-0 text-riqueza" />
          Nada por enquanto. Siga o plano.
        </p>
      ) : (
        <ul className="divide-y divide-border">
          {(todos ? avisos : avisos.slice(0, VISIVEIS)).map((a) => (
            <li key={a.chave} className="flex flex-col gap-1 py-4 last:pb-0">
              <h3 className="font-semibold">{a.titulo}</h3>
              <p className="text-sm text-text-muted">{a.fato}</p>
              {a.fazer && <p className="text-sm">{a.fazer}</p>}
              <Link
                to={a.para}
                aria-label={`${a.rotulo}: ${a.titulo}`}
                className={`mt-2 flex items-center justify-center gap-2 rounded-xl border px-4 py-2.5 font-semibold sm:self-start ${
                  a.soVer ? 'border-border bg-surface-2' : 'border-xp bg-xp text-bg'
                }`}
              >
                {a.rotulo}
                <ArrowRight aria-hidden="true" className="size-4" />
              </Link>
            </li>
          ))}
        </ul>
      )}
      {!todos && avisos.length > VISIVEIS && (
        <button type="button" onClick={() => setTodos(true)} className="mt-3 text-sm font-semibold text-text-muted underline">
          Ver mais {avisos.length - VISIVEIS}
        </button>
      )}
    </Cartao>
  )
}

function fatoDoPlato(p: Plato, ex?: Exercicio): string {
  if (!ex) return `Sem melhora nos últimos ${p.sessoes} treinos.`
  const [de, para] = [resumirSerie(p.de, ex), resumirSerie(p.para, ex)]
  return p.caiu ? `Em ${p.sessoes} treinos, foi de ${de} para ${para}.` : `Há ${p.sessoes} treinos não passa de ${de}.`
}
