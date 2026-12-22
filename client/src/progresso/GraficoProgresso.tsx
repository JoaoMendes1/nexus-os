import { useEffect, useRef, useState, type KeyboardEvent, type PointerEvent } from 'react'
import { formatarData, formatarNumero } from '../academia/formato'
import { marcasDoEixo, rotulosDoEixoX } from './escala'

export type Ponto = {
  data: string
  valor: number
  // Texto completo do ponto, para a dica: "42,5 kg × 10".
  detalhe: string
  recorde: boolean
}

const ALTURA = 220
const MARGEM = { topo: 16, direita: 56, base: 28, esquerda: 40 }

// Uma série só (o exercício escolhido), por isso sem legenda: o título do cartão diz o que
// está no gráfico. A tabela de histórico logo abaixo é a versão em texto dos mesmos dados.
export function GraficoProgresso({ pontos, unidade, oQue = 'treinos' }: { pontos: Ponto[]; unidade: string; oQue?: string }) {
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
        `Último: ${formatarNumero(ultimo.valor)} ${unidade}. Use as setas para percorrer.`
      : `Sem ${oQue}`

  const larguraPlot = Math.max(0, largura - MARGEM.esquerda - MARGEM.direita)
  const alturaPlot = ALTURA - MARGEM.topo - MARGEM.base
  const tempos = pontos.map((p) => new Date(p.data).getTime())
  const t0 = Math.min(...tempos)
  const t1 = Math.max(...tempos)
  const xDe = (t: number) => MARGEM.esquerda + (t1 === t0 ? larguraPlot / 2 : ((t - t0) / (t1 - t0)) * larguraPlot)
  const valores = pontos.map((p) => p.valor)
  const marcas = marcasDoEixo(Math.min(...valores), Math.max(...valores))
  const y0 = marcas[0]
  const y1 = marcas[marcas.length - 1]
  const yDe = (v: number) => MARGEM.topo + alturaPlot - ((v - y0) / (y1 - y0)) * alturaPlot

  const xs = tempos.map(xDe)
  const ys = valores.map(yDe)
  const linha = xs.map((x, i) => `${i === 0 ? 'M' : 'L'}${x},${ys[i]}`).join(' ')
  const base = MARGEM.topo + alturaPlot
  const area = `${linha} L${xs[xs.length - 1]},${base} L${xs[0]},${base} Z`
  const comRotulo = rotulosDoEixoX(xs, 48)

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
      className="relative focus:outline-2 focus:outline-text"
      tabIndex={0}
      role="img"
      aria-label={descricao}
      onKeyDown={aoTeclar}
      onBlur={() => setAtivo(null)}
    >
      {largura > 0 && pontos.length > 0 && (
        <svg
          width={largura}
          height={ALTURA}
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
              </text>
            </g>
          ))}
          {comRotulo.map((i) => (
            <text
              key={i}
              x={xs[i]}
              y={ALTURA - 8}
              textAnchor={i === 0 && xs.length > 1 ? 'start' : i === xs.length - 1 && xs.length > 1 ? 'end' : 'middle'}
              className="numero fill-text-muted text-xs"
            >
              {formatarData(pontos[i].data)}
            </text>
          ))}

          <path d={area} fill="color-mix(in srgb, var(--color-forca) 10%, transparent)" />
          <path d={linha} fill="none" stroke="var(--color-forca)" strokeWidth={2} strokeLinejoin="round" strokeLinecap="round" />

          {p && ativo !== null && (
            <line x1={xs[ativo]} x2={xs[ativo]} y1={MARGEM.topo} y2={base} stroke="var(--color-text-muted)" strokeWidth={1} />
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
          <text
            x={xs[xs.length - 1] + 10}
            y={ys[ys.length - 1]}
            dy="0.32em"
            className="numero fill-text text-sm font-semibold"
          >
            {formatarNumero(ultimo.valor)}
          </text>
          {/* Área de toque maior que a linha: o dedo procura a data, não o traço de 2 px. */}
          <rect x={MARGEM.esquerda - 12} y={0} width={larguraPlot + 24} height={ALTURA} fill="transparent" />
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
