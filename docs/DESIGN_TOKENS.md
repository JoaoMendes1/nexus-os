# 🎨 DESIGN_TOKENS.md — Overworld

> Fonte única de verdade para cores, tipografia, temas e layout por tamanho de tela.

## Identidade

A identidade sai da gamificação, não de app de treino. Cada área da vida é um **atributo de
RPG** com cor própria, e o XP é sempre dourado. A base é quente: papel no tema claro e
tinta no escuro.

## Paleta

Os valores vivem em `client/src/index.css`: o claro no `@theme` (que gera as classes do
Tailwind, como `bg-surface` e `text-forca`) e o escuro em `html[data-tema='escuro']`.

| Token | Classe | Uso | Claro | Escuro |
|---|---|---|---|---|
| `--color-bg` | `bg-bg` | Fundo da tela | #F6F1E7 | #12100E |
| `--color-surface` | `bg-surface` | Cartões | #FFFBF3 | #1C1915 |
| `--color-surface-2` | `bg-surface-2` | Campos, áreas internas, item ativo do menu | #EFE7D8 | #26221C |
| `--color-border` | `border-border` | Linhas e bordas | #DED3C0 | #332E26 |
| `--color-text` | `text-text` | Texto principal | #1E1A15 | #F3EDE2 |
| `--color-text-muted` | `text-text-muted` | Texto secundário | #6B6256 | #A89F90 |
| `--color-xp` | `text-xp` | XP, nível, recompensas | #B7790D | #F2B544 |
| `--color-forca` | `bg-forca` | Academia | #D8461C | #FF6A3D |
| `--color-disciplina` | `bg-disciplina` | Tarefas e hábitos | #1F8A92 | #3FC1C9 |
| `--color-riqueza` | `bg-riqueza` | Finanças | #1F8A55 | #4CD38A |
| `--color-mente` | `bg-mente` | Estudos | #5557D8 | #8B8CFF |
| `--color-aventura` | `bg-aventura` | Viagens e lazer | #C2407F | #F07AB8 |

### Contraste

Conferido por teste (`client/src/tema/contraste.test.ts`), direto no CSS:

- **Texto (`text`, `text-muted`): 4,5:1** sobre `bg`, `surface` e `surface-2`, nos dois temas.
- **Atributos e XP: 3:1** sobre `bg` e `surface`. No tema claro eles ficam entre 3,2:1 e
  5:1, abaixo dos 4,5:1 de texto pequeno. Por isso, **cor de atributo e de XP vai em ícone,
  barra, fundo de selo e número grande, nunca em texto pequeno**; o texto ao lado usa
  `text` ou `text-muted`. No escuro, todos passam de 5,5:1.

## Regras

- **Componente nunca usa cor fixa,** só token. Trocar de tema é trocar o conjunto de
  valores; nenhum componente sabe que temas existem.
- **O hex existe só no bloco onde é definido.** Opacidade usa
  `color-mix(in srgb, var(--token) N%, transparent)`, nunca `rgba()` com os canais à mão.
- **Cor da linguagem de design vai no `@theme`** do Tailwind (gera utilitário); cor
  decorativa (ponta de gradiente) vai no `:root`.
- **Exceção deliberada:** as cores de barra do sistema no manifest do PWA
  (`client/vite.config.ts`) são literais, porque o manifest não lê CSS.
- **Cada atributo tem uma cor só,** em qualquer tela. O XP é sempre `--xp`.
- **Classe do Tailwind nunca é montada por interpolação:** o Tailwind só gera a classe cujo
  nome aparece inteiro no código.
- **Tema:** segue o sistema por padrão (`prefers-color-scheme`) e pode ser fixado em
  Ajustes. A escolha fica no `localStorage` (`tema`), e um script no `index.html` aplica o
  tema antes de a página aparecer, para não piscar.
- **Animação** só em `opacity` e `transform`, desligada com `prefers-reduced-motion`.

## Tipografia

| Fonte | Uso |
|---|---|
| Chakra Petch | Títulos e números grandes (nível, XP), ar de HUD de jogo |
| IBM Plex Sans | Texto, botões, títulos de seção |
| JetBrains Mono, com `tabular-nums` | Cargas, reps, timer, XP em linha |

As fontes são servidas pelo próprio app (pacotes `@fontsource`, em `client/src/fontes.css`),
sem pedido a terceiros. Números usam a classe `numero` (mono com `tabular-nums`).

## Telas grandes

| Largura | Navegação | Conteúdo |
|---|---|---|
| Até 640 px (celular) | Barra inferior | Uma coluna |
| 640 a 1024 px (tablet) | Trilho lateral com ícones | Uma ou duas colunas |
| Acima de 1024 px (notebook, PC) | Menu lateral com nomes | Duas ou três colunas |
