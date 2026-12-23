import { ChevronRight, Search } from 'lucide-react'
import { botaoSecundario } from '../components/ui/classes'
import { Painel } from '../components/ui/Painel'
import type { Troca } from './tipos'

// Até três substitutos que já se sabe que servem, com o porquê. O catálogo inteiro fica atrás de
// um botão: com o aparelho ocupado, a pessoa quer uma resposta, não uma lista.
export function TrocasAprovadas({
  nome,
  trocas,
  ocupado,
  aoEscolher,
  aoVerTodos,
  aoFechar,
}: {
  nome: string
  trocas: Troca[]
  ocupado: boolean
  aoEscolher: (t: Troca) => void
  aoVerTodos: () => void
  aoFechar: () => void
}) {
  return (
    <Painel titulo={`Trocar ${nome}`} aoFechar={aoFechar}>
      <p className="text-sm text-text-muted">Vale só para o treino de hoje. O plano não muda.</p>
      <ul className="flex min-h-0 flex-col gap-2 overflow-y-auto">
        {trocas.map((t) => (
          <li key={t.nome}>
            <button
              type="button"
              disabled={ocupado}
              onClick={() => aoEscolher(t)}
              className="flex w-full items-center gap-3 rounded-xl border border-border bg-surface-2 px-4 py-3 text-left hover:border-xp active:scale-[0.98]"
            >
              <span className="min-w-0 flex-1">
                <span className="block font-semibold">{t.nome}</span>
                <span className="block text-sm text-text-muted">{t.motivo}</span>
              </span>
              <ChevronRight aria-hidden="true" className="size-5 shrink-0 text-text-muted" />
            </button>
          </li>
        ))}
      </ul>
      <button type="button" className={botaoSecundario} onClick={aoVerTodos}>
        <Search aria-hidden="true" className="size-5" />
        Ver todos os exercícios
      </button>
    </Painel>
  )
}
