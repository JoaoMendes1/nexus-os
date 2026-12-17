import { fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { beforeEach, expect, it, vi } from 'vitest'
import { SessaoContext } from '../auth/sessao'
import { Ajustes } from './Ajustes'

const sair = vi.fn(async () => {})

function renderizar() {
  render(
    <SessaoContext.Provider value={{ estado: 'dentro', usuario: { id: '1', nome: 'João' }, sair }}>
      <MemoryRouter>
        <Ajustes />
      </MemoryRouter>
    </SessaoContext.Provider>,
  )
}

beforeEach(() => {
  localStorage.clear()
  vi.stubGlobal('matchMedia', () => ({
    matches: false,
    addEventListener: () => {},
    removeEventListener: () => {},
  }))
})

it('escolher "Escuro" aplica e guarda o tema', () => {
  renderizar()
  fireEvent.click(screen.getByRole('radio', { name: 'Escuro' }))
  expect(document.documentElement.dataset.tema).toBe('escuro')
  expect(localStorage.getItem('tema')).toBe('escuro')
  expect(screen.getByRole('radio', { name: 'Escuro' })).toHaveAttribute('aria-checked', 'true')
})

it('voltar para "Sistema" esquece a escolha e segue o aparelho', () => {
  localStorage.setItem('tema', 'escuro')
  renderizar()
  fireEvent.click(screen.getByRole('radio', { name: 'Sistema' }))
  expect(localStorage.getItem('tema')).toBeNull()
  expect(document.documentElement.dataset.tema).toBe('claro')
})

it('mostra quem está logado e sai pelo botão', () => {
  renderizar()
  expect(screen.getByText('João')).toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: 'Sair' }))
  expect(sair).toHaveBeenCalled()
})
