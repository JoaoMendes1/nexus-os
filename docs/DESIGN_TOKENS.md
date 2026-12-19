# 🎨 DESIGN_TOKENS.md — NexusOS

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
| `--color-xp` | `text-xp` | XP, nível, recompensas | #8F5E0A | #F2B544 |
| `--color-forca` | `bg-forca` | Academia | #BA3C18 | #FF6A3D |
| `--color-disciplina` | `bg-disciplina` | Tarefas e hábitos | #1A7379 | #3FC1C9 |
| `--color-riqueza` | `bg-riqueza` | Finanças | #1B7749 | #4CD38A |
| `--color-mente` | `bg-mente` | Estudos | #5557D8 | #8B8CFF |
| `--color-aventura` | `bg-aventura` | Viagens e lazer | #B43975 | #F07AB8 |

### Contraste

Conferido por teste (`client/src/tema/contraste.test.ts`), direto no CSS:

- **Texto, atributos e XP: 4,5:1** (WCAG AA para texto) sobre `bg`, `surface` e `surface-2`,
  nos dois temas. Cor de atributo pode ir em texto pequeno.
- Os tons claros de XP, Força, Disciplina, Riqueza e Aventura foram escurecidos em 15/12/2026:
  os da proposta inicial ficavam entre 3:1 e 4,5:1, abaixo do mínimo para texto.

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
- **Animação** só em `opacity` e `transform` (mais um blur curto na entrada), desligada com
  `prefers-reduced-motion`. Regras em "Movimento", abaixo.

## Tipografia

| Fonte | Uso |
|---|---|
| Chakra Petch | Títulos e números grandes (nível, XP), ar de HUD de jogo |
| IBM Plex Sans | Texto, botões, títulos de seção |
| JetBrains Mono, com `tabular-nums` | Cargas, reps, timer, XP em linha |

As fontes são servidas pelo próprio app (pacotes `@fontsource`, em `client/src/fontes.css`),
sem pedido a terceiros. Números usam a classe `numero` (mono com `tabular-nums`).

## Raio

Em escala, e o elemento de dentro sempre com raio menor que o de fora: botão e campo 12 px
(`rounded-xl`), cartão 20 px (`rounded-2xl`, redefinido no `@theme`), painel 28 px
(`rounded-3xl`), etiqueta redonda `rounded-full`.

## Telas grandes

| Largura | Navegação | Conteúdo |
|---|---|---|
| Até 640 px (celular) | Barra inferior | Uma coluna |
| 640 a 1024 px (tablet) | Trilho lateral com ícones | Uma ou duas colunas |
| Acima de 1024 px (notebook, PC) | Menu lateral com nomes | Duas ou três colunas |

## Movimento

Peças em `client/src/components/movimento/` e classes em `client/src/index.css`.

| Peça | Onde | Como |
|---|---|---|
| Molas (`molas.ts`) | Tudo que usa `motion` | `padrao` 400/32, `deslize` 500/38 (abas), `elastica` 500/15 (ícone que liga). Em CSS, `--mola` (`linear()`) |
| Toque físico | Todo `button` e `a` | Afunda para 97% no toque, volta com mola. Só CSS: responde antes do JavaScript |
| Botão 3D (`.botao-3d`) | Botão principal (`botao` em `classes.ts`) | Base sólida `--color-xp-base`; apertou, desce 4 px e a base some. No mouse, brilho dourado, nunca sombra preta |
| `IndicadorAtivo` | Menu lateral e inferior, tema, meta semanal, plano, treino do plano, grupo muscular | Fundo do item ativo com `layoutId`: desliza, nunca teleporta |
| `NumeroAnimado` | Nível, XP, "+N XP" do treino | Conta do valor anterior (0 na primeira vez) com curva out expo |
| `BotaoAcao` + `useAcao` | Salvar série, salvar treino | Faixa correndo enquanto envia, verde com check desenhado quando salva, tremida no erro. Nome acessível fixo. Sem porcentagem (um POST não informa progresso) e sem encolher (o alvo do dedo não muda de lugar) |
| `SegurarParaConfirmar` | Apagar série, remover do plano, apagar atividade, revogar token | Segurar 1,2 s (dedo, mouse, Espaço ou Enter). Toque rápido mostra o balão "Segure para confirmar" |
| `Esqueleto` | Início e Treino carregando | Forma do conteúdo com brilho diagonal; leitor de tela ouve "Carregando…" |
| `.cascata`, `.entrar-pagina`, `.entrar-linha` | Blocos do Início e do Treino, troca de tela, série nova | Sobe 12 px e sai do borrado; na cascata, 50 ms entre blocos |
| `.cartao-luz` + `seguirCursor` | Atalhos do Início | Só com mouse: sobe 4 px, sombra dourada difusa, borda acende onde o cursor está |
| Painel (`SeletorExercicio`) | Adicionar ou trocar exercício | Fundo escurece e desfoca; painel sobe com mola e desce ao fechar (`AnimatePresence` em quem abre) |
| `<details>` | Ajustes | Altura animada onde o navegador permite (`interpolate-size`), seta gira 180° |
| `[role='alert']` | Todo aviso de erro | Chega deslizando e treme uma vez |

Regras:

- **Mola, não duração fixa,** em tudo que se move por causa do usuário.
- **Animação nunca segura o clique:** o botão aceita outro toque enquanto mostra "salvo".
- **Celular:** sem efeito de mouse (luz na borda, subir no hover). Toque, cascata e esqueleto ficam.
- **Reduzir movimento:** `MotionConfig reducedMotion="user"` no `App.tsx` e a regra no fim do
  `index.css` desligam deslocamento, escala e contagem.
- **Teste:** `MotionGlobalConfig.skipAnimations` no `src/test/setup.ts`; segurar é instantâneo.
