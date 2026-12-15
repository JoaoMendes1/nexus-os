import { Monitor, Moon, Sun, type LucideIcon } from 'lucide-react'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { Cartao } from '../components/ui/Cartao'
import type { PreferenciaTema } from '../tema/tema'
import { useTema } from '../tema/useTema'

const OPCOES: { valor: PreferenciaTema; rotulo: string; Icone: LucideIcon }[] = [
  { valor: 'sistema', rotulo: 'Sistema', Icone: Monitor },
  { valor: 'claro', rotulo: 'Claro', Icone: Sun },
  { valor: 'escuro', rotulo: 'Escuro', Icone: Moon },
]

export function Ajustes() {
  const { preferencia, escolher } = useTema()

  return (
    <>
      <CabecalhoPagina titulo="Ajustes" />
      <Cartao titulo="Tema">
        <div role="radiogroup" aria-label="Tema" className="grid grid-cols-3 gap-2 rounded-xl bg-surface-2 p-1">
          {OPCOES.map(({ valor, rotulo, Icone }) => (
            <button
              key={valor}
              type="button"
              role="radio"
              aria-checked={preferencia === valor}
              onClick={() => escolher(valor)}
              className={`flex items-center justify-center gap-2 rounded-lg px-3 py-2 text-sm font-medium transition-colors ${
                preferencia === valor ? 'bg-surface text-text shadow-sm' : 'text-text-muted hover:text-text'
              }`}
            >
              <Icone aria-hidden="true" className="size-4" />
              {rotulo}
            </button>
          ))}
        </div>
        <p className="mt-3 text-sm text-text-muted">"Sistema" acompanha o tema claro ou escuro do aparelho.</p>
      </Cartao>
    </>
  )
}
