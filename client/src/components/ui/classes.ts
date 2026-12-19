// Classes de campo e botão usadas em mais de uma tela. Mudou aqui, muda em todas.

export const campo =
  'w-full rounded-xl border border-border bg-surface-2 px-3 py-2.5 text-text placeholder:text-text-muted focus:outline-2 focus:outline-text'

// Botão principal: tecla 3D dourada (base sólida que some ao apertar). Ver .botao-3d no index.css.
export const botao =
  'botao-3d flex w-full items-center justify-center gap-2 rounded-xl bg-xp px-4 py-3 font-semibold text-bg disabled:opacity-60'

export const botaoSecundario =
  'flex items-center justify-center gap-2 rounded-xl border border-border bg-surface-2 px-4 py-3 font-semibold text-text disabled:opacity-60'

// Botão pequeno e quadrado, para os "−" e "+" ao lado dos campos de número.
export const botaoPasso =
  'flex size-12 shrink-0 items-center justify-center rounded-xl border border-border bg-surface-2 text-text disabled:opacity-60'
