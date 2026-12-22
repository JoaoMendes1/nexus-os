import { Merge } from 'lucide-react'
import { useState } from 'react'
import { SegurarParaConfirmar } from '../components/movimento/SegurarParaConfirmar'
import { Painel } from '../components/ui/Painel'
import type { Exercicio } from './tipos'

// Dois cadastros do mesmo aparelho viram um. O usuário escolhe só o nome que fica; como não dá
// para desfazer, a confirmação é segurar o botão.
export function JuntarExercicio({
  a,
  b,
  ocupado,
  aoJuntar,
  aoFechar,
}: {
  a: Exercicio
  b: Exercicio
  ocupado: boolean
  aoJuntar: (sai: Exercicio, fica: Exercicio) => void
  aoFechar: () => void
}) {
  const [ficaId, setFicaId] = useState(a.id)
  const [fica, sai] = ficaId === a.id ? [a, b] : [b, a]

  return (
    <Painel titulo="É o mesmo aparelho" aoFechar={aoFechar}>
      <fieldset className="flex flex-col gap-2">
        <legend className="mb-2 text-sm text-text-muted">Qual nome fica?</legend>
        {[a, b].map((ex) => (
          <label
            key={ex.id}
            className={`cursor-pointer rounded-xl border px-4 py-3 font-semibold ${
              ex.id === ficaId ? 'border-xp bg-[color-mix(in_srgb,var(--color-xp)_12%,transparent)]' : 'border-border bg-surface-2'
            }`}
          >
            <input type="radio" name="nome-que-fica" className="sr-only" checked={ex.id === ficaId} onChange={() => setFicaId(ex.id)} />
            {ex.nome}
          </label>
        ))}
      </fieldset>
      <p className="text-sm">
        Tudo de <strong>{sai.nome}</strong> passa para <strong>{fica.nome}</strong>: séries, pesos, notas e plano. O nome {sai.nome} some
        da lista. Não dá para desfazer.
      </p>
      {a.por_lado !== b.por_lado && (
        <p className="text-sm text-text-muted">
          Um anota o peso de cada lado e o outro, o total. O peso guardado não muda, mas tudo passa a aparecer como em {fica.nome}.
        </p>
      )}
      <SegurarParaConfirmar
        rotulo={`Juntar em ${fica.nome}`}
        disabled={ocupado}
        aoConfirmar={() => aoJuntar(sai, fica)}
        className="rounded-xl border border-xp px-4 py-3 font-semibold disabled:opacity-60"
      >
        <Merge aria-hidden="true" className="size-5 text-xp" />
        Segure para juntar
      </SegurarParaConfirmar>
    </Painel>
  )
}
