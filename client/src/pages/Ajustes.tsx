import { KeyRound, LogOut, Monitor, Moon, Sun, type LucideIcon } from 'lucide-react'
import { IndicadorAtivo } from '../components/movimento/IndicadorAtivo'
import { useEffect, useState } from 'react'
import { useLocation } from 'react-router'
import { ImportarDados } from '../academia/ImportarDados'
import { CodigosRecuperacao } from '../auth/CodigosRecuperacao'
import { AvisosNoCelular } from '../avisos/AvisosNoCelular'
import { cadastrarPasskey, mensagemDeErro } from '../auth/passkey'
import { useUsuario } from '../auth/sessao'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { Cartao } from '../components/ui/Cartao'
import type { PreferenciaTema } from '../tema/tema'
import { useTema } from '../tema/useTema'
import { ConectarApp } from '../mcp/ConectarApp'
import { TokensMCP } from '../mcp/TokensMCP'
import { MetaSemanal } from '../xp/MetaSemanal'

const OPCOES: { valor: PreferenciaTema; rotulo: string; Icone: LucideIcon }[] = [
  { valor: 'sistema', rotulo: 'Sistema', Icone: Monitor },
  { valor: 'claro', rotulo: 'Claro', Icone: Sun },
  { valor: 'escuro', rotulo: 'Escuro', Icone: Moon },
]

const botaoConta =
  'flex items-center justify-center gap-2 rounded-xl border border-border px-4 py-2.5 text-sm font-medium hover:bg-surface-2'

export function Ajustes() {
  const { preferencia, escolher } = useTema()
  const { usuario, sair } = useUsuario()
  const [aviso, setAviso] = useState('')
  const [claudeConectado, setClaudeConectado] = useState(false)
  // Os atalhos "Falar com o Claude" abrem esta tela já no cartão do Claude (#claude). Depende do
  // hash, e não só da montagem: clicado com Ajustes já aberto, o atalho só troca o hash.
  const { hash } = useLocation()
  useEffect(() => {
    const id = hash.slice(1)
    if (id) document.getElementById(id)?.scrollIntoView?.({ block: 'start' })
  }, [hash])

  async function novaPasskey() {
    setAviso('')
    try {
      await cadastrarPasskey()
      setAviso('Passkey cadastrada. Agora este aparelho também entra.')
    } catch (e) {
      setAviso(mensagemDeErro(e))
    }
  }

  return (
    <>
      <CabecalhoPagina titulo="Ajustes" subtitulo="Preferências, conta e integrações" />
      <div className="grid items-start gap-4 lg:grid-cols-2">
        <div className="flex min-w-0 flex-col gap-4">
          <Cartao titulo="Tema">
            <div role="radiogroup" aria-label="Tema" className="grid grid-cols-3 gap-2 rounded-xl bg-surface-2 p-1">
              {OPCOES.map(({ valor, rotulo, Icone }) => (
                <button
                  key={valor}
                  type="button"
                  role="radio"
                  aria-checked={preferencia === valor}
                  onClick={() => escolher(valor)}
                  className={`relative flex items-center justify-center gap-2 rounded-lg px-3 py-2 text-sm font-medium ${
                    preferencia === valor ? 'text-text' : 'text-text-muted hover:text-text'
                  }`}
                >
                  {preferencia === valor && <IndicadorAtivo grupo="tema" className="rounded-lg bg-surface shadow-sm" />}
                  <Icone aria-hidden="true" className="relative size-4" />
                  <span className="relative">{rotulo}</span>
                </button>
              ))}
            </div>
            <p className="mt-3 text-sm text-text-muted">"Sistema" acompanha o tema claro ou escuro do aparelho.</p>
          </Cartao>
          <Cartao titulo="Meta da semana" id="meta">
            <MetaSemanal />
          </Cartao>
          <Cartao titulo="Avisos no celular" id="avisos">
            <AvisosNoCelular />
          </Cartao>
          <Cartao titulo="Importar plano e histórico">
            <ImportarDados />
          </Cartao>
        </div>

        <div className="flex min-w-0 flex-col gap-4">
          <Cartao titulo="Conta">
            <p className="mb-3">
              Logado como <span className="font-semibold">{usuario.nome}</span>
            </p>
            <div className="flex flex-col gap-2 sm:flex-row">
              <button type="button" onClick={() => void novaPasskey()} className={botaoConta}>
                <KeyRound aria-hidden="true" className="size-4" />
                Cadastrar passkey de outro aparelho
              </button>
              <button type="button" onClick={() => void sair()} className={botaoConta}>
                <LogOut aria-hidden="true" className="size-4" />
                Sair
              </button>
            </div>
            {aviso && (
              <p role="status" className="mt-3 text-sm text-text-muted">
                {aviso}
              </p>
            )}
          </Cartao>
          <Cartao titulo="Códigos de recuperação">
            <CodigosRecuperacao />
          </Cartao>
          <Cartao titulo="Claude" id="claude">
            <ConectarApp conectado={claudeConectado} />
            <div className="mt-6 border-t border-border pt-4">
              <TokensMCP aoCarregar={(tokens) => setClaudeConectado(tokens.some((t) => t.app_claude))} />
            </div>
          </Cartao>
        </div>
      </div>
    </>
  )
}
