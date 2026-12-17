import { Bot, Copy, Trash2 } from 'lucide-react'
import { useEffect, useState, type FormEvent } from 'react'
import { api } from '../api/cliente'
import { mensagemDeErro } from '../auth/passkey'
import { campo } from '../components/ui/classes'

export type Token = { id: number; nome: string; escopos: string[]; criado_em: string; usado_em: string | null; app_claude?: boolean }
type Acao = { ferramenta: string; token: string; ok: boolean; erro: string | null; quando: string }

const botaoConta =
  'flex items-center justify-center gap-2 rounded-xl border border-border px-4 py-2.5 text-sm font-medium hover:bg-surface-2 disabled:opacity-60'

const quando = (iso: string) => new Date(iso).toLocaleString('pt-BR', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' })

// Tokens do servidor MCP em Ajustes: o Claude usa um deles para ler e registrar treino.
// O token aparece uma vez só, com o comando pronto para o Claude Code.
export function TokensMCP({ aoCarregar }: { aoCarregar?: (tokens: Token[]) => void }) {
  const [tokens, setTokens] = useState<Token[] | null>(null)
  const [acoes, setAcoes] = useState<Acao[]>([])
  const [nome, setNome] = useState('Claude Code no PC')
  const [registrar, setRegistrar] = useState(true)
  const [novo, setNovo] = useState<string | null>(null)
  const [revogando, setRevogando] = useState<number | null>(null)
  const [copiado, setCopiado] = useState(false)
  const [erro, setErro] = useState('')

  function carregar() {
    api<{ tokens: Token[]; acoes: Acao[] }>('/api/mcp')
      .then((r) => {
        setTokens(r.tokens)
        setAcoes(r.acoes)
        aoCarregar?.(r.tokens)
      })
      .catch((e: unknown) => setErro(mensagemDeErro(e)))
  }
  // eslint-disable-next-line react-hooks/exhaustive-deps -- carrega uma vez; aoCarregar só repassa o resultado.
  useEffect(carregar, [])

  async function criar(e: FormEvent) {
    e.preventDefault()
    setErro('')
    try {
      const r = await api<{ token: string }>('/api/mcp/tokens', {
        metodo: 'POST',
        corpo: { nome, escopos: registrar ? ['ler', 'registrar'] : ['ler'] },
      })
      setNovo(r.token)
      setCopiado(false)
      carregar()
    } catch (e) {
      setErro(mensagemDeErro(e))
    }
  }

  async function revogar(id: number) {
    setErro('')
    try {
      await api(`/api/mcp/tokens/${id}`, { metodo: 'DELETE' })
      setRevogando(null)
      carregar()
    } catch (e) {
      setErro(mensagemDeErro(e))
    }
  }

  const comando = novo ? `claude mcp add --transport http nexus-os ${window.location.origin}/mcp --header "Authorization: Bearer ${novo}"` : ''

  return (
    <div className="flex flex-col gap-4">
      {tokens && tokens.length > 0 && (
        <ul aria-label="Conexões" className="flex flex-col divide-y divide-border">
          {tokens.map((t) => (
            <li key={t.id} className="flex items-center gap-3 py-2">
              <span className="flex min-w-0 flex-1 flex-col">
                <span className="truncate font-medium">{t.nome}</span>
                <span className="text-xs text-text-muted">
                  {t.escopos.includes('registrar') ? 'consulta e registra' : 'só consulta'} ·{' '}
                  {t.usado_em ? `usado ${quando(t.usado_em)}` : 'nunca usado'}
                </span>
              </span>
              {revogando === t.id ? (
                <span className="flex gap-2">
                  <button type="button" className={botaoConta} onClick={() => setRevogando(null)}>
                    Manter
                  </button>
                  <button type="button" className={`${botaoConta} border-text bg-text text-bg`} onClick={() => void revogar(t.id)}>
                    Revogar
                  </button>
                </span>
              ) : (
                <button type="button" className={botaoConta} onClick={() => setRevogando(t.id)} aria-label={`Revogar ${t.nome}`}>
                  <Trash2 aria-hidden="true" className="size-4" />
                </button>
              )}
            </li>
          ))}
        </ul>
      )}

      {acoes.length > 0 && (
        <details>
          <summary className="cursor-pointer text-sm font-medium">Últimas ações do Claude</summary>
          <ul className="mt-2 flex flex-col gap-1 text-sm">
            {acoes.map((a, i) => (
              <li key={i} className="flex gap-2">
                <span className="numero text-text-muted">{quando(a.quando)}</span>
                <span className="font-medium">{a.ferramenta}</span>
                <span className="text-text-muted">{a.ok ? 'ok' : `erro: ${a.erro ?? ''}`}</span>
              </li>
            ))}
          </ul>
        </details>
      )}

      {/* Token manual é só para o Claude Code no computador: fica recolhido, aberto enquanto mostra um token novo. */}
      <details open={novo ? true : undefined}>
        <summary className="cursor-pointer text-sm font-medium text-text-muted">Avançado: Claude Code no computador</summary>
        <div className="mt-3 flex flex-col gap-3">
          <p className="text-sm text-text-muted">
            Para o Claude Code no computador, crie um token. Cada ação do Claude fica anotada em "Últimas ações".
          </p>

          {novo ? (
            <div role="status" className="flex flex-col gap-2 rounded-xl border border-text p-3">
              <p className="text-sm font-semibold">Token criado. Ele aparece só agora: copie o comando e rode no terminal.</p>
              <code className="numero block break-all rounded-lg bg-surface-2 p-2 text-xs">{comando}</code>
              <div className="flex gap-2">
                <button
                  type="button"
                  className={botaoConta}
                  onClick={() => void navigator.clipboard?.writeText(comando).then(() => setCopiado(true))}
                >
                  <Copy aria-hidden="true" className="size-4" /> {copiado ? 'Copiado' : 'Copiar comando'}
                </button>
                <button type="button" className={botaoConta} onClick={() => setNovo(null)}>
                  Já guardei
                </button>
              </div>
            </div>
          ) : (
            <form onSubmit={criar} className="flex flex-col gap-2">
              <label className="flex flex-col gap-1 text-sm font-medium">
                Nome do token
                <input className={campo} value={nome} maxLength={60} onChange={(e) => setNome(e.target.value)} />
              </label>
              <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" className="size-4" checked={registrar} onChange={(e) => setRegistrar(e.target.checked)} />
                Pode começar treino e registrar séries (sem isto, só consulta)
              </label>
              <button type="submit" className={botaoConta}>
                <Bot aria-hidden="true" className="size-4" /> Criar token
              </button>
            </form>
          )}
        </div>
      </details>

      {erro && (
        <p role="alert" className="text-sm">
          {erro}
        </p>
      )}
    </div>
  )
}
