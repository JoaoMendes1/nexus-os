import { KeyRound } from 'lucide-react'
import { useEffect, useState, type FormEvent } from 'react'
import { api } from '../api/cliente'
import { NOME_APP } from '../app/nome'
import { cadastrarPasskey, entrarComPasskey, mensagemDeErro } from '../auth/passkey'

const campo =
  'w-full rounded-xl border border-border bg-surface-2 px-3 py-2.5 text-text placeholder:text-text-muted focus:outline-2 focus:outline-text'
const botao =
  'flex w-full items-center justify-center gap-2 rounded-xl bg-text px-4 py-3 font-semibold text-bg disabled:opacity-60'

// Tela de quem não está logado. Sem nenhum usuário no banco, vira o primeiro acesso.
export function Entrada({ aoEntrar }: { aoEntrar: () => Promise<void> }) {
  const [primeiroAcesso, setPrimeiroAcesso] = useState<boolean | null>(null)
  const [codigo, setCodigo] = useState('')
  const [nome, setNome] = useState('')
  const [ocupado, setOcupado] = useState(false)
  const [erro, setErro] = useState('')

  useEffect(() => {
    api<{ primeiroAcesso: boolean }>('/api/auth/estado')
      .then((r) => setPrimeiroAcesso(r.primeiroAcesso))
      .catch(() => setErro('O servidor não respondeu. Tente de novo em instantes.'))
  }, [])

  async function tentar(acao: () => Promise<void>) {
    setErro('')
    setOcupado(true)
    try {
      await acao()
      await aoEntrar()
    } catch (e) {
      setErro(mensagemDeErro(e))
    } finally {
      setOcupado(false)
    }
  }

  function criar(evento: FormEvent) {
    evento.preventDefault()
    void tentar(() => cadastrarPasskey({ codigo: codigo.trim(), nome: nome.trim() }))
  }

  return (
    <main className="mx-auto flex min-h-dvh max-w-sm flex-col justify-center gap-6 px-6">
      <h1 className="text-center font-display text-4xl font-bold tracking-wide">{NOME_APP}</h1>

      {primeiroAcesso === true && (
        <form onSubmit={criar} className="flex flex-col gap-3 rounded-2xl border border-border bg-surface p-5">
          <h2 className="font-display text-lg font-semibold">Primeiro acesso</h2>
          <p className="text-sm text-text-muted">
            Use o código de primeiro acesso do servidor para criar a sua passkey. Depois, é só entrar com ela.
          </p>
          <label className="flex flex-col gap-1 text-sm font-medium">
            Código de primeiro acesso
            <input className={campo} value={codigo} onChange={(e) => setCodigo(e.target.value)} required autoComplete="off" />
          </label>
          <label className="flex flex-col gap-1 text-sm font-medium">
            Seu nome
            <input className={campo} value={nome} onChange={(e) => setNome(e.target.value)} required maxLength={60} />
          </label>
          <button type="submit" className={botao} disabled={ocupado}>
            <KeyRound aria-hidden="true" className="size-5" />
            Criar passkey
          </button>
        </form>
      )}

      {primeiroAcesso === false && (
        <button type="button" className={botao} disabled={ocupado} onClick={() => void tentar(entrarComPasskey)}>
          <KeyRound aria-hidden="true" className="size-5" />
          Entrar com passkey
        </button>
      )}

      {erro && (
        <p role="alert" className="text-center text-sm text-text">
          {erro}
        </p>
      )}
    </main>
  )
}
