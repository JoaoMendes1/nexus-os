import type { PointerEvent } from 'react'

// Passa a posição do cursor para o CSS (--x, --y), para a borda do .cartao-luz acender no
// ponto certo. Só escreve duas variáveis: o React não renderiza nada a cada movimento.
export function seguirCursor(e: PointerEvent<HTMLElement>) {
  if (e.pointerType !== 'mouse') return
  const caixa = e.currentTarget.getBoundingClientRect()
  e.currentTarget.style.setProperty('--x', `${e.clientX - caixa.left}px`)
  e.currentTarget.style.setProperty('--y', `${e.clientY - caixa.top}px`)
}
