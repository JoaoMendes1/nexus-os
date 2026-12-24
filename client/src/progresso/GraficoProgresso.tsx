import { useEffect, useRef, useState, type KeyboardEvent, type PointerEvent } from 'react'
import { formatarData, formatarNumero } from '../academia/formato'
import { marcasDoEixo, rotulosDoEixoX } from './escala'

export type Ponto = {
  data: string
  valor: number
  // Texto completo do ponto, para a dica: "42,5 kg × 10".
  detalhe: string
  recorde: boolean
  // Texto curto em cima do ponto ("20×10"), nos que couberem.
  rotulo?: string
}

const ALTURA_PADRAO = 220
// Largura de "22/12" e de cada letra na fonte do eixo, com respiro.
const LARGURA_DATA = 42
const LARGURA_LETRA = 7.2
// O rótulo do ponto mais alto precisa de lugar acima dele.
const ESPACO_ROTULO = 12
const MARGEM = { topo: 16, direita: 56, base: 28, esquerda: 40 }

// Uma série só (o exercício escolhido), por isso sem legenda: o título do cartão diz o que
// está no gráfico. A tabela de histórico logo abaixo é a versão em texto dos mesmos dados.
export function GraficoProgresso({
  pontos,
  unidade,
  oQue = 'treinos',
  altura = ALTURA_PADRAO,
  formatar = formatarNumero,
}: {
  pontos: Ponto[]
  unidade: string
  oQue?: string
  altura?: number
  formatar?: (v: number) => string
}) {
  const caixa = useRef<HTMLDivElement>(null)
  const [largura, setLargura] = useState(0)
  const [ativo, setAtivo] = useState<number | null>(null)

  useEffect(() => {
    const el = caixa.current
    if (!el) return
    setLargura(el.clientWidth)
    if (typeof ResizeObserver === 'undefined') return
    const obs = new ResizeObserver(([e]) => setLargura(e.contentRect.width))
    obs.observe(el)
    return () => obs.disconnect()
  }, [])

  const ultimo = pontos[pontos.length - 1]
  const descricao =
    pontos.length > 0
      ? `Gráfico de ${pontos.length} ${oQue}, de ${formatarData(pontos[0].data)} a ${formatarData(ultimo.data)}. ` +
        `Último: ${formatar === formatarNumero ? `${formatar(ultimo.valor)} ${unidade}` : formatar(ultimo.valor)}${ultimo.rotulo ? `, ${ultimo.detalhe}` : ''}. Use as setas para percorrer.`
      : `Sem ${oQue}`

  const temRotulo = pontos.some((p) => p.rotulo)
  const larguraPlot = Math.max(0, largura - MARGEM.esquerda - MARGEM.direita)
  const alturaPlot = altura - (temRotulo ? ESPACO_ROTULO : 0) - MARGEM.topo - MARGEM.base
  const tempos = pontos.map((p) => new Date(p.data).getTime())
  const t0 = Math.min(...tempos)
  const t1 = Math.max(...tempos)
  const xDe = (t: number) => MARGEM.esquerda + (t1 === t0 ? larguraPlot / 2 : ((t - t0) / (t1 - t0)) * larguraPlot)
  const valores = pontos.map((p) => p.valor)
  const marcas = marcasDoEixo(Math.min(...valores), Math.max(...valores))
  const y0 = marcas[0]
  const y1 = marcas[marcas.length - 1]
  const topo = MARGEM.topo + (temRotulo ? ESPACO_ROTULO : 0)
  const yDe = (v: number) => topo + alturaPlot - ((v - y0) / (y1 - y0)) * alturaPlot

  const xs = tempos.map(xDe)
  const ys = valores.map(yDe)
  const linha = xs.map((x, i) => `${i === 0 ? 'M' : 'L'}${x},${ys[i]}`).join(' ')
  const base = topo + alturaPlot
  const area = `${linha} L${xs[xs.length - 1]},${base} L${xs[0]},${base} Z`
  const comRotulo = rotulosDoEixoX(xs, LARGURA_DATA)
  const maiorRotulo = Math.max(0, ...pontos.map((p) => p.rotulo?.length ?? 0))
  const pontosComTexto = temRotulo ? rotulosDoEixoX(xs, maiorRotulo * LARGURA_LETRA + 6) : []

  // Ponto mais baixo que os vizinhos: em cima dele passa a linha, então o texto vai embaixo.
  function ehVale(i: number) {
    return i > 0 && i < ys.length - 1 && ys[i] > ys[i - 1] && ys[i] > ys[i + 1] && ys[i] + 24 < base
  }

  function maisProximo(px: number) {
    let melhor = 0
    for (let i = 1; i < xs.length; i++) if (Math.abs(xs[i] - px) < Math.abs(xs[melhor] - px)) melhor = i
    return melhor
  }

  function aoMover(e: PointerEvent<SVGSVGElement>) {
    const r = e.currentTarget.getBoundingClientRect()
    setAtivo(maisProximo(e.clientX - r.left))
  }

  function aoTeclar(e: KeyboardEvent<HTMLDivElement>) {
    if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return
    e.preventDefault()
    const passo = e.key === 'ArrowRight' ? 1 : -1
    setAtivo((a) => Math.min(pontos.length - 1, Math.max(0, (a ?? (passo > 0 ? -1 : pontos.length)) + passo)))
  }

  const p = ativo !== null ? pontos[ativo] : null
  const marcadores = pontos.length <= 40

  return (
    <div
      ref={caixa}
      className="relative focus:outline-none focus-visible:outline-2 focus-visible:outline-text"
      tabIndex={0}
      role="img"
      aria-label={descricao}
      onKeyDown={aoTeclar}
      onBlur={() => setAtivo(null)}
    >
      {largura > 0 && pontos.length > 0 && (
        <svg
          width={largura}
          height={altura}
          className="block touch-pan-y select-none"
          aria-hidden="true"
          onPointerMove={aoMover}
          onPointerDown={aoMover}
          onPointerLeave={() => setAtivo(null)}
        >
          {marcas.map((m) => (
            <g key={m}>
              <line
                x1={MARGEM.esquerda}
                x2={MARGEM.esquerda + larguraPlot}
                y1={yDe(m)}
                y2={yDe(m)}
                stroke="var(--color-border)"
                strokeWidth={1}
              />
              <text x={MARGEM.esquerda - 8} y={yDe(m)} dy="0.32em" textAnchor="end" className="numero fill-text-muted text-xs">
                {formatarNumero(m)}
                {unidade === '%' && '%'}
              </text>
            </g>
          ))}
          {comRotulo.map((i) => (
            <text
              key={i}
              x={xs[i]}
              y={altura - 8}
              textAnchor="middle"
              className="numero fill-text-muted text-xs"
            >
              {formatarData(pontos[i].data)}
            </text>
          ))}

          <path d={area} fill="color-mix(in srgb, var(--color-forca) 10%, transparent)" />
          <path d={linha} fill="none" stroke="var(--color-forca)" strokeWidth={2} strokeLinejoin="round" strokeLinecap="round" />

          {p && ativo !== null && (
            <line x1={xs[ativo]} x2={xs[ativo]} y1={topo} y2={base} stroke="var(--color-text-muted)" strokeWidth={1} />
          )}
          {xs.map((x, i) =>
            marcadores || i === xs.length - 1 || i === ativo ? (
              <circle
                key={i}
                cx={x}
                cy={ys[i]}
                r={i === ativo ? 6 : 4}
                fill="var(--color-forca)"
                stroke="var(--color-surface)"
                strokeWidth={2}
              />
            ) : null,
          )}
          {pontosComTexto.map((i) => (
            // O contorno na cor do cartão separa o texto da linha quando ela passa por trás.
            <text
              key={i}
              x={xs[i]}
              y={ehVale(i) ? ys[i] + 20 : ys[i] - 11}
              textAnchor="middle"
              stroke="var(--color-surface)"
              strokeWidth={4}
              paintOrder="stroke"
              strokeLinejoin="round"
              className="numero fill-text text-xs font-semibold"
            >
              {pontos[i].rotulo}
            </text>
          ))}
          <text
            x={xs[xs.length - 1] + 10}
            y={ys[ys.length - 1]}
            dy="0.32em"
            className="numero fill-text text-sm font-semibold"
          >
            {formatar(ultimo.valor)}
          </text>
          {/* Área de toque maior que a linha: o dedo procura a data, não o traço de 2 px. */}
          <rect x={MARGEM.esquerda - 12} y={0} width={larguraPlot + 24} height={altura} fill="transparent" />
        </svg>
      )}
      {p && ativo !== null && (
        <div
          className="pointer-events-none absolute top-0 z-10 rounded-lg border border-border bg-surface px-3 py-2 text-sm shadow-sm"
          style={{
            left: Math.min(Math.max(xs[ativo] - 80, 0), Math.max(0, largura - 160)),
            width: 160,
          }}
        >
          <p className="text-text-muted">{formatarData(p.data)}</p>
          <p className="numero font-semibold">{p.detalhe}</p>
          {p.recorde && <p className="text-xs text-text-muted">Recorde pessoal</p>}
        </div>
      )}
    </div>
  )
}
