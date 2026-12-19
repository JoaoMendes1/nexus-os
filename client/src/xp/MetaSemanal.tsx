import { IndicadorAtivo } from '../components/movimento/IndicadorAtivo'
import { useEffect, useState } from 'react'
import { api } from '../api/cliente'
import { mensagemDeErro } from '../auth/passkey'
import type { ResumoXP } from './tipos'

const DIAS = [1, 2, 3, 4, 5, 6, 7]

// Meta de dias de treino por semana: a liga sobe quando você bate a meta. Vale a partir desta
// semana; as passadas ficam com a meta que tinham.
export function MetaSemanal() {
  const [meta, setMeta] = useState<number | null>(null)
  const [aviso, setAviso] = useState('')
  const [ocupado, setOcupado] = useState(false)

  useEffect(() => {
    api<ResumoXP>('/api/xp')
      .then((r) => setMeta(r.semana.meta))
      .catch((e: unknown) => setAviso(mensagemDeErro(e)))
  }, [])

  async function escolher(dias: number) {
    setOcupado(true)
    setAviso('')
    try {
      const r = await api<ResumoXP>('/api/xp/meta', { metodo: 'PUT', corpo: { dias } })
      setMeta(r.semana.meta)
      setAviso(r.semana.meta_cumprida ? 'Meta salva. Esta semana já bateu a meta!' : 'Meta salva. Vale a partir desta semana.')
    } catch (e) {
      setAviso(mensagemDeErro(e))
    } finally {
      setOcupado(false)
    }
  }

  return (
    <>
      <p className="mb-3 text-sm text-text-muted">
        Quantos dias por semana você quer treinar. Bater a meta sobe a sua liga e rende XP; ficar dois dias ou mais abaixo dela desce a
        liga. Descanso faz parte: escolha o que cabe na sua rotina.
      </p>
      <div role="radiogroup" aria-label="Dias de treino por semana" className="grid grid-cols-7 gap-1 rounded-xl bg-surface-2 p-1">
        {DIAS.map((d) => (
          <button
            key={d}
            type="button"
            role="radio"
            aria-checked={meta === d}
            aria-label={`${d} ${d === 1 ? 'dia' : 'dias'}`}
            disabled={ocupado || meta === null}
            onClick={() => void escolher(d)}
            className={`numero relative rounded-lg py-2 text-sm font-semibold ${
              meta === d ? 'text-text' : 'text-text-muted hover:text-text'
            }`}
          >
            {meta === d && <IndicadorAtivo grupo="meta-semanal" className="rounded-lg bg-surface shadow-sm" />}
            <span className="relative">{d}</span>
          </button>
        ))}
      </div>
      {aviso && (
        <p role="status" className="mt-3 text-sm text-text-muted">
          {aviso}
        </p>
      )}
    </>
  )
}
