# 🎨 DESIGN_TOKENS.md — Overworld

> Fonte única de verdade para cores, tipografia, temas e layout por tamanho de tela.

## Identidade

A identidade sai da gamificação, não de app de treino. Cada área da vida é um **atributo de
RPG** com cor própria, e o XP é sempre dourado. A base é quente: papel no tema claro e
tinta no escuro.

## Paleta

| Token | Uso | Claro | Escuro |
|---|---|---|---|
| `--bg` | Fundo da tela | #F6F1E7 | #12100E |
| `--surface` | Cartões | #FFFBF3 | #1C1915 |
| `--surface-2` | Campos, áreas internas | #EFE7D8 | #26221C |
| `--border` | Linhas e bordas | #DED3C0 | #332E26 |
| `--text` | Texto principal | #1E1A15 | #F3EDE2 |
| `--text-muted` | Texto secundário | #6B6256 | #A89F90 |
| `--xp` | XP, nível, recompensas | #B7790D | #F2B544 |
| `--attr-forca` | Academia | #D8461C | #FF6A3D |
| `--attr-disciplina` | Tarefas e hábitos | #1F8A92 | #3FC1C9 |
| `--attr-riqueza` | Finanças | #1F8A55 | #4CD38A |
| `--attr-mente` | Estudos | #5557D8 | #8B8CFF |
| `--attr-aventura` | Viagens e lazer | #C2407F | #F07AB8 |

Os valores claros são mais escuros para manter contraste mínimo de 4,5:1 sobre o fundo de
papel.

## Regras

- **Componente nunca usa cor fixa,** só token. Trocar de tema é trocar o conjunto de
  valores; nenhum componente sabe que temas existem.
- **O hex existe só no bloco onde é definido.** Opacidade usa
  `color-mix(in srgb, var(--token) N%, transparent)`, nunca `rgba()` com os canais à mão.
- **Cor da linguagem de design vai no `@theme`** do Tailwind (gera utilitário); cor
  decorativa (ponta de gradiente) vai no `:root`.
- **Cada atributo tem uma cor só,** em qualquer tela. O XP é sempre `--xp`.
- **Classe do Tailwind nunca é montada por interpolação:** o Tailwind só gera a classe cujo
  nome aparece inteiro no código.
- **Tema:** segue o sistema por padrão (`prefers-color-scheme`) e pode ser fixado nas
  configurações.
- **Animação** só em `opacity` e `transform`, desligada com `prefers-reduced-motion`.

## Tipografia

| Fonte | Uso |
|---|---|
| Chakra Petch | Títulos e números grandes (nível, XP), ar de HUD de jogo |
| IBM Plex Sans | Texto, botões, títulos de seção |
| JetBrains Mono, com `tabular-nums` | Cargas, reps, timer, XP em linha |

As fontes são servidas pelo próprio app (pacotes `@fontsource`), sem pedido a terceiros.

## Telas grandes

| Largura | Navegação | Conteúdo |
|---|---|---|
| Até 640 px (celular) | Barra inferior | Uma coluna |
| 640 a 1024 px (tablet) | Trilho lateral com ícones | Uma ou duas colunas |
| Acima de 1024 px (notebook, PC) | Menu lateral com nomes | Duas ou três colunas |
