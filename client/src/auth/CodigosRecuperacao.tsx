import { Download, LifeBuoy } from 'lucide-react'
import { useEffect, useState } from 'react'
import { api } from '../api/cliente'
import { NOME_APP } from '../app/nome'
import { mensagemDeErro } from './passkey'

type Estado = { restantes: number; total: number }

const botaoConta =
  'flex items-center justify-center gap-2 rounded-xl border border-border px-4 py-2.5 text-sm font-medium hover:bg-surface-2'

// Códigos de recuperação em Ajustes: quantos restam, gerar novos e guardar.
export function CodigosRecuperacao() {
  const [estado, setEstado] = useState<Estado | null>(null)
  const [novos, setNovos] = useState<string[] | null>(null)
  const [confirmando, setConfirmando] = useState(false)
  const [erro, setErro] = useState('')

  useEffect(() => {
    api<Estado>('/api/auth/recuperacao')
      .then(setEstado)
      .catch((e: unknown) => setErro(mensagemDeErro(e)))
  }, [])

  async function gerar() {
    setErro('')
    setConfirmando(false)
    try {
      const r = await api<{ codigos: string[] }>('/api/auth/recuperacao/gerar', { metodo: 'POST' })
      setNovos(r.codigos)
      setEstado({ restantes: r.codigos.length, total: r.codigos.length })
    } catch (e) {
      setErro(mensagemDeErro(e))
    }
  }

  function baixar() {
    if (!novos) return
    const texto = [
      `${NOME_APP}: códigos de recuperação`,
      `Gerados em ${new Date().toLocaleString('pt-BR')}. Cada um vale uma entrada.`,
      '',
      ...novos,
      '',
    ].join('\n')
    const url = URL.createObjectURL(new Blob([texto], { type: 'text/plain' }))
    const a = document.createElement('a')
    a.href = url
    a.download = `${NOME_APP.toLowerCase()}-codigos-de-recuperacao.txt`
    a.click()
    URL.revokeObjectURL(url)
  }

  const semCodigos = estado !== null && estado.total === 0
  const poucos = estado !== null && estado.total > 0 && estado.restantes <= 2

  return (
    <div className="flex flex-col gap-3">
      <p className="text-sm text-text-muted">
        Se você perder as passkeys (celular roubado, troca de aparelho), um código destes abre a conta uma vez. Guarde fora
        do celular: gerenciador de senhas ou papel.
      </p>
      {estado && !novos && (
        <p role="status" className={semCodigos || poucos ? 'text-sm font-semibold text-forca' : 'text-sm'}>
          {semCodigos
            ? 'Nenhum código gerado ainda.'
            : `${estado.restantes} de ${estado.total} códigos ainda valem.${poucos ? ' Gere novos.' : ''}`}
        </p>
      )}

      {novos && (
        <div className="rounded-xl border border-border bg-surface-2 p-4">
          <p className="mb-3 text-sm font-semibold">Guarde agora: estes códigos não aparecem de novo.</p>
          <ol className="numero grid grid-cols-1 gap-1.5 sm:grid-cols-2">
            {novos.map((c) => (
              <li key={c} className="select-all">
                {c}
              </li>
            ))}
          </ol>
          <button type="button" className={`${botaoConta} mt-3`} onClick={baixar}>
            <Download aria-hidden="true" className="size-4" />
            Baixar como .txt
          </button>
        </div>
      )}

      {confirmando ? (
        <div className="flex flex-col gap-2 rounded-xl border border-border p-3 text-sm">
          <p>Os códigos atuais deixam de valer. Gerar novos?</p>
          <div className="flex gap-2">
            <button type="button" className={botaoConta} onClick={() => setConfirmando(false)}>
              Cancelar
            </button>
            <button type="button" className={botaoConta} onClick={() => void gerar()}>
              Gerar novos
            </button>
          </div>
        </div>
      ) : (
        <button
          type="button"
          className={`${botaoConta} self-start`}
          onClick={() => (estado && estado.total > 0 ? setConfirmando(true) : void gerar())}
        >
          <LifeBuoy aria-hidden="true" className="size-4" />
          {semCodigos ? 'Gerar códigos de recuperação' : 'Gerar códigos novos'}
        </button>
      )}
      {erro && (
        <p role="alert" className="text-sm">
          {erro}
        </p>
      )}
    </div>
  )
}
