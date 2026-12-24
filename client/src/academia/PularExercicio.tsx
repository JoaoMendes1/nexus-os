import { useState, type FormEvent } from 'react'
import { botao, campo } from '../components/ui/classes'
import { Painel } from '../components/ui/Painel'

// Os motivos mais comuns resolvem em um toque: quem pula costuma estar com pressa.
const MOTIVOS = ['A academia vai fechar', 'Sem tempo', 'Aparelho ocupado', 'Dor ou desconforto', 'Cansaço']

export function PularExercicio({
  nome,
  temSerie,
  aoPular,
  aoFechar,
}: {
  nome: string
  temSerie: boolean
  aoPular: (motivo: string) => void
  aoFechar: () => void
}) {
  const [outro, setOutro] = useState<string | null>(null)

  function enviar(e: FormEvent) {
    e.preventDefault()
    if (outro?.trim()) aoPular(outro.trim())
  }

  return (
    <Painel titulo={`Pular ${nome}`} aoFechar={aoFechar}>
      <p className="text-sm text-text-muted">
        Por quê? {temSerie ? 'As séries que você já fez ficam salvas.' : 'O motivo fica no histórico deste treino.'}
      </p>
      <div className="flex min-h-0 flex-col gap-2 overflow-y-auto">
        {MOTIVOS.map((m) => (
          <button
            key={m}
            type="button"
            onClick={() => aoPular(m)}
            className="rounded-xl border border-border bg-surface-2 px-4 py-3 text-left font-semibold active:scale-[0.98]"
          >
            {m}
          </button>
        ))}
        {outro === null ? (
          <button
            type="button"
            onClick={() => setOutro('')}
            className="rounded-xl border border-dashed border-border px-4 py-3 text-left font-semibold text-text-muted"
          >
            Outro motivo (escrever)
          </button>
        ) : (
          <form onSubmit={enviar} className="flex flex-col gap-2">
            <input
              className={campo}
              value={outro}
              onChange={(e) => setOutro(e.target.value)}
              aria-label="Motivo"
              placeholder="Escreva o motivo"
              maxLength={200}
              autoFocus
            />
            <button type="submit" className={botao} disabled={!outro.trim()}>
              Pular exercício
            </button>
          </form>
        )}
      </div>
    </Painel>
  )
}
