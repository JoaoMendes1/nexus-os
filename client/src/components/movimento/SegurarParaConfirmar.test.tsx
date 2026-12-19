import { fireEvent, render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { SegurarParaConfirmar } from './SegurarParaConfirmar'

function montar(disabled = false) {
  const aoConfirmar = vi.fn()
  render(
    <SegurarParaConfirmar rotulo="Apagar série" aoConfirmar={aoConfirmar} className="" disabled={disabled}>
      Segure para apagar
    </SegurarParaConfirmar>,
  )
  return { aoConfirmar, botao: screen.getByRole('button', { name: 'Apagar série' }) }
}

it('toque rápido não confirma', () => {
  const { aoConfirmar, botao } = montar()
  fireEvent.click(botao)
  expect(aoConfirmar).not.toHaveBeenCalled()
})

it('segurar confirma, pelo dedo ou pelo teclado', async () => {
  const { aoConfirmar, botao } = montar()
  fireEvent.pointerDown(botao)
  await vi.waitFor(() => expect(aoConfirmar).toHaveBeenCalledTimes(1))
  fireEvent.keyDown(botao, { key: ' ' })
  await vi.waitFor(() => expect(aoConfirmar).toHaveBeenCalledTimes(2))
})

it('desligado não confirma', async () => {
  const { aoConfirmar, botao } = montar(true)
  fireEvent.pointerDown(botao)
  await new Promise((r) => setTimeout(r, 50))
  expect(aoConfirmar).not.toHaveBeenCalled()
})
