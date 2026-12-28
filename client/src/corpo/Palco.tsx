import { useReducedMotion } from 'motion/react'
import { ScanLine } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { formatarNumero } from '../academia/formato'
import type { Ancora, AnguloCorpo, CenaCorpo, EstiloCorpo } from './cena'
import { INFO, SITIOS, type Sitio, type Valores } from './medidas'
import { carregarModelo, type Modelo } from './modelo'
import enderecoModelo from './modelo/corpo.bin?url'
import { Diferenca } from './Diferenca'

// Etiquetas de cada lado do boneco, de cima para baixo. A direita do corpo fica à esquerda da
// tela, como em quem está de frente para você.
const COLUNAS = {
  esq: ['pescoco', 'peito', 'braco_d', 'antebraco_d', 'quadril', 'coxa_d', 'panturrilha_d'],
  dir: ['ombros', 'braco_e', 'cintura', 'antebraco_e', 'abdomen', 'coxa_e', 'panturrilha_e'],
} as const satisfies Record<string, readonly Sitio[]>

const ladoDe = (s: Sitio) => ((COLUNAS.esq as readonly Sitio[]).includes(s) ? 'esq' : 'dir')

const CHAVE_ESTILO = 'nexus.corpo.estilo.v2'
const ESTILOS: { id: EstiloCorpo; rotulo: string }[] = [
  { id: 'escultura', rotulo: 'Escultura' },
  { id: 'atleta', rotulo: 'Atleta' },
  { id: 'holograma', rotulo: 'Holograma' },
]
const ANGULOS: { id: AnguloCorpo; rotulo: string }[] = [
  { id: 'frente', rotulo: 'Frente' },
  { id: 'lado', rotulo: 'Lado' },
  { id: 'costas', rotulo: 'Costas' },
]

function lerEstilo(): EstiloCorpo {
  try {
    const v = localStorage.getItem(CHAVE_ESTILO)
    if (v === 'escultura' || v === 'atleta' || v === 'holograma') return v
  } catch {
    // armazenamento indisponível
  }
  return 'escultura'
}

// O boneco 3D com as medidas em volta. A cena desenha as fitas; as etiquetas são HTML por
// cima, para o texto ficar nítido, clicável e legível por leitor de tela. A posição delas é
// escrita direto no elemento a cada quadro, sem renderizar o React 60 vezes por segundo.
export default function Palco({
  valores,
  diferencas,
  escolhido,
  comparar = null,
  compararRotulo = null,
  aoEscolher,
  aoFalhar,
  compacto = false,
}: {
  valores: Valores
  diferencas: Partial<Record<Sitio, number>>
  escolhido: Sitio | null
  comparar?: Valores | null
  compararRotulo?: string | null
  aoEscolher: (s: Sitio | null) => void
  aoFalhar: () => void
  // Com o formulário aberto: sem etiquetas, só o boneco.
  compacto?: boolean
}) {
  const parado = Boolean(useReducedMotion())
  const caixa = useRef<HTMLDivElement>(null)
  const tela = useRef<HTMLCanvasElement>(null)
  const etiquetas = useRef<Partial<Record<Sitio, HTMLElement | null>>>({})
  const linhas = useRef<Partial<Record<Sitio, SVGPathElement | null>>>({})
  const alturas = useRef<Partial<Record<Sitio, number>>>({})
  const placa = useRef<HTMLDivElement>(null)
  const cena = useRef<CenaCorpo | null>(null)
  const [estilo, setEstilo] = useState<EstiloCorpo>(lerEstilo)
  const estado = useRef({ valores, escolhido, compacto, aoFalhar, estilo, comparar })
  const [modelo, setModelo] = useState<Modelo | null>(null)

  useEffect(() => {
    estado.current = { valores, escolhido, compacto, aoFalhar, estilo, comparar }
  })

  function posicionar(ancoras: Record<Sitio, Ancora>, revelado: number) {
    const el = caixa.current
    if (!el) return
    const { clientWidth: w, clientHeight: h } = el
    const { escolhido: atual, compacto: semEtiquetas } = estado.current
    for (const lado of ['esq', 'dir'] as const) {
      const lista = COLUNAS[lado]
      const altura = Math.max(...lista.map((s) => etiquetas.current[s]?.offsetHeight ?? 44))
      const passo = Math.min(altura + 3, (h - 16) / lista.length)
      // Cada etiqueta quer ficar na altura da sua fita; quem não cabe é empurrado.
      const ys = espalhar(
        lista.map((s) => (lado === 'esq' ? ancoras[s].esqY : ancoras[s].dirY)),
        passo,
        altura / 2 + 8,
        h - altura / 2 - 8,
      )
      // O boneco respira; a etiqueta não: ela só sai do lugar quando a fita andou de verdade.
      const andou = lista.some((s, i) => Math.abs((alturas.current[s] ?? -99) - ys[i]) > 7)
      lista.forEach((s, i) => {
        if (andou) alturas.current[s] = ys[i]
        else ys[i] = alturas.current[s] ?? ys[i]
        const e = etiquetas.current[s]
        const l = linhas.current[s]
        if (!e || !l) return
        const visivel = !semEtiquetas && !atual && revelado > 0.98 - i * 0.12
        e.style.transform = `translateY(${ys[i] - e.offsetHeight / 2}px)`
        e.style.opacity = visivel ? '1' : '0'
        const [ax, ay] = lado === 'esq' ? [ancoras[s].esqX, ancoras[s].esqY] : [ancoras[s].dirX, ancoras[s].dirY]
        const x0 = lado === 'esq' ? e.offsetLeft + e.offsetWidth + 4 : e.offsetLeft - 4
        const quina = lado === 'esq' ? Math.min(ax, x0 + 14) : Math.max(ax, x0 - 14)
        l.setAttribute('d', `M${x0},${ys[i]} L${quina},${ys[i]} L${ax},${ay}`)
        // Boneco de costas: a parte foi para o outro lado, e a linha cruzaria o corpo.
        const cruzou = lado === 'esq' ? ax > w * 0.56 : ax < w * 0.44
        l.style.opacity = visivel ? (cruzou ? '0.12' : '0.7') : '0'
      })
    }
    if (atual && placa.current) {
      const a = ancoras[atual]
      const larg = placa.current.offsetWidth
      const naDireita = a.dirX + larg + 20 < w || w - a.dirX > a.esqX
      const x = naDireita ? Math.min(a.dirX + 16, w - larg - 8) : Math.max(8, a.esqX - larg - 16)
      const y = Math.min(h - placa.current.offsetHeight - 8, Math.max(8, (naDireita ? a.dirY : a.esqY) - placa.current.offsetHeight - 14))
      placa.current.style.transform = `translate(${x}px, ${y}px)`
    }
  }

  useEffect(() => {
    let vivo = true
    let limpar = () => {}
    Promise.all([carregarModelo(enderecoModelo), import('./cena')])
      .then(([m, { CenaCorpo }]) => {
        if (!vivo || !tela.current || !caixa.current) return
        const el = caixa.current
        const c = new CenaCorpo(tela.current, m, m.ajustar(estado.current.valores), posicionar, parado)
        cena.current = c
        c.mostrar(m.ajustar(estado.current.valores), medidosDe(estado.current.valores))
        c.definirEstilo(estado.current.estilo)
        if (estado.current.comparar) c.definirComparacao(m.ajustar(estado.current.comparar))
        c.escolher(estado.current.escolhido)
        const medir = () => c.redimensionar(el.clientWidth, el.clientHeight, margemDe(el.clientWidth, estado.current.compacto))
        medir()
        const tamanho = new ResizeObserver(medir)
        tamanho.observe(el)
        // Fora da tela, para de desenhar: poupa bateria.
        const vista = new IntersectionObserver(([e]) => c.definirVisivel(e.isIntersecting))
        vista.observe(el)
        const tema = new MutationObserver(() => c.lerCores())
        tema.observe(document.documentElement, { attributes: true, attributeFilter: ['data-tema'] })
        limpar = () => {
          tamanho.disconnect()
          vista.disconnect()
          tema.disconnect()
          c.descartar()
          cena.current = null
        }
        setModelo(m)
      })
      .catch((e: unknown) => {
        console.error('corpo 3D', e)
        if (vivo) estado.current.aoFalhar()
      })
    return () => {
      vivo = false
      limpar()
    }
  }, [parado])

  useEffect(() => {
    if (modelo) cena.current?.mostrar(modelo.ajustar(valores), medidosDe(valores))
  }, [modelo, valores])
  useEffect(() => {
    if (modelo) cena.current?.definirComparacao(comparar ? modelo.ajustar(comparar) : null)
  }, [modelo, comparar])
  useEffect(() => {
    cena.current?.definirEstilo(estilo)
    try {
      localStorage.setItem(CHAVE_ESTILO, estilo)
    } catch {
      // armazenamento indisponível
    }
  }, [estilo])
  useEffect(() => cena.current?.escolher(escolhido), [escolhido])
  useEffect(() => {
    const el = caixa.current
    if (el) cena.current?.redimensionar(el.clientWidth, el.clientHeight, margemDe(el.clientWidth, compacto))
  }, [compacto])

  return (
    <div ref={caixa} className="relative size-full overflow-hidden select-none">
      <canvas
        ref={tela}
        tabIndex={0}
        role="img"
        aria-label="Boneco 3D com as suas medidas. Arraste ou use as setas para girar."
        className="absolute inset-0 size-full cursor-grab touch-pan-y rounded-2xl focus-visible:outline-2 focus-visible:outline-text active:cursor-grabbing"
        onKeyDown={(e) => {
          if (e.key === 'Escape') aoEscolher(null)
          if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return
          e.preventDefault()
          cena.current?.girar(e.key === 'ArrowLeft' ? -0.4 : 0.4)
        }}
      />
      {!modelo && (
        <div role="status" className="absolute inset-0 flex flex-col items-center justify-center gap-3 text-text-muted">
          <ScanLine aria-hidden="true" className="size-8 animate-pulse text-xp" />
          Montando o seu corpo…
        </div>
      )}
      <svg aria-hidden="true" className="pointer-events-none absolute inset-0 size-full">
        {SITIOS.map((s) => (
          <path
            key={s}
            ref={(e) => {
              linhas.current[s] = e
            }}
            fill="none"
            stroke={valores[s] === undefined ? 'var(--color-border)' : 'var(--color-xp)'}
            strokeWidth={1}
            style={{ opacity: 0, transition: 'opacity 300ms ease' }}
          />
        ))}
      </svg>
      {modelo && (
        <ul aria-label="Medidas" inert={compacto || escolhido !== null}>
          {SITIOS.map((s) => (
            <li
              key={s}
              ref={(e) => {
                etiquetas.current[s] = e
              }}
              className={`absolute top-0 w-16 md:w-28 ${ladoDe(s) === 'esq' ? 'left-1.5 md:left-3' : 'right-1.5 md:right-3'}`}
              style={{ opacity: 0, transition: 'opacity 300ms ease' }}
            >
              <button
                type="button"
                onClick={() => aoEscolher(s)}
                aria-label={`${INFO[s].nome}: ${valores[s] === undefined ? 'sem medida' : `${formatarNumero(valores[s])} cm`}`}
                className={`w-full rounded-lg py-0.5 leading-tight hover:bg-surface-2 ${ladoDe(s) === 'esq' ? 'pr-1 text-right' : 'pl-1 text-left'}`}
              >
                <span className="block text-[0.7rem] text-text-muted md:text-xs">{INFO[s].curto}</span>
                {valores[s] === undefined ? (
                  <span className="text-xs text-text-muted">medir</span>
                ) : (
                  <span className={`flex flex-col gap-x-1.5 md:flex-row md:items-baseline ${ladoDe(s) === 'esq' ? 'items-end md:justify-end' : ''}`}>
                    <span className="numero text-base font-semibold md:text-lg">{formatarNumero(valores[s])}</span>
                    <Diferenca valor={diferencas[s]} className="text-[0.7rem] md:text-xs" />
                  </span>
                )}
              </button>
            </li>
          ))}
        </ul>
      )}
      {modelo && !compacto && comparar && (
        <div className="pointer-events-none absolute top-3 left-3 flex items-center gap-2 rounded-full border border-border bg-[color-mix(in_srgb,var(--color-surface)_88%,transparent)] px-3 py-1 text-xs text-text-muted">
          <span aria-hidden="true" className="size-2 rounded-full bg-disciplina" />
          <span>Silhueta: {compararRotulo ?? 'medição anterior'}</span>
        </div>
      )}
      {modelo && !compacto && !escolhido && (
        <div className="absolute inset-x-3 bottom-3 flex flex-wrap items-center justify-center gap-2">
          <div role="group" aria-label="Ângulo da câmera" className="flex rounded-full border border-border bg-[color-mix(in_srgb,var(--color-surface)_88%,transparent)] p-0.5 text-xs">
            {ANGULOS.map((a) => (
              <button
                key={a.id}
                type="button"
                onClick={() => cena.current?.definirAngulo(a.id)}
                className="rounded-full px-2.5 py-1 font-medium text-text-muted hover:bg-surface-2 hover:text-text"
              >
                {a.rotulo}
              </button>
            ))}
          </div>
          <div role="group" aria-label="Estilo do boneco" className="flex rounded-full border border-border bg-[color-mix(in_srgb,var(--color-surface)_88%,transparent)] p-0.5 text-xs">
            {ESTILOS.map((e) => (
              <button
                key={e.id}
                type="button"
                aria-pressed={estilo === e.id}
                onClick={() => setEstilo(e.id)}
                className={`rounded-full px-2.5 py-1 font-medium transition-colors ${
                  estilo === e.id ? 'bg-xp text-bg' : 'text-text-muted hover:bg-surface-2 hover:text-text'
                }`}
              >
                {e.rotulo}
              </button>
            ))}
          </div>
        </div>
      )}
      {escolhido && modelo && (
        <div
          ref={placa}
          className="pointer-events-none absolute top-0 left-0 rounded-xl border border-xp bg-[color-mix(in_srgb,var(--color-surface)_92%,transparent)] px-3 py-1.5"
        >
          <p className="text-xs text-text-muted">{INFO[escolhido].nome}</p>
          <p className="font-display text-2xl leading-tight font-bold">
            {valores[escolhido] === undefined ? '—' : formatarNumero(valores[escolhido])}
            <span className="ml-1 font-sans text-sm font-normal text-text-muted">cm</span>
          </p>
        </div>
      )}
    </div>
  )
}

// Afasta alturas que ficariam uma em cima da outra, na ordem dada. Empurrar só para baixo
// desceria tudo; a média entre empurrar para baixo e para cima centra o grupo nas fitas.
function espalhar(alvos: number[], passo: number, min: number, max: number): number[] {
  const baixo = [...alvos]
  for (let i = 1; i < baixo.length; i++) baixo[i] = Math.max(baixo[i], baixo[i - 1] + passo)
  const cima = [...alvos]
  for (let i = cima.length - 2; i >= 0; i--) cima[i] = Math.min(cima[i], cima[i + 1] - passo)
  const ys = alvos.map((_, i) => (baixo[i] + cima[i]) / 2)
  for (let i = 0; i < ys.length; i++) ys[i] = Math.max(ys[i], min + i * passo)
  for (let i = 0; i < ys.length; i++) ys[i] = Math.min(ys[i], max - (ys.length - 1 - i) * passo)
  return ys
}

const medidosDe = (v: Valores) => SITIOS.filter((s) => v[s] !== undefined)

function margemDe(largura: number, compacto: boolean) {
  if (compacto) return { lado: 12, topo: 10, base: 18 }
  return largura < 640 ? { lado: 62, topo: 14, base: 34 } : { lado: 132, topo: 24, base: 48 }
}
