import { createContext, useContext } from 'react'

export type Usuario = { id: string; nome: string }

export type Sessao =
  | { estado: 'carregando' }
  | { estado: 'fora' }
  | { estado: 'erro'; mensagem: string }
  | { estado: 'dentro'; usuario: Usuario; sair: () => Promise<void> }

export const SessaoContext = createContext<Sessao>({ estado: 'carregando' })

// Só as telas de dentro (atrás do login) chamam isto, então o usuário sempre existe.
export function useUsuario() {
  const sessao = useContext(SessaoContext)
  if (sessao.estado !== 'dentro') throw new Error('useUsuario fora de uma sessão')
  return sessao
}
