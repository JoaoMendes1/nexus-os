import { useCallback, useEffect, useState } from 'react'

// Timer de descanso. Guarda o horário de término, não os segundos restantes: assim ele
// continua certo com a tela bloqueada, o app em segundo plano ou a página recarregada.

export const DESCANSO_PADRAO_S = 90
const CHAVE = 'descanso'

type Guardado = { fim: number; total: number }

function ler(): Guardado | null {
  try {
    const v = JSON.parse(localStorage.getItem(CHAVE) ?? 'null') as Guardado | null
    return v && typeof v.fim === 'number' && typeof v.total === 'number' ? v : null
  } catch {
    return null
  }
}

function gravar(v: Guardado | null) {
  if (v) localStorage.setItem(CHAVE, JSON.stringify(v))
  else localStorage.removeItem(CHAVE)
}

export type Descanso = {
  ativo: boolean
  restante: number
  total: number
  iniciar: (segundos: number) => void
  ajustar: (segundos: number) => void
  parar: () => void
}

export function useDescanso(agora: () => number = Date.now): Descanso {
  const [guardado, setGuardado] = useState<Guardado | null>(ler)
  const [instante, setInstante] = useState(agora)

  const trocar = useCallback((v: Guardado | null) => {
    gravar(v)
    setGuardado(v)
  }, [])

  useEffect(() => {
    if (!guardado) return
    const id = setInterval(() => {
      const t = agora()
      setInstante(t)
      if (t >= guardado.fim) {
        // Acabou: vibra (quando o aparelho deixa) e some.
        navigator.vibrate?.([200, 100, 200])
        trocar(null)
      }
    }, 250)
    return () => clearInterval(id)
  }, [guardado, agora, trocar])

  const iniciar = useCallback(
    (segundos: number) => {
      const t = agora()
      setInstante(t)
      trocar({ fim: t + segundos * 1000, total: segundos })
    },
    [agora, trocar],
  )

  const ajustar = useCallback(
    (segundos: number) => {
      if (!guardado) return
      const fim = Math.max(agora() + 1000, guardado.fim + segundos * 1000)
      trocar({ fim, total: Math.max(1, guardado.total + segundos) })
    },
    [guardado, agora, trocar],
  )

  const restante = guardado ? Math.max(0, (guardado.fim - instante) / 1000) : 0
  return {
    ativo: guardado !== null && restante > 0,
    restante,
    total: guardado?.total ?? 0,
    iniciar,
    ajustar,
    parar: () => trocar(null),
  }
}
