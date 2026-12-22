import { Hexagon, Mic, Sparkles } from 'lucide-react'
import { useCallback, useContext, useState } from 'react'
import { Link, NavLink, Outlet, useLocation } from 'react-router'
import { NAVEGACAO } from '../../app/navegacao'
import { NOME_APP } from '../../app/nome'
import { SessaoContext } from '../../auth/sessao'
import { AssistenteContext } from '../../ia/assistente'
import { AssistenteComando } from '../../ia/AssistenteComando'
import { useAppClaudeConectado } from '../../mcp/conexaoClaude'
import { LinkClaude } from '../../mcp/LinkClaude'
import { IndicadorAtivo } from '../movimento/IndicadorAtivo'
import { NumeroAnimado } from '../movimento/NumeroAnimado'
import { BarraXP } from '../../xp/BarraXP'
import { useXP } from '../../xp/useXP'

// Estrutura de todas as telas. A navegação muda com a largura (docs/DESIGN_TOKENS.md):
// até 640 px, barra inferior; de 640 a 1024 px, trilho só com ícones; acima, menu com nomes,
// o nível sempre à vista e o atalho para falar com o Claude.
export function Shell() {
  const { pathname } = useLocation()
  const xp = useXP(pathname)
  const claudeConectado = useAppClaudeConectado(pathname)
  const sessao = useContext(SessaoContext)
  const nome = sessao.estado === 'dentro' ? sessao.usuario.nome : null
  const [assistenteAberto, setAssistenteAberto] = useState(false)
  const abrirAssistente = useCallback(() => setAssistenteAberto(true), [])
  // Nas telas de treino o botão flutuante cobriria os campos e o salvar; no treino ao vivo, o
  // microfone fica ao lado do "Salvar série" (FormSerie).
  const microfoneFlutua = !pathname.startsWith('/treino')

  return (
    <div className="min-h-dvh sm:flex">
      <aside className="sticky top-0 hidden h-dvh shrink-0 flex-col gap-1 border-r border-border bg-surface p-3 sm:flex sm:w-20 lg:w-64 lg:p-4">
        <div className="mb-4 flex items-center justify-center gap-3 px-1 py-2 lg:justify-start">
          <span aria-hidden="true" className="flex size-9 shrink-0 items-center justify-center rounded-xl bg-linear-to-br from-xp to-forca text-bg">
            <Hexagon className="size-5" />
          </span>
          <span className="hidden font-display text-xl font-bold tracking-wide lg:inline">{NOME_APP}</span>
        </div>

        {xp && (
          <Link to="/" className="mb-3 hidden rounded-2xl border border-border bg-surface-2 p-3 text-sm lg:block">
            <span className="flex items-center gap-2">
              <span className="flex-1 truncate font-semibold">{nome ?? 'Você'}</span>
              <span className="font-semibold text-xp">Nível {xp.geral.nivel}</span>
            </span>
            <span className="my-2 block">
              <BarraXP nivel={xp.geral} rotulo="XP para o próximo nível" />
            </span>
            <span className="text-text-muted">
              <NumeroAnimado className="numero" valor={xp.geral.xp_no_nivel} /> de <span className="numero">{xp.geral.xp_do_nivel}</span> XP
            </span>
          </Link>
        )}

        <nav aria-label="Navegação principal" className="flex flex-col gap-1">
          {NAVEGACAO.map(({ para, rotulo, Icone }) => (
            <NavLink
              key={para}
              to={para}
              end={para === '/'}
              title={rotulo}
              className={({ isActive }) =>
                `relative flex items-center justify-center gap-3 rounded-xl px-3 py-2.5 font-medium lg:justify-start ${
                  isActive ? 'font-semibold text-xp' : 'text-text-muted hover:bg-surface-2 hover:text-text'
                }`
              }
            >
              {({ isActive }) => (
                <>
                  {isActive && <IndicadorAtivo grupo="menu-lateral" className="rounded-xl bg-[color-mix(in_srgb,var(--color-xp)_14%,transparent)]" />}
                  <Icone aria-hidden="true" className="relative size-5 shrink-0" />
                  <span className="relative sr-only lg:not-sr-only">{rotulo}</span>
                </>
              )}
            </NavLink>
          ))}
        </nav>

        <div className="mt-auto flex flex-col gap-2">
          <button
            type="button"
            onClick={abrirAssistente}
            title="Comando de voz e memória"
            className="flex items-center justify-center gap-2 rounded-xl border border-border bg-surface-2 px-3 py-2.5 text-sm font-semibold text-text hover:border-xp"
          >
            <Mic aria-hidden="true" className="size-5 shrink-0 text-xp" />
            <span className="sr-only lg:not-sr-only">Voz e memória</span>
          </button>

          <LinkClaude
            conectado={claudeConectado}
            title="Falar com o Claude"
            className="flex items-center justify-center gap-2 rounded-xl border border-border bg-surface-2 px-3 py-2.5 text-sm font-semibold"
          >
            <Sparkles aria-hidden="true" className="size-5 shrink-0 text-xp" />
            <span className="sr-only lg:not-sr-only">Falar com o Claude</span>
          </LinkClaude>
        </div>
      </aside>

      <main className="w-full min-w-0 flex-1 px-4 pt-6 pb-28 sm:px-6 sm:pb-8 lg:px-9 lg:pt-8 xl:max-w-[1440px]">
        {/* A tela nova entra subindo e saindo do borrado, em vez de trocar de uma vez. */}
        <div key={pathname} className="entrar-pagina">
          <AssistenteContext value={abrirAssistente}>
            <Outlet />
          </AssistenteContext>
        </div>
      </main>

      {microfoneFlutua && (
        <button
          type="button"
          onClick={abrirAssistente}
          aria-label="Abrir comando de voz e memória"
          className="fixed right-4 bottom-[calc(4.5rem+env(safe-area-inset-bottom))] z-20 flex size-12 items-center justify-center rounded-full border border-xp/60 bg-surface-2 text-xp shadow-lg sm:hidden"
        >
          <Mic aria-hidden="true" className="size-5" />
        </button>
      )}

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
              `flex min-h-14 flex-1 flex-col items-center justify-center gap-1 text-[0.6875rem] font-medium ${
                isActive ? 'font-semibold text-xp' : 'text-text-muted'
              }`
            }
          >
            {({ isActive }) => (
              <>
                <span className="relative flex h-7 w-12 items-center justify-center">
                  {isActive && <IndicadorAtivo grupo="menu-inferior" className="rounded-full bg-[color-mix(in_srgb,var(--color-xp)_16%,transparent)]" />}
                  <Icone aria-hidden="true" className="relative size-5" />
                </span>
                {rotulo}
              </>
            )}
          </NavLink>
        ))}
      </nav>

      <AssistenteComando aberto={assistenteAberto} aoFechar={() => setAssistenteAberto(false)} />
    </div>
  )
}
