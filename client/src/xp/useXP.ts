import { useEffect, useState } from 'react'
import { api } from '../api/cliente'
import type { ResumoXP } from './tipos'

// Resumo do XP. Recarrega quando a chave muda (ex.: a rota), para o nível do menu acompanhar
// um treino que acabou de ser concluído.
export function useXP(chave?: unknown): ResumoXP | null {
  const [xp, setXP] = useState<ResumoXP | null>(null)
  useEffect(() => {
    let vivo = true
    api<ResumoXP>('/api/xp')
      .then((r) => vivo && setXP(r))
      .catch(() => {})
    return () => {
      vivo = false
    }
  }, [chave])
  return xp
}
