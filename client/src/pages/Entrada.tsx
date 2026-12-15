import { KeyRound } from 'lucide-react'
import { useEffect, useState, type FormEvent } from 'react'
import { api } from '../api/cliente'
import { NOME_APP } from '../app/nome'
import { cadastrarPasskey, entrarComPasskey, mensagemDeErro } from '../auth/passkey'
import { botao, campo } from '../components/ui/classes'

// Tela de quem não está logado. Sem nenhum usuário no banco, vira o primeiro acesso.
export function Entrada({ aoEntrar }: { aoEntrar: () => Promise<void> }) {
  const [primeiroAcesso, setPrimeiroAcesso] = useState<boolean | null>(null)
  const [codigo, setCodigo] = useState('')
  const [nome, setNome] = useState('')
  const [ocupado, setOcupado] = useState(false)
  const [erro, setErro] = useState('')
  const [recuperando, setRecuperando] = useState(false)
  const [codigoRecuperacao, setCodigoRecuperacao] = useState('')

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

  function recuperar(evento: FormEvent) {
    evento.preventDefault()
    void tentar(async () => {
      await api('/api/auth/recuperacao/entrar', { metodo: 'POST', corpo: { codigo: codigoRecuperacao } })
    })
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

      {primeiroAcesso === false && !recuperando && (
        <>
          <button type="button" className={botao} disabled={ocupado} onClick={() => void tentar(entrarComPasskey)}>
            <KeyRound aria-hidden="true" className="size-5" />
            Entrar com passkey
          </button>
          <button type="button" className="text-sm font-medium text-text-muted underline" onClick={() => setRecuperando(true)}>
            Perdi a minha passkey
          </button>
        </>
      )}

      {primeiroAcesso === false && recuperando && (
        <form onSubmit={recuperar} className="flex flex-col gap-3 rounded-2xl border border-border bg-surface p-5">
          <h2 className="font-display text-lg font-semibold">Entrar com código de recuperação</h2>
          <p className="text-sm text-text-muted">
            Cada código vale uma vez. Depois de entrar, cadastre uma passkey nova em Ajustes.
          </p>
          <label className="flex flex-col gap-1 text-sm font-medium">
            Código de recuperação
            <input
              className={`${campo} numero uppercase`}
              value={codigoRecuperacao}
              onChange={(e) => setCodigoRecuperacao(e.target.value)}
              placeholder="XXXX-XXXX-XXXX-XXXX"
              required
              autoComplete="off"
              autoCapitalize="characters"
              spellCheck={false}
            />
          </label>
          <button type="submit" className={botao} disabled={ocupado}>
            Entrar
          </button>
          <button type="button" className="text-sm font-medium text-text-muted underline" onClick={() => setRecuperando(false)}>
            Voltar para a passkey
          </button>
        </form>
      )}

      {erro && (
        <p role="alert" className="text-center text-sm text-text">
          {erro}
        </p>
      )}
    </main>
  )
}
