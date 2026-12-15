import { NavLink, Outlet } from 'react-router'
import { NAVEGACAO } from '../../app/navegacao'
import { NOME_APP } from '../../app/nome'

// Estrutura de todas as telas. A navegação muda com a largura (docs/DESIGN_TOKENS.md):
// até 640 px, barra inferior; de 640 a 1024 px, trilho só com ícones; acima, menu com nomes.
export function Shell() {
  return (
    <div className="min-h-dvh sm:flex">
      <nav
        aria-label="Navegação principal"
        className="sticky top-0 hidden h-dvh shrink-0 flex-col gap-1 border-r border-border bg-surface p-3 sm:flex sm:w-20 lg:w-60"
      >
        <span className="mb-4 px-2 py-3 text-center font-display text-lg font-bold tracking-wide lg:text-left">
          <span className="lg:hidden" aria-hidden="true">
            {NOME_APP.charAt(0)}
          </span>
          <span className="hidden lg:inline">{NOME_APP}</span>
        </span>
        {NAVEGACAO.map(({ para, rotulo, Icone }) => (
          <NavLink
            key={para}
            to={para}
            end={para === '/'}
            title={rotulo}
            className={({ isActive }) =>
              `flex items-center justify-center gap-3 rounded-xl px-3 py-2.5 font-medium transition-colors lg:justify-start ${
                isActive ? 'bg-surface-2 text-text' : 'text-text-muted hover:text-text'
              }`
            }
          >
            <Icone aria-hidden="true" className="size-5 shrink-0" />
            <span className="sr-only lg:not-sr-only">{rotulo}</span>
          </NavLink>
        ))}
      </nav>

      <main className="mx-auto w-full max-w-6xl flex-1 px-4 pt-6 pb-28 sm:px-6 sm:pb-8 lg:px-10">
        <Outlet />
      </main>

      <nav
        aria-label="Navegação principal"
        className="fixed inset-x-0 bottom-0 z-10 flex border-t border-border bg-surface pb-[env(safe-area-inset-bottom)] sm:hidden"
      >
        {NAVEGACAO.map(({ para, rotulo, Icone }) => (
          <NavLink
            key={para}
            to={para}
            end={para === '/'}
            className={({ isActive }) =>
              `flex min-h-14 flex-1 flex-col items-center justify-center gap-1 text-xs font-medium ${
                isActive ? 'text-text' : 'text-text-muted'
              }`
            }
          >
            <Icone aria-hidden="true" className="size-5" />
            {rotulo}
          </NavLink>
        ))}
      </nav>
    </div>
  )
}
