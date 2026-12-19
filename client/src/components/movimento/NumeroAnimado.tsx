import { animate, MotionGlobalConfig, useReducedMotion } from 'motion/react'
import { useLayoutEffect, useRef } from 'react'
import { SAIDA_EXPO } from './molas'

const formato = new Intl.NumberFormat('pt-BR')
const formatar = (v: number) => formato.format(Math.round(v))

// Número que conta até o valor (XP, nível, totais). Na primeira vez sai do zero; depois, do
// valor anterior. Cada quadro escreve direto no texto do elemento: o React não renderiza 60
// vezes por segundo, e o valor final é o que o React já pôs na tela.
export function NumeroAnimado({ valor, className }: { valor: number; className?: string }) {
  const reduzido = useReducedMotion()
  const instantaneo = Boolean(reduzido) || MotionGlobalConfig.skipAnimations === true
  const elemento = useRef<HTMLSpanElement>(null)
  const anterior = useRef(instantaneo ? valor : 0)

  useLayoutEffect(() => {
    const el = elemento.current
    if (!el || instantaneo || anterior.current === valor) {
      anterior.current = valor
      return
    }
    el.textContent = formatar(anterior.current)
    const controle = animate(anterior.current, valor, {
      duration: 1.1,
      ease: SAIDA_EXPO,
      onUpdate: (v) => {
        anterior.current = v
        el.textContent = formatar(v)
      },
    })
    return () => controle.stop()
  }, [valor, instantaneo])

  return (
    <span ref={elemento} className={className}>
      {formatar(valor)}
    </span>
  )
}
