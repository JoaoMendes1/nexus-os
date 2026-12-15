// @vitest-environment node
// Confere o contraste dos tokens direto no index.css: trocar uma cor que derrube a leitura
// quebra o teste, em vez de passar despercebido.
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

// Lido do disco, e não por import: o plugin do Tailwind transformaria o CSS antes.
const css = readFileSync(new URL('../index.css', import.meta.url), 'utf8')

function bloco(seletor: string): Record<string, string> {
  const inicio = css.indexOf(seletor)
  const fim = css.indexOf('}', inicio)
  const cores: Record<string, string> = {}
  for (const [, nome, hex] of css.slice(inicio, fim).matchAll(/--color-([a-z0-9-]+):\s*(#[0-9a-f]{6})/gi)) {
    cores[nome] = hex
  }
  return cores
}

function luminancia(hex: string) {
  const canais = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255)
  const [r, g, b] = canais.map((c) => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4))
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

function contraste(a: string, b: string) {
  const [claro, escuro] = [luminancia(a), luminancia(b)].sort((x, y) => y - x)
  return (claro + 0.05) / (escuro + 0.05)
}

const temas = {
  claro: bloco('@theme'),
  escuro: bloco("html[data-tema='escuro']"),
}

// Texto corrido precisa de 4,5:1 (WCAG AA) em todo fundo.
const TEXTO = ['text', 'text-muted']
const FUNDOS_TEXTO = ['bg', 'surface', 'surface-2']
// Cores de atributo e XP: 3:1 (WCAG para texto grande, ícone e barra) sobre fundo e cartão.
// Por isso, no tema claro, elas não vão em texto pequeno (docs/DESIGN_TOKENS.md).
const DESTAQUES = ['xp', 'forca', 'disciplina', 'riqueza', 'mente', 'aventura']
const FUNDOS_DESTAQUE = ['bg', 'surface']

describe.each(Object.entries(temas))('tema %s', (_, cores) => {
  it('tem todos os tokens', () => {
    for (const nome of [...TEXTO, ...FUNDOS_TEXTO, ...DESTAQUES]) expect(cores[nome], nome).toBeDefined()
  })

  it.each(TEXTO.flatMap((t) => FUNDOS_TEXTO.map((f) => [t, f])))('%s sobre %s tem 4,5:1', (t, f) => {
    expect(contraste(cores[t], cores[f])).toBeGreaterThanOrEqual(4.5)
  })

  it.each(DESTAQUES.flatMap((d) => FUNDOS_DESTAQUE.map((f) => [d, f])))('%s sobre %s tem 3:1', (d, f) => {
    expect(contraste(cores[d], cores[f])).toBeGreaterThanOrEqual(3)
  })
})
