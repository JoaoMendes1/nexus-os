import { AnimatePresence, motion, useAnimate } from 'motion/react'
import { useEffect, type ReactNode } from 'react'
import { mola } from './molas'

import type { EstadoAcao } from './useAcao'

// Botão que mostra o próprio resultado, sem spinner solto nem aviso em outro lugar: enquanto
// envia, uma faixa corre por dentro; deu certo, fica verde com o "check" sendo desenhado;
// deu erro, treme e volta. O nome acessível é sempre o `rotulo`, para o leitor de tela (e os
// testes) não ouvirem "Salvo" no lugar de "Salvar série 2".
//
// Não há porcentagem: um POST pequeno não informa progresso, e um número inventado mentiria.
// O botão também não encolhe: na academia, o alvo do dedo não pode mudar de lugar.
export function BotaoAcao({
  rotulo,
  icone,
  estado,
  textoOk = 'Salvo',
  className,
  disabled,
  type = 'submit',
  onClick,
}: {
  rotulo: string
  icone?: ReactNode
  estado: EstadoAcao
  textoOk?: string
  className: string
  disabled?: boolean
  type?: 'submit' | 'button'
  onClick?: () => void
}) {
  const [escopo, animar] = useAnimate<HTMLButtonElement>()

  useEffect(() => {
    if (estado === 'erro' && escopo.current) {
      void animar(escopo.current, { x: [0, -8, 8, -5, 5, -2, 0] }, { duration: 0.4 })
    }
  }, [estado, animar, escopo])

  const ok = estado === 'ok'
  return (
    <button
      ref={escopo}
      type={type}
      aria-label={rotulo}
      aria-busy={estado === 'enviando'}
      disabled={disabled || estado === 'enviando'}
      onClick={onClick}
      data-estado={estado}
      className={`${className} relative overflow-hidden ${ok ? 'botao-ok' : ''}`}
    >
      {estado === 'enviando' && <span aria-hidden="true" className="faixa-enviando" />}
      <AnimatePresence mode="popLayout" initial={false}>
        {ok ? (
          <motion.span
            key="ok"
            className="relative flex items-center gap-2"
            initial={{ opacity: 0, scale: 0.6 }}
            animate={{ opacity: 1, scale: 1 }}
            exit={{ opacity: 0, scale: 0.8 }}
            transition={mola.elastica}
          >
            <CheckDesenhado />
            {textoOk}
          </motion.span>
        ) : (
          <motion.span
            key="rotulo"
            className="relative flex items-center gap-2"
            initial={{ opacity: 0, y: 6 }}
            animate={{ opacity: estado === 'enviando' ? 0.55 : 1, y: 0 }}
            exit={{ opacity: 0, y: -6 }}
            transition={mola.padrao}
          >
            {icone}
            {rotulo}
          </motion.span>
        )}
      </AnimatePresence>
    </button>
  )
}

// "Check" desenhado traço a traço (o comprimento do caminho vai de 0 a 1).
export function CheckDesenhado({ className = 'size-5' }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" className={className} fill="none" stroke="currentColor" strokeWidth={3} strokeLinecap="round" strokeLinejoin="round">
      <motion.path d="M5 12.5l4.5 4.5L19 7.5" initial={{ pathLength: 0 }} animate={{ pathLength: 1 }} transition={{ duration: 0.35, ease: 'easeOut', delay: 0.08 }} />
    </svg>
  )
}
