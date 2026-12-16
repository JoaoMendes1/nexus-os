import { render, screen, within } from '@testing-library/react'
import { createMemoryRouter, RouterProvider } from 'react-router'
import { describe, expect, it } from 'vitest'
import { ROTAS } from '../../app/rotas'
import { NAVEGACAO } from '../../app/navegacao'


function abrir(caminho: string) {
  render(<RouterProvider router={createMemoryRouter(ROTAS, { initialEntries: [caminho] })} />)
}

describe('Shell', () => {
  it('as duas navegações (celular e telas grandes) têm todas as telas', () => {
    abrir('/')
    const navs = screen.getAllByRole('navigation', { name: 'Navegação principal' })
    expect(navs).toHaveLength(2)
    for (const nav of navs) {
      expect(within(nav).getAllByRole('link')).toHaveLength(NAVEGACAO.length)
    }
  })

  it('marca a tela atual, e só ela', () => {
    abrir('/treino')
    for (const nav of screen.getAllByRole('navigation', { name: 'Navegação principal' })) {
      const atuais = within(nav)
        .getAllByRole('link')
        .filter((link) => link.getAttribute('aria-current') === 'page')
      expect(atuais).toHaveLength(1)
      expect(atuais[0]).toHaveAttribute('href', '/treino')
    }
    expect(screen.getByRole('heading', { level: 1, name: 'Treino' })).toBeInTheDocument()
  })
})
