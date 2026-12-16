import { useEffect, useState, type ReactNode } from 'react'
import { api, ErroApi } from '../api/cliente'
import { Entrada } from '../pages/Entrada'
import { SessaoContext, type Sessao, type Usuario } from './sessao'

// Decide entre a tela de entrada e o app: pergunta ao servidor quem está logado.
export function ProvedorSessao({ children }: { children: ReactNode }) {
  const [sessao, setSessao] = useState<Sessao>({ estado: 'carregando' })

  // Monta a sessão a partir da resposta do /api/eu, sem mexer no estado: quem chama decide.
  async function consultar(): Promise<Sessao> {
    try {
      const usuario = await api<Usuario>('/api/eu')
      const sair = async () => {
        await api('/api/auth/sair', { metodo: 'POST' })
        setSessao({ estado: 'fora' })
      }
      return { estado: 'dentro', usuario, sair }
    } catch (erro) {
      if (erro instanceof ErroApi && erro.status === 401) return { estado: 'fora' }
      return { estado: 'erro', mensagem: 'O servidor não respondeu. Tente de novo em instantes.' }
    }
  }

  useEffect(() => {
    let ativo = true
    void consultar().then((nova) => {
      if (ativo) setSessao(nova)
    })
    return () => {
      ativo = false
    }
  }, [])

  if (sessao.estado === 'carregando') return <div className="min-h-dvh" aria-busy="true" />
  if (sessao.estado === 'erro') {
    return (
      <p role="alert" className="p-6 text-center text-text-muted">
        {sessao.mensagem}
      </p>
    )
  }
  if (sessao.estado === 'fora') return <Entrada aoEntrar={() => consultar().then(setSessao)} />
  return <SessaoContext.Provider value={sessao}>{children}</SessaoContext.Provider>
}
