import { useEffect, useState } from 'react'
import { api } from '../api/cliente'

// Endereço de conversa nova no Claude. Sem query nem #: assim o celular abre o app do Claude
// (o claude.ai declara /new como link do app no iPhone e no Android) e o computador abre o
// claude.ai numa aba. Com ?algo ou #algo o iPhone deixa de abrir o app.
export const URL_CLAUDE = 'https://claude.ai/new'

// Diz se o app do Claude já está conectado ao NexusOS (há uma conexão OAuth dele em Ajustes).
// Recarrega quando a chave muda (ex.: a rota), para acompanhar uma conexão revogada em Ajustes.
// Enquanto não sabe, ou se a consulta falhar, responde false: o atalho cai em Ajustes, que
// funciona sempre.
export function useAppClaudeConectado(chave?: unknown): boolean {
  const [conectado, setConectado] = useState(false)
  useEffect(() => {
    let vivo = true
    api<{ tokens: { app_claude?: boolean }[] }>('/api/mcp')
      .then((r) => vivo && setConectado(r.tokens.some((t) => t.app_claude)))
      .catch(() => {})
    return () => {
      vivo = false
    }
  }, [chave])
  return conectado
}
