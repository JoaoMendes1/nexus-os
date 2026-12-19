import { useCallback, useEffect, useRef, useState } from 'react'

export type EstadoAcao = 'parado' | 'enviando' | 'ok' | 'erro'

// Quanto tempo o "Salvo" fica à vista antes de o botão voltar ao normal. O botão já aceita
// outro toque nesse meio tempo: a animação nunca segura o clique.
const TEMPO_OK_MS = 1100

// Liga uma ação assíncrona ao estado do botão. `rodar` recebe a ação, que devolve true se deu
// certo (mesmo contrato do `executar` das telas).
export function useAcao() {
  const [estado, setEstado] = useState<EstadoAcao>('parado')
  const relogio = useRef<ReturnType<typeof setTimeout>>(undefined)
  useEffect(() => () => clearTimeout(relogio.current), [])

  const rodar = useCallback(async (acao: () => Promise<boolean>) => {
    clearTimeout(relogio.current)
    setEstado('enviando')
    const ok = await acao()
    setEstado(ok ? 'ok' : 'erro')
    relogio.current = setTimeout(() => setEstado('parado'), ok ? TEMPO_OK_MS : 450)
    return ok
  }, [])

  // Recusa antes de enviar (campo inválido): só treme.
  const falhar = useCallback(() => {
    clearTimeout(relogio.current)
    setEstado('erro')
    relogio.current = setTimeout(() => setEstado('parado'), 450)
  }, [])

  // Mostra o "deu certo" de uma ação que outro componente fez (formulário que nasceu depois).
  const mostrarOk = useCallback(() => {
    clearTimeout(relogio.current)
    setEstado('ok')
    relogio.current = setTimeout(() => setEstado('parado'), TEMPO_OK_MS)
  }, [])

  return { estado, rodar, falhar, mostrarOk }
}
