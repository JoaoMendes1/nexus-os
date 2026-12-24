import { Sparkles } from 'lucide-react'
import { useState } from 'react'
import { chip } from './ComoEstou'
import type { Treinador } from './tipos'

const OPCOES = [2, 3, 4, 5, 6]

// Quantos treinos cabem nesta semana. Com poucos dias, o servidor monta treinos com os exercícios
// do plano; aqui só se escolhe o número, ou se aceita a sugestão.
export function TreinosDaSemana({ semana, ocupado, aoEscolher }: { semana: Treinador['semana']; ocupado: boolean; aoEscolher: (dias: number) => Promise<boolean> }) {
  const [aberto, setAberto] = useState(false)
  const escolher = async (dias: number) => {
    if (await aoEscolher(dias)) setAberto(false)
  }
  return (
    <div className="mt-3 text-sm">
      {semana.sugestao && !aberto && (
        <div className="mb-2 rounded-xl border border-xp/40 px-3 py-2.5">
          <p className="flex items-start gap-2">
            <Sparkles aria-hidden="true" className="mt-0.5 size-4 shrink-0 text-xp" />
            <span>{semana.sugestao.porque}</span>
          </p>
          <button type="button" className={`${chip} mt-2`} disabled={ocupado} onClick={() => void escolher(semana.sugestao?.dias ?? 0)}>
            Montar semana de {semana.sugestao.dias} treinos
          </button>
        </div>
      )}
      <button type="button" aria-expanded={aberto} className="py-1 font-semibold text-xp" onClick={() => setAberto((v) => !v)}>
        {semana.escolhidos > 0 ? `Nesta semana: ${semana.escolhidos} ${semana.escolhidos === 1 ? 'treino' : 'treinos'}. Mudar` : 'Mudar o número de treinos desta semana'}
      </button>
      {aberto && (
        <div className="mt-2">
          <div role="group" aria-label="Treinos nesta semana" className="flex flex-wrap gap-2">
            {OPCOES.map((n) => (
              <button
                key={n}
                type="button"
                aria-pressed={semana.meta === n}
                aria-label={`${n} treinos`}
                className={`numero size-11 rounded-full border font-semibold ${semana.meta === n ? 'border-xp text-xp' : 'border-border bg-surface-2'}`}
                disabled={ocupado}
                onClick={() => void escolher(n)}
              >
                {n}
              </button>
            ))}
            {semana.escolhidos > 0 && (
              <button type="button" className={chip} disabled={ocupado} onClick={() => void escolher(0)}>
                Voltar ao plano
              </button>
            )}
          </div>
          <p className="mt-2 text-text-muted">Vale só até domingo. Com poucos dias, junto os exercícios do seu plano para nenhum músculo ficar de fora. A meta da liga não muda.</p>
        </div>
      )}
    </div>
  )
}
