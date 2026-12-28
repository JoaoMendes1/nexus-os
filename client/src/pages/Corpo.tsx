import { ChevronLeft, ChevronRight, Layers, Pause, PencilLine, Play, Ruler, Trash2 } from 'lucide-react'
import { lazy, Suspense, useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { dataRelativa, formatarNumero, lerDia } from '../academia/formato'
import { ErroApi } from '../api/cliente'
import { SegurarParaConfirmar } from '../components/movimento/SegurarParaConfirmar'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { Cartao } from '../components/ui/Cartao'
import { botao, botaoSecundario } from '../components/ui/classes'
import { corpo } from '../corpo/api'
import { Diferenca } from '../corpo/Diferenca'
import { FormMedidas } from '../corpo/FormMedidas'
import { GRUPOS_DO_FORMULARIO, historicoDe, INFO, SITIOS, valoresAte, variacao, type Medida, type Registro, type Sitio, type Valores } from '../corpo/medidas'
import { calcularMetricas } from '../corpo/metricas'
import { GraficoProgresso } from '../progresso/GraficoProgresso'

// O 3D (three.js e o modelo) só é baixado por quem abre esta tela.
const Palco = lazy(() => import('../corpo/Palco'))

const ehSitio = (m: Medida | null): m is Sitio => m !== null && (SITIOS as readonly string[]).includes(m)
const TEMPO_POR_DIA_MS = 1500

function hojeLocal(): string {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

const porExtenso = (dia: string) => lerDia(dia).toLocaleDateString('pt-BR', { day: 'numeric', month: 'long', year: 'numeric' })
const curtoDia = (dia: string) => lerDia(dia).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })

// Data mais recente em que uma medida específica foi registrada, até `dia`.
function dataDaMedida(registros: Registro[], medida: Medida, dia: string): string | null {
  const h = historicoDe(registros, medida).filter((p) => p.data <= dia)
  return h.at(-1)?.data ?? null
}

// As medidas do corpo num boneco 3D que toma a forma delas. Tocar numa medida aproxima o
// boneco e mostra a evolução; a linha do tempo mostra o corpo em cada dia medido.
export function Corpo() {
  const [registros, setRegistros] = useState<Registro[] | null>(null)
  const [erro, setErro] = useState(false)
  const [sem3d, setSem3d] = useState(false)
  const [escolhida, setEscolhida] = useState<Medida | null>(null)
  const [medindo, setMedindo] = useState(false)
  const [previa, setPrevia] = useState<Valores>({})
  // Posição na linha do tempo; nulo é o dia mais recente.
  const [posicao, setPosicao] = useState<number | null>(null)
  const topo = useRef<HTMLDivElement>(null)
  const [tocando, setTocando] = useState(false)
  const [comparando, setComparando] = useState(false)

  useEffect(() => {
    corpo
      .registros()
      .then(setRegistros)
      .catch(() => setErro(true))
  }, [])

  const lista = useMemo(() => registros ?? [], [registros])
  const ultima = lista.length - 1
  const indice = Math.min(posicao ?? ultima, ultima)
  const dia = lista[indice]?.data ?? hojeLocal()

  // Toca a evolução: um dia medido por vez, até o último.
  useEffect(() => {
    if (!tocando) return
    const id = setTimeout(() => {
      if (indice >= ultima) setTocando(false)
      else setPosicao(indice + 1)
    }, TEMPO_POR_DIA_MS)
    return () => clearTimeout(id)
  }, [tocando, indice, ultima])

  const doDia = useMemo(() => valoresAte(lista, dia), [lista, dia])
  const valores = useMemo(() => (medindo ? { ...valoresAte(lista, hojeLocal()), ...previa } : doDia), [medindo, lista, previa, doDia])
  const valoresInicio = useMemo(() => (lista.length > 1 ? valoresAte(lista, lista[0].data) : null), [lista])
  const compararAtivo = !medindo && comparando && indice > 0 && valoresInicio !== null
  const diferencas = useMemo(
    () => Object.fromEntries(SITIOS.map((s) => [s, variacao(lista, s, dia)?.delta])) as Partial<Record<Sitio, number>>,
    [lista, dia],
  )

  const abrirFormulario = useCallback((m: Medida | null) => {
    setTocando(false)
    setPosicao(null)
    setPrevia({})
    setEscolhida(m)
    setMedindo(true)
  }, [])
  const fecharFormulario = () => {
    setMedindo(false)
    setPrevia({})
    setEscolhida(null)
  }

  async function salvar(data: string, novos: Partial<Record<Medida, number | null>>): Promise<string | null> {
    try {
      const r = await corpo.salvar(data, novos)
      setRegistros(r)
      // Fecha depois de o botão mostrar "Salvo".
      setTimeout(() => {
        fecharFormulario()
        setPosicao(r.findIndex((x) => x.data === data))
        // O formulário é comprido: volta para o boneco, que é onde a mudança aparece.
        topo.current?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
      }, 700)
      return null
    } catch (e) {
      return e instanceof ErroApi ? e.message : 'Sem conexão. As medidas continuam aqui; tente de novo.'
    }
  }

  async function apagarDia() {
    try {
      setRegistros(await corpo.apagarDia(dia))
      setPosicao(null)
    } catch {
      setErro(true)
    }
  }

  if (erro) return <Pagina><p role="alert">Não foi possível carregar as medidas. Recarregue a página.</p></Pagina>
  if (registros === null) return <Pagina><p className="text-text-muted">Carregando…</p></Pagina>

  const vazio = lista.length === 0
  const sitio = ehSitio(escolhida) ? escolhida : null

  return (
    <Pagina
      acao={
        !medindo && !vazio && (
          <button type="button" onClick={() => abrirFormulario(null)} className={`${botao} sm:w-auto`}>
            <Ruler aria-hidden="true" className="size-5" /> Registrar medidas
          </button>
        )
      }
    >
      <div ref={topo} className="grid scroll-mt-4 items-start gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,24rem)]">
        {!sem3d && (
          <div className={`lg:sticky lg:top-6 ${medindo ? 'sticky top-0 z-10 -mx-4 bg-bg px-4 sm:static sm:mx-0 sm:p-0' : ''}`}>
            <section
              aria-label="Seu corpo em 3D"
              className="overflow-hidden rounded-2xl border border-border bg-[radial-gradient(ellipse_at_50%_35%,color-mix(in_srgb,var(--color-xp)_9%,var(--color-surface)),var(--color-surface)_70%)]"
            >
              <div className={medindo ? 'h-[34svh] min-h-56 lg:h-[min(76svh,50rem)]' : 'h-[min(64svh,42rem)] min-h-108 lg:h-[min(76svh,50rem)]'}>
                <Suspense fallback={null}>
                  <Palco
                    valores={valores}
                    diferencas={diferencas}
                    escolhido={sitio}
                    comparar={compararAtivo ? valoresInicio : null}
                    compararRotulo={compararAtivo ? porExtenso(lista[0].data) : null}
                    aoEscolher={(s) => (s && valores[s] === undefined ? abrirFormulario(s) : setEscolhida(s))}
                    aoFalhar={() => setSem3d(true)}
                    compacto={medindo}
                  />
                </Suspense>
              </div>
              {!medindo && lista.length === 1 && (
                <div className="flex flex-wrap items-center justify-between gap-2 border-t border-border px-4 py-3 text-sm">
                  <span>
                    Medição de <strong>{porExtenso(lista[0].data)}</strong>
                  </span>
                  <span className="text-xs text-text-muted">Registre outra data para acompanhar a evolução</span>
                </div>
              )}
              {!medindo && lista.length > 1 && (
                <LinhaDoTempo
                  registros={lista}
                  indice={indice}
                  tocando={tocando}
                  comparando={comparando && indice > 0}
                  aoAlternarComparar={() => setComparando((v) => !v)}
                  aoMudar={(i) => {
                    setTocando(false)
                    setPosicao(i)
                  }}
                  aoTocar={() => {
                    if (!tocando && indice >= ultima) setPosicao(0)
                    setTocando(!tocando)
                  }}
                />
              )}
            </section>
          </div>
        )}

        <div className="flex min-w-0 flex-col gap-4">
          {sem3d && (
            <p className="text-sm text-text-muted">O boneco 3D não abriu neste aparelho. As medidas continuam funcionando abaixo.</p>
          )}
          {medindo ? (
            <Cartao titulo="Registrar medidas">
              <FormMedidas
                registros={lista}
                hoje={hojeLocal()}
                inicial={escolhida}
                aoFocar={setEscolhida}
                aoPrever={setPrevia}
                aoSalvar={salvar}
                aoFechar={fecharFormulario}
              />
            </Cartao>
          ) : vazio ? (
            <Cartao destaque>
              <h2 className="font-display text-xl font-bold">Este boneco vai ficar com o seu corpo</h2>
              <p className="mt-2 text-text-muted">
                Pegue uma fita métrica e registre as medidas. O boneco toma a forma delas e, a cada nova medição, mostra o que mudou.
              </p>
              <button type="button" onClick={() => abrirFormulario('peso')} className={`${botao} mt-4`}>
                <Ruler aria-hidden="true" className="size-5" /> Tirar minhas medidas
              </button>
            </Cartao>
          ) : escolhida ? (
            <Detalhe
              medida={escolhida}
              registros={lista}
              dia={dia}
              aoVoltar={() => setEscolhida(null)}
              aoMedir={() => abrirFormulario(escolhida)}
              aoTrocar={setEscolhida}
            />
          ) : (
            <Resumo registros={lista} dia={dia} valores={doDia} aoEscolher={(m) => (doDia[m] === undefined ? abrirFormulario(m) : setEscolhida(m))} aoApagar={() => void apagarDia()} />
          )}
        </div>
      </div>
    </Pagina>
  )
}

function Pagina({ children, acao }: { children: ReactNode; acao?: ReactNode }) {
  return (
    <>
      <CabecalhoPagina titulo="Corpo" subtitulo="Suas medidas e como elas mudam" acao={acao} />
      {children}
    </>
  )
}

function LinhaDoTempo({
  registros,
  indice,
  tocando,
  comparando,
  aoAlternarComparar,
  aoMudar,
  aoTocar,
}: {
  registros: Registro[]
  indice: number
  tocando: boolean
  comparando: boolean
  aoAlternarComparar: () => void
  aoMudar: (i: number) => void
  aoTocar: () => void
}) {
  return (
    <div className="flex flex-wrap items-center gap-3 border-t border-border px-4 py-3 pr-20 sm:pr-4">
      <button
        type="button"
        onClick={aoTocar}
        aria-label={tocando ? 'Pausar evolução' : 'Ver evolução'}
        className="flex size-11 shrink-0 items-center justify-center rounded-full border border-border bg-surface-2 text-xp"
      >
        {tocando ? <Pause aria-hidden="true" className="size-5" /> : <Play aria-hidden="true" className="size-5" />}
      </button>
      <label className="min-w-44 flex-1 text-sm">
        <span className="flex justify-between gap-2">
          <span className="font-semibold">{porExtenso(registros[indice].data)}</span>
          <span className="numero text-text-muted">
            {indice + 1}/{registros.length}
          </span>
        </span>
        <input
          type="range"
          min={0}
          max={registros.length - 1}
          value={indice}
          onChange={(e) => aoMudar(Number(e.target.value))}
          aria-label="Dia da medição"
          aria-valuetext={porExtenso(registros[indice].data)}
          className="mt-1 h-6 w-full accent-xp"
        />
      </label>
      <button
        type="button"
        disabled={indice === 0}
        aria-pressed={comparando}
        onClick={aoAlternarComparar}
        className={`inline-flex items-center gap-1.5 rounded-xl border px-3 py-2 text-xs font-semibold transition-colors disabled:opacity-40 ${
          comparando ? 'border-disciplina bg-disciplina/15 text-disciplina' : 'border-border bg-surface-2 text-text-muted hover:text-text'
        }`}
      >
        <Layers aria-hidden="true" className="size-3.5" />
        Antes × Depois
      </button>
    </div>
  )
}

function Resumo({ registros, dia, valores, aoEscolher, aoApagar }: { registros: Registro[]; dia: string; valores: Valores; aoEscolher: (m: Medida) => void; aoApagar: () => void }) {
  const metricas = useMemo(() => calcularMetricas(valores), [valores])
  const temProporcoes = metricas.vTaper || metricas.cinturaQuadril || metricas.gordura || metricas.assimetrias.length > 0 || metricas.faltamGordura.length > 0
  return (
    <>
      <div className="grid grid-cols-2 gap-3">
        {(['peso', 'altura'] as const).map((m) => (
          <button key={m} type="button" onClick={() => aoEscolher(m)} className="rounded-2xl border border-border bg-surface p-4 text-left">
            <span className="block text-sm text-text-muted">{INFO[m].nome}</span>
            <span className="font-display text-3xl font-bold">{valores[m] === undefined ? '—' : formatarNumero(valores[m])}</span>
            <span className="ml-1 text-sm text-text-muted">{INFO[m].unidade}</span>
            <Diferenca valor={variacao(registros, m, dia)?.delta} className="ml-2 text-sm" />
          </button>
        ))}
      </div>
      {temProporcoes && (
        <Cartao titulo="Proporções e corpo">
          <div className="grid grid-cols-2 gap-2.5 text-sm">
            {metricas.vTaper && (
              <div className="rounded-xl bg-surface-2 px-3 py-2">
                <span className="block text-xs text-text-muted">Ombros / Cintura</span>
                <span className="numero font-display text-xl font-bold">{formatarNumero(metricas.vTaper.valor)}</span>
                <span className="ml-1.5 text-xs text-xp">{metricas.vTaper.faixa}</span>
              </div>
            )}
            {metricas.cinturaQuadril && (
              <div className="rounded-xl bg-surface-2 px-3 py-2">
                <span className="block text-xs text-text-muted">Cintura / Quadril</span>
                <span className="numero font-display text-xl font-bold">{formatarNumero(metricas.cinturaQuadril)}</span>
              </div>
            )}
            {metricas.gordura && (
              <div className="col-span-2 rounded-xl bg-surface-2 px-3 py-2">
                <span className="block text-xs text-text-muted">
                  Gordura estimada (Marinha dos EUA{metricas.gordura.usouCintura ? ', pela cintura' : ''})
                </span>
                <span className="numero font-display text-xl font-bold">{formatarNumero(metricas.gordura.percentual)}%</span>
                <span className="ml-2 text-xs text-text-muted">Estimativa por perímetros</span>
              </div>
            )}
          </div>
          {!metricas.gordura && metricas.faltamGordura.length > 0 && (
            <div className="mt-2 flex flex-wrap items-center justify-between gap-2 rounded-xl bg-surface-2 px-3 py-2 text-xs text-text-muted">
              <span>
                Para estimar % de gordura, falta medir:{' '}
                <strong className="text-text">{metricas.faltamGordura.map((m) => INFO[m].nome).join(', ')}</strong>.
              </span>
              <button type="button" onClick={() => aoEscolher(metricas.faltamGordura[0])} className="font-semibold text-xp underline">
                Medir agora
              </button>
            </div>
          )}
          {metricas.assimetrias.length > 0 && (
            <div className="mt-3 space-y-1.5 border-t border-border pt-3">
              <p className="text-xs font-semibold tracking-wider text-text-muted uppercase">Diferença entre os lados</p>
              {metricas.assimetrias.map((a) => (
                <button
                  key={a.nome}
                  type="button"
                  onClick={() => aoEscolher(a.sitioMenor)}
                  className="flex w-full items-center justify-between gap-2 rounded-xl bg-surface-2 px-3 py-2 text-left text-xs hover:bg-border/40"
                >
                  <span>
                    <strong className="text-text">{a.nome}:</strong> {formatarNumero(a.diferenca)} cm maior no lado {a.maior}
                  </span>
                  <span className="numero shrink-0 text-text-muted">
                    {formatarNumero(a.direito)} × {formatarNumero(a.esquerdo)} cm
                  </span>
                </button>
              ))}
            </div>
          )}
        </Cartao>
      )}
      <Cartao titulo="Todas as medidas">
        <p className="mb-1 text-xs text-text-muted">O número menor é a diferença para a medida anterior, em cm.</p>
        <ul>
          {GRUPOS_DO_FORMULARIO.slice(1)
            .flatMap((g) => g.medidas)
            .map((m) => {
              const dt = valores[m] === undefined ? null : dataDaMedida(registros, m, dia)
              return (
                <li key={m} className="border-t border-border first:border-t-0">
                  <button type="button" onClick={() => aoEscolher(m)} className="flex min-h-11 w-full items-center gap-2 py-2 text-left">
                    <span className="flex-1">
                      {INFO[m].nome}
                      {dt && dt !== dia && <span className="ml-1.5 text-xs text-text-muted">({curtoDia(dt)})</span>}
                    </span>
                    {valores[m] === undefined ? (
                      <span className="text-sm text-text-muted">medir</span>
                    ) : (
                      <>
                        <Diferenca valor={variacao(registros, m, dia)?.delta} className="text-sm" />
                        <span className="numero font-semibold">{formatarNumero(valores[m])} cm</span>
                      </>
                    )}
                    <ChevronRight aria-hidden="true" className="size-4 text-text-muted" />
                  </button>
                </li>
              )
            })}
        </ul>
      </Cartao>
      <SegurarParaConfirmar
        rotulo={`Apagar as medidas de ${porExtenso(dia)}`}
        aoConfirmar={aoApagar}
        className="flex items-center justify-center gap-2 self-start rounded-xl border border-border px-3 py-2 text-sm text-text-muted"
      >
        <Trash2 aria-hidden="true" className="size-4" /> Apagar a medição deste dia
      </SegurarParaConfirmar>
    </>
  )
}

function Detalhe({
  medida,
  registros,
  dia,
  aoVoltar,
  aoMedir,
  aoTrocar,
}: {
  medida: Medida
  registros: Registro[]
  dia: string
  aoVoltar: () => void
  aoMedir: () => void
  aoTrocar: (m: Medida) => void
}) {
  const info = INFO[medida]
  const historico = historicoDe(registros, medida)
  const ate = historico.filter((p) => p.data <= dia)
  const atual = ate.at(-1)
  const v = variacao(registros, medida, dia)
  const total = atual && ate.length > 2 ? Math.round((atual.valor - ate[0].valor) * 100) / 100 : null
  // Braço, antebraço, coxa e panturrilha: compara os dois lados.
  const outro = medida.endsWith('_d') ? (medida.replace(/_d$/, '_e') as Medida) : medida.endsWith('_e') ? (medida.replace(/_e$/, '_d') as Medida) : null
  const doOutro = outro ? valoresAte(registros, dia)[outro] : undefined
  const fraseDe = (delta: number, desde: string) =>
    delta === 0 ? `Igual a ${dataRelativa(desde)}.` : `${delta > 0 ? 'Aumentou' : 'Diminuiu'} ${formatarNumero(Math.abs(delta))} ${info.unidade} desde ${dataRelativa(desde)}.`

  return (
    <Cartao>
      <button type="button" onClick={aoVoltar} className="mb-2 flex min-h-11 items-center gap-1 text-sm text-text-muted">
        <ChevronLeft aria-hidden="true" className="size-4" /> Corpo inteiro
      </button>
      <h2 className="font-display text-2xl font-bold">{info.nome}</h2>
      {atual ? (
        <>
          <p className="mt-1">
            <span className="font-display text-4xl font-bold text-xp">{formatarNumero(atual.valor)}</span>
            <span className="ml-1 text-text-muted">
              {info.unidade}, medido {dataRelativa(atual.data).match(/^\d/) ? `em ${dataRelativa(atual.data)}` : dataRelativa(atual.data)}
            </span>
          </p>
          {v && <p className="mt-2">{fraseDe(v.delta, v.desde)}</p>}
          {total !== null && <p className="text-text-muted">No total: {fraseDe(total, ate[0].data).toLowerCase()}</p>}
        </>
      ) : (
        <p className="mt-1 text-text-muted">Sem medida até este dia.</p>
      )}
      {outro && doOutro !== undefined && atual && (
        <button type="button" onClick={() => aoTrocar(outro)} className="mt-3 flex w-full items-center gap-2 rounded-xl bg-surface-2 px-3 py-2.5 text-left text-sm">
          <span className="flex-1">
            {INFO[outro].nome}: <span className="numero font-semibold">{formatarNumero(doOutro)} cm</span>
            <span className="block text-text-muted">
              {doOutro === atual.valor ? 'Os dois lados iguais' : `Diferença de ${formatarNumero(Math.abs(Math.round((doOutro - atual.valor) * 100) / 100))} cm entre os lados`}
            </span>
          </span>
          <ChevronRight aria-hidden="true" className="size-4 text-text-muted" />
        </button>
      )}
      <div className="mt-4">
        {historico.length < 2 ? (
          <p className="text-sm text-text-muted">O gráfico aparece a partir da segunda medição.</p>
        ) : (
          <GraficoProgresso
            oQue="medições"
            unidade={info.unidade}
            pontos={historico.map((p) => ({ data: `${p.data}T12:00:00`, valor: p.valor, detalhe: `${formatarNumero(p.valor)} ${info.unidade}`, recorde: false }))}
          />
        )}
      </div>
      <p className="mt-3 text-sm text-text-muted">Como medir: {info.como}</p>
      <button type="button" onClick={aoMedir} className={`${botaoSecundario} mt-4 w-full`}>
        <PencilLine aria-hidden="true" className="size-5" /> Medir de novo
      </button>
    </Cartao>
  )
}
