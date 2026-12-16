import { describe, expect, it } from 'vitest'
import { aplicarTema, lerPreferencia, resolverTema } from './tema'

const storage = (valor: string | null) => ({ getItem: () => valor })

describe('lerPreferencia', () => {
  it('devolve o que foi salvo', () => {
    expect(lerPreferencia(storage('escuro'))).toBe('escuro')
    expect(lerPreferencia(storage('claro'))).toBe('claro')
  })

  it('volta para "sistema" com valor ausente ou estranho', () => {
    expect(lerPreferencia(storage(null))).toBe('sistema')
    expect(lerPreferencia(storage('roxo'))).toBe('sistema')
  })

  it('volta para "sistema" quando o localStorage está bloqueado', () => {
    const bloqueado = {
      getItem: () => {
        throw new Error('SecurityError')
      },
    }
    expect(lerPreferencia(bloqueado)).toBe('sistema')
  })
})

describe('resolverTema', () => {
  it('"sistema" segue o aparelho', () => {
    expect(resolverTema('sistema', true)).toBe('escuro')
    expect(resolverTema('sistema', false)).toBe('claro')
  })

  it('preferência fixa ignora o aparelho', () => {
    expect(resolverTema('claro', true)).toBe('claro')
    expect(resolverTema('escuro', false)).toBe('escuro')
  })
})

it('aplicarTema grava no data-tema', () => {
  const raiz = document.createElement('html')
  aplicarTema(raiz, 'escuro')
  expect(raiz.dataset.tema).toBe('escuro')
})
