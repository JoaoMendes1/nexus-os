import { useCallback, useEffect, useState } from 'react'

// Timer de descanso. Guarda o horário de término, não os segundos restantes: assim ele
// continua certo com a tela bloqueada, o app em segundo plano ou a página recarregada.

export const DESCANSO_PADRAO_S = 90
const CHAVE = 'descanso'
const CHAVE_SOM = 'descanso.som'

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

function lerSom(): boolean {
  try {
    return localStorage.getItem(CHAVE_SOM) !== '0'
  } catch {
    return true
  }
}

let contextoAudio: AudioContext | null = null

// Destrava e reutiliza o AudioContext durante um gesto do usuário: no celular, criar o
// contexto dentro do setInterval costuma ser bloqueado pelo navegador.
function obterContextoAudio(): AudioContext | null {
  try {
    const Ctx = window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext
    if (!Ctx) return null
    if (!contextoAudio || contextoAudio.state === 'closed') contextoAudio = new Ctx()
    if (contextoAudio.state === 'suspended') void contextoAudio.resume().catch(() => undefined)
    return contextoAudio
  } catch {
    return null
  }
}

// Sinal sonoro curto via Web Audio API: funciona inclusive no iOS onde navigator.vibrate não existe.
function tocarAvisoSonoro() {
  try {
    const ctx = obterContextoAudio()
    if (!ctx) return
    const agora = ctx.currentTime
    for (const [offset, freq] of [
      [0, 880],
      [0.18, 1174.66],
    ] as const) {
      const osc = ctx.createOscillator()
      const ganho = ctx.createGain()
      osc.type = 'sine'
      osc.frequency.setValueAtTime(freq, agora + offset)
      ganho.gain.setValueAtTime(0.18, agora + offset)
      ganho.gain.exponentialRampToValueAtTime(0.001, agora + offset + 0.16)
      osc.connect(ganho)
      ganho.connect(ctx.destination)
      osc.start(agora + offset)
      osc.stop(agora + offset + 0.16)
    }
  } catch {
    // navegador bloqueou áudio sem interação recente
  }
}

export type Descanso = {
  ativo: boolean
  restante: number
  total: number
  somAtivo: boolean
  alternarSom: () => void
  iniciar: (segundos: number) => void
  ajustar: (segundos: number) => void
  parar: () => void
}

export function useDescanso(agora: () => number = Date.now): Descanso {
  const [guardado, setGuardado] = useState<Guardado | null>(ler)
  const [instante, setInstante] = useState(agora)
  const [somAtivo, setSomAtivo] = useState<boolean>(lerSom)

  const trocar = useCallback((v: Guardado | null) => {
    gravar(v)
    setGuardado(v)
  }, [])

  const alternarSom = useCallback(() => {
    setSomAtivo((atual) => {
      const proximo = !atual
      if (proximo) obterContextoAudio()
      try {
        localStorage.setItem(CHAVE_SOM, proximo ? '1' : '0')
      } catch {
        // armazenamento indisponível
      }
      return proximo
    })
  }, [])

  useEffect(() => {
    if (!guardado) return
    const id = setInterval(() => {
      const t = agora()
      setInstante(t)
      if (t >= guardado.fim) {
        // Acabou: vibra (quando o aparelho deixa), toca aviso se ligado e some.
        navigator.vibrate?.([200, 100, 200])
        if (somAtivo) tocarAvisoSonoro()
        trocar(null)
      }
    }, 250)
    return () => clearInterval(id)
  }, [guardado, agora, trocar, somAtivo])

  const iniciar = useCallback(
    (segundos: number) => {
      if (somAtivo) obterContextoAudio()
      const t = agora()
      setInstante(t)
      trocar({ fim: t + segundos * 1000, total: segundos })
    },
    [agora, trocar, somAtivo],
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
    somAtivo,
    alternarSom,
    iniciar,
    ajustar,
    parar: () => trocar(null),
  }
}
