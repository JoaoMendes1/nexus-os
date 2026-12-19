import { animate, AnimatePresence, motion, useAnimate, useMotionValue, type AnimationPlaybackControls } from 'motion/react'
import { useEffect, useRef, useState, type ReactNode } from 'react'
import { mola } from './molas'

const TEMPO_MS = 1200

// Ação que apaga algo: em vez de perguntar "tem certeza?" num segundo passo, o botão pede
// para ser segurado. Enquanto segura, enche da esquerda para a direita; soltou antes, volta
// com mola e nada acontece; encheu, executa e dá uma tremida curta, como um "feito".
// Teclado: segurar Espaço ou Enter faz o mesmo.
export function SegurarParaConfirmar({
  rotulo,
  aoConfirmar,
  children,
  className,
  disabled,
}: {
  rotulo: string
  aoConfirmar: () => void
  children: ReactNode
  className: string
  disabled?: boolean
}) {
  const progresso = useMotionValue(0)
  const controle = useRef<AnimationPlaybackControls | null>(null)
  const [escopo, animar] = useAnimate<HTMLButtonElement>()
  // Toque rápido (soltou quase sem encher): um balão ensina o gesto.
  const [dica, setDica] = useState(false)
  useEffect(() => {
    if (!dica) return
    const id = setTimeout(() => setDica(false), 1800)
    return () => clearTimeout(id)
  }, [dica])

  function comecar() {
    if (disabled) return
    controle.current?.stop()
    controle.current = animate(progresso, 1, {
      duration: (TEMPO_MS / 1000) * (1 - progresso.get()),
      ease: 'linear',
      onComplete: () => {
        controle.current = null
        if (escopo.current) void animar(escopo.current, { x: [0, -4, 4, -2, 0] }, { duration: 0.3 })
        progresso.jump(0)
        aoConfirmar()
      },
    })
  }

  function soltar() {
    if (!controle.current) return
    if (progresso.get() < 0.25) setDica(true)
    controle.current.stop()
    controle.current = animate(progresso, 0, { ...mola.padrao, onComplete: () => (controle.current = null) })
  }

  return (
    <button
      ref={escopo}
      type="button"
      aria-label={rotulo}
      aria-description="Segure para confirmar"
      title="Segure para confirmar"
      disabled={disabled}
      className={`${className} relative touch-none select-none`}
      onPointerDown={(e) => {
        // Captura o dedo: deslizar um pouco para fora do botão não cancela a confirmação.
        try {
          e.currentTarget.setPointerCapture(e.pointerId)
        } catch {
          // Ponteiro sintético (sem id ativo): segue sem captura.
        }
        comecar()
      }}
      onPointerUp={soltar}
      onPointerCancel={soltar}
      onLostPointerCapture={soltar}
      onKeyDown={(e) => {
        if ((e.key === ' ' || e.key === 'Enter') && !e.repeat) {
          e.preventDefault()
          comecar()
        }
      }}
      onKeyUp={(e) => {
        if (e.key === ' ' || e.key === 'Enter') soltar()
      }}
      onContextMenu={(e) => e.preventDefault()}
    >
      <span aria-hidden="true" className="absolute inset-0 overflow-hidden rounded-[inherit]">
        <motion.span className="absolute inset-0 origin-left bg-[color-mix(in_srgb,var(--color-forca)_28%,transparent)]" style={{ scaleX: progresso }} />
      </span>
      <span className="relative flex items-center justify-center gap-1.5">{children}</span>
      <AnimatePresence>
        {dica && (
          <motion.span
            role="status"
            className="pointer-events-none absolute right-0 bottom-full z-10 mb-2 rounded-lg bg-text px-2.5 py-1.5 text-xs font-semibold whitespace-nowrap text-bg"
            initial={{ opacity: 0, y: 6, scale: 0.9 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={{ opacity: 0, y: 4, scale: 0.95 }}
            transition={mola.elastica}
          >
            Segure para confirmar
          </motion.span>
        )}
      </AnimatePresence>
    </button>
  )
}
