import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { useDescanso } from './descanso'

let agora = 1_000_000
const relogio = () => agora

beforeEach(() => {
  localStorage.clear()
  vi.useFakeTimers()
})
afterEach(() => vi.useRealTimers())

it('conta pelo horário de término e sobrevive a recarregar a página', () => {
  const { result, unmount } = renderHook(() => useDescanso(relogio))
  act(() => result.current.iniciar(90))
  expect(result.current.ativo).toBe(true)

  agora += 30_000
  act(() => vi.advanceTimersByTime(300))
  expect(Math.round(result.current.restante)).toBe(60)

  // Recarregou (ou a tela bloqueou): o timer continua de onde o relógio diz.
  unmount()
  agora += 20_000
  const depois = renderHook(() => useDescanso(relogio))
  expect(Math.round(depois.result.current.restante)).toBe(40)

  act(() => depois.result.current.ajustar(15))
  expect(Math.round(depois.result.current.restante)).toBe(55)

  agora += 60_000
  act(() => vi.advanceTimersByTime(300))
  expect(depois.result.current.ativo).toBe(false)
  expect(localStorage.getItem('descanso')).toBeNull()
})

it('pular encerra na hora', () => {
  const { result } = renderHook(() => useDescanso(relogio))
  act(() => result.current.iniciar(60))
  act(() => result.current.parar())
  expect(result.current.ativo).toBe(false)
})
