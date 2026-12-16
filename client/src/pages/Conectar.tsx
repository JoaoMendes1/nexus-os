import { Bot, Check, ShieldAlert, X } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router'
import { api } from '../api/cliente'
import { mensagemDeErro } from '../auth/passkey'
import { Cartao } from '../components/ui/Cartao'
import { botao, botaoSecundario } from '../components/ui/classes'

// "Conectar o Claude": a tela de consentimento do OAuth. O app do Claude manda o navegador
// para cá (pelo /oauth/autorizar), o usuário já está logado com a passkey, e aqui ele permite
// ou recusa. O servidor confere o pedido de novo em cada passo; esta tela só mostra e envia.

type Pedido = { cliente: string; destino: string; no_proprio: boolean; escopos: string[] }

const CAMPOS = ['response_type', 'client_id', 'redirect_uri', 'state', 'code_challenge', 'code_challenge_method', 'scope', 'resource']

export function Conectar() {
  const [parametros] = useSearchParams()
  const [pedido, setPedido] = useState<Pedido | null>(null)
  const [erro, setErro] = useState('')
  const [enviando, setEnviando] = useState(false)

  useEffect(() => {
    api<Pedido>(`/api/oauth/pedido?${parametros.toString()}`)
      .then(setPedido)
      .catch((e: unknown) => setErro(mensagemDeErro(e)))
  }, [parametros])

  async function responder(permitir: boolean) {
    setEnviando(true)
    try {
      const corpo: Record<string, string | boolean> = { permitir }
      for (const c of CAMPOS) {
        const v = parametros.get(c)
        if (v) corpo[c] = v
      }
      const r = await api<{ redirecionar: string }>('/api/oauth/consentir', { metodo: 'POST', corpo })
      window.location.assign(r.redirecionar)
    } catch (e) {
      setErro(mensagemDeErro(e))
      setEnviando(false)
    }
  }

  return (
    <main className="mx-auto flex min-h-dvh max-w-md flex-col justify-center gap-4 p-4">
      <Cartao titulo="Conectar o Claude" destaque>
        {!pedido && !erro && <p className="text-text-muted">Conferindo o pedido…</p>}
        {erro && (
          <p role="alert" className="text-sm">
            {erro}
          </p>
        )}
        {pedido && (
          <div className="flex flex-col gap-4">
            <p className="flex items-center gap-3 font-display text-2xl font-bold">
              <Bot aria-hidden="true" className="size-8 shrink-0 text-xp" />
              {pedido.cliente} quer usar o seu NexusOS
            </p>
            <ul className="flex flex-col gap-2 text-sm">
              <li className="flex gap-2">
                <Check aria-hidden="true" className="size-4 shrink-0 text-riqueza" />
                Ver seu plano, o treino do dia e o histórico dos exercícios
              </li>
              {pedido.escopos.includes('registrar') && (
                <li className="flex gap-2">
                  <Check aria-hidden="true" className="size-4 shrink-0 text-riqueza" />
                  Registrar treinos e séries que você contar na conversa
                </li>
              )}
            </ul>
            <p className="text-sm text-text-muted">
              A resposta vai para <strong className="text-text">{pedido.destino}</strong>. Você pode desconectar quando quiser em
              Ajustes.
            </p>
            {pedido.no_proprio && (
              <p className="flex gap-2 rounded-xl border border-forca px-3 py-2 text-sm">
                <ShieldAlert aria-hidden="true" className="size-4 shrink-0" />
                Este pedido vem de um programa no seu próprio computador (como o Claude Code). Só permita se foi você que
                acabou de pedir.
              </p>
            )}
            <div className="flex gap-2">
              <button type="button" className={`${botaoSecundario} flex-1`} disabled={enviando} onClick={() => void responder(false)}>
                <X aria-hidden="true" className="size-5" />
                Recusar
              </button>
              <button type="button" className={`${botao} flex-1`} disabled={enviando} onClick={() => void responder(true)}>
                <Check aria-hidden="true" className="size-5" />
                Permitir
              </button>
            </div>
          </div>
        )}
      </Cartao>
    </main>
  )
}
