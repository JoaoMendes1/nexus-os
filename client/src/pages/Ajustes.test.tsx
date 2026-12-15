import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, expect, it, vi } from 'vitest'
import { Ajustes } from './Ajustes'

beforeEach(() => {
  localStorage.clear()
  vi.stubGlobal('matchMedia', () => ({
    matches: false,
    addEventListener: () => {},
    removeEventListener: () => {},
  }))
})

it('escolher "Escuro" aplica e guarda o tema', () => {
  render(<Ajustes />)
  fireEvent.click(screen.getByRole('radio', { name: 'Escuro' }))
  expect(document.documentElement.dataset.tema).toBe('escuro')
  expect(localStorage.getItem('tema')).toBe('escuro')
  expect(screen.getByRole('radio', { name: 'Escuro' })).toHaveAttribute('aria-checked', 'true')
})

it('voltar para "Sistema" esquece a escolha e segue o aparelho', () => {
  localStorage.setItem('tema', 'escuro')
  render(<Ajustes />)
  fireEvent.click(screen.getByRole('radio', { name: 'Sistema' }))
  expect(localStorage.getItem('tema')).toBeNull()
  expect(document.documentElement.dataset.tema).toBe('claro')
})
