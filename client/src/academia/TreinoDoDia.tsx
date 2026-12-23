import { CalendarPlus, ClipboardList, Feather, Gauge, Info, Play, Plus, Scissors, Timer } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { Link } from 'react-router'
import { botao, botaoSecundario } from '../components/ui/classes'
import { Cartao } from '../components/ui/Cartao'
import { EstadoVazio } from '../components/ui/EstadoVazio'
import { duracaoEstimada, formatarCarga, formatarMeta, resumirSerie, tituloDoTreino } from './formato'
import type { ComoComecar, Estado, Excesso, ItemDoDia } from './tipos'

// "O que fazer hoje": o treino recomendado, o porquê e cada exercício com a meta. Responde
// à pergunta da tela inicial sem precisar abrir outra.
export function TreinoDoDia({
  estado,
  ocupado,
  aoComecar,
}: {
  estado: Estado
  ocupado: boolean
  aoComecar: (treinoId: number | null, como?: ComoComecar) => void
}) {
  const [escolhendo, setEscolhendo] = useState(false)
  const [querCurta, setQuerCurta] = useState(false)
  const [semReposicao, setSemReposicao] = useState(false)
  const [semEnxugar, setSemEnxugar] = useState(false)
  // null: ainda não escolheu, vale o que o dia pede.
  const [querLeve, setQuerLeve] = useState<boolean | null>(null)

  if (estado.sessao) {
    const feitas = estado.sessao.exercicios.reduce((t, e) => t + e.series.length, 0)
    return (
      <Cartao titulo="Treino em andamento" destaque>
        <p className="font-display text-2xl font-bold">{estado.sessao.treino ?? 'Treino livre'}</p>
        <p className="text-text-muted">
          {feitas === 1 ? '1 série feita' : `${feitas} séries feitas`} · {estado.sessao.exercicios.length} exercícios
        </p>
        <Link to="/treino" className={`${botao} mt-4`}>
          <Play aria-hidden="true" className="size-5" />
          Continuar treino
        </Link>
      </Cartao>
    )
  }

  const rec = estado.recomendacao
  if (!rec) {
    return (
      <Cartao titulo="O que fazer hoje">
        <EstadoVazio
          Icone={ClipboardList}
          titulo="Nenhum plano de treino ainda"
          texto="Importe o plano em Ajustes, ou comece um treino livre."
        />
        <button type="button" className={`${botaoSecundario} mt-4 w-full`} disabled={ocupado} onClick={() => aoComecar(null)}>
          <Plus aria-hidden="true" className="size-5" />
          Treino livre
        </button>
      </Cartao>
    )
  }

  // Treino montado para a semana (id 0) mistura grupos: o nome dele diz mais que o primeiro grupo.
  const titulo = tituloDoTreino(rec.treino.id === 0 ? [] : rec.grupos, rec.treino.nome)
  const outros = estado.treinos.filter((t) => t.id !== rec.treino.id)
  const minutosCurta = rec.minutos_curta ?? null
  const curta = querCurta && minutosCurta !== null
  const leve = querLeve ?? (rec.prontidao !== undefined && rec.prontidao.nivel !== 'normal')
  const reposto = rec.exercicios.find((e) => e.repor)
  // Na versão curta ou leve não sobra excesso para tirar.
  const inteiro = !curta && !leve
  const tirados = inteiro ? rec.exercicios.filter((e) => e.tirar) : []
  const exercicios = rec.exercicios
    .filter((e) => (curta ? e.na_curta : !((semReposicao || leve) && e.repor) && (leve || semEnxugar || !e.tirar)))
    .map((e) => (leve ? aliviado(e) : e))
  const como: ComoComecar = { curto: curta, semReposicao, leve, semEnxugar }
  const cortados = rec.cortados ?? []
  const n = exercicios.length
  return (
    <Cartao titulo="O que fazer hoje" destaque>
      <div className="flex flex-col gap-4 xl:flex-row xl:items-start">
        <div className="min-w-0 flex-1">
          <p className="font-display text-3xl font-bold tracking-wide">{titulo}</p>
          <p className="text-text-muted">
            {rec.treino.id === 0 ? 'Treino desta semana' : rec.treino.nome} · {n === 1 ? '1 exercício' : `${n} exercícios`} · {duracaoEstimada(exercicios.map((e) => e.alvo))}
          </p>
        </div>
        <BotoesComecar
          className="hidden xl:flex xl:w-72"
          titulo={titulo}
          ocupado={ocupado}
          treinoId={rec.treino.id}
          aoComecar={() => aoComecar(rec.treino.id, como)}
          aoEscolher={() => setEscolhendo((v) => !v)}
        />
      </div>

      <p className="mt-4 flex items-start gap-2 rounded-xl bg-surface-2 px-3 py-2.5 text-sm">
        <Info aria-hidden="true" className="mt-0.5 size-4 shrink-0" />
        <span>{rec.motivo}</span>
      </p>
      {cortados.length > 0 && (
        <p className="mt-2 px-3 text-sm text-text-muted">Fora hoje, por causa da pausa: {cortados.join(', ')}.</p>
      )}
      {tirados.length > 0 && (
        <div className="mt-2 flex items-start gap-2 rounded-xl border border-xp/40 px-3 py-2.5 text-sm">
          <Scissors aria-hidden="true" className="mt-0.5 size-4 shrink-0 text-xp" />
          <div className="flex min-w-0 flex-1 flex-col gap-1.5">
            {tirados.map((e) => (
              <p key={e.exercicio.id}>
                {semEnxugar ? 'De volta: ' : 'Tirei '}
                <strong>{e.exercicio.nome}</strong>
                {semEnxugar ? '.' : ' de hoje.'} <span className="text-text-muted">{e.tirar?.porque}</span>
              </p>
            ))}
            <button type="button" className="self-start py-1 font-semibold underline" onClick={() => setSemEnxugar((v) => !v)}>
              {semEnxugar ? 'Tirar de novo' : 'Fazer mesmo assim'}
            </button>
          </div>
        </div>
      )}
      {inteiro && (rec.excessos ?? []).map((e) => <AvisoDeExcesso key={e.musculo} excesso={e} />)}
      {reposto?.repor && !curta && !leve && (
        <div className="mt-2 flex items-start gap-2 rounded-xl border border-xp/40 px-3 py-2.5 text-sm">
          <CalendarPlus aria-hidden="true" className="mt-0.5 size-4 shrink-0 text-xp" />
          <span className="min-w-0 flex-1">
            {semReposicao ? (
              <>{reposto.exercicio.nome} ficou de fora hoje.</>
            ) : (
              <>
                <strong>{reposto.exercicio.nome}</strong> ficou faltando no {reposto.repor.treino} e entrou aqui.
              </>
            )}
          </span>
          <button type="button" className="shrink-0 font-semibold underline" onClick={() => setSemReposicao((v) => !v)}>
            {semReposicao ? 'Pôr de volta' : 'Hoje não'}
          </button>
        </div>
      )}
      <button
        type="button"
        aria-pressed={leve}
        className={`mt-3 mr-2 inline-flex items-center gap-2 rounded-full border px-4 py-2.5 text-sm font-semibold ${
          leve ? 'border-xp text-xp' : 'border-border bg-surface-2'
        }`}
        onClick={() => setQuerLeve(!leve)}
      >
        <Feather aria-hidden="true" className="size-4" />
        {leve ? 'Versão leve. Fazer completo' : 'Quero mais leve'}
      </button>
      {minutosCurta !== null && (
        <button
          type="button"
          aria-pressed={curta}
          className={`mt-3 inline-flex items-center gap-2 rounded-full border px-4 py-2.5 text-sm font-semibold ${
            curta ? 'border-xp text-xp' : 'border-border bg-surface-2'
          }`}
          onClick={() => setQuerCurta((v) => !v)}
        >
          <Timer aria-hidden="true" className="size-4" />
          {curta ? 'Versão curta. Voltar ao treino completo' : `Tenho pouco tempo (uns ${minutosCurta} min)`}
        </button>
      )}

      <ol className="mt-3 gap-8 xl:columns-2">
        {exercicios.map((e, i) => (
          <LinhaDoExercicio key={e.exercicio.id + '-' + i} numero={i + 1} item={e} />
        ))}
      </ol>

      <BotoesComecar
        className="mt-4 flex xl:hidden"
        titulo={titulo}
        treinoId={rec.treino.id}
        ocupado={ocupado}
        aoComecar={() => aoComecar(rec.treino.id, como)}
        aoEscolher={() => setEscolhendo((v) => !v)}
      />

      {escolhendo && (
        <div className="mt-4 border-t border-border pt-4">
          <p className="mb-2 text-sm text-text-muted">Escolha outro treino do plano:</p>
          <div className="flex flex-wrap gap-2">
            {outros.map((t) => (
              <button key={t.id} type="button" className={botaoSecundario} disabled={ocupado} onClick={() => aoComecar(t.id, { leve })}>
                {t.nome}
              </button>
            ))}
            <button type="button" className={botaoSecundario} disabled={ocupado} onClick={() => aoComecar(null)}>
              <Plus aria-hidden="true" className="size-5" />
              Treino livre
            </button>
          </div>
        </div>
      )}
    </Cartao>
  )
}

// O músculo passou do ponto e nada saiu do treino: só avisa.
export function AvisoDeExcesso({ excesso }: { excesso: Excesso }) {
  return (
    <p className="mt-2 flex items-start gap-2 rounded-xl border border-forca/40 px-3 py-2.5 text-sm">
      <Gauge aria-hidden="true" className="mt-0.5 size-4 shrink-0 text-forca" />
      <span>{excesso.texto}</span>
    </p>
  )
}

// A versão leve de um exercício, como o servidor vai gravar: menos séries e a carga da última vez.
function aliviado(e: ItemDoDia): ItemDoDia {
  if (e.segurar_carga) return e
  const p = e.progressao
  return {
    ...e,
    alvo: { ...e.alvo, series: e.series_leves ?? e.alvo.series },
    progressao: p?.acao === 'subir' ? { ...p, acao: 'manter', carga_kg: p.carga_anterior_kg } : p,
  }
}

function BotoesComecar({
  className,
  titulo,
  treinoId,
  ocupado,
  aoComecar,
  aoEscolher,
}: {
  className: string
  titulo: string
  treinoId: number
  ocupado: boolean
  aoComecar: () => void
  aoEscolher: () => void
}) {
  return (
    <div className={`flex-col items-stretch gap-2 ${className}`}>
      <button type="button" className={botao} disabled={ocupado} onClick={aoComecar}>
        <Play aria-hidden="true" className="size-5" />
        Começar {titulo.charAt(0).toLowerCase() + titulo.slice(1)}
      </button>
      <div className="flex justify-center gap-4 text-sm text-text-muted">
        <button type="button" className="py-1 hover:text-text" onClick={aoEscolher}>
          Prefiro outro treino
        </button>
        <Link to={`/treino/registrar?treino=${treinoId}`} className="py-1 hover:text-text">
          Já treinei, só anotar
        </Link>
      </div>
    </div>
  )
}

function LinhaDoExercicio({ numero, item }: { numero: number; item: ItemDoDia }) {
  const { exercicio: ex, alvo, progressao: p, ultima_vez: u } = item
  const meta = formatarMeta(alvo, ex)
  let carga: ReactNode = formatarCarga(p?.carga_kg ?? alvo.carga_kg, ex)
  if (p?.acao === 'subir' && p.carga_kg === null) {
    carga = (
      <>
        {formatarCarga(p.carga_anterior_kg, ex)} ·{' '}
        <span className="font-semibold text-riqueza">pode subir o peso</span> (chegou ao máximo da última vez)
      </>
    )
  } else if (p?.acao === 'subir' && u) {
    carga = (
      <>
        <span className="font-semibold text-riqueza">suba para {formatarCarga(p.carga_kg, ex)}</span>
        {' '}(da última vez: {u.series.map((s) => resumirSerie(s, ex)).join(', ')})
      </>
    )
  }
  return (
    <li className="flex break-inside-avoid gap-3 border-t border-border py-2.5">
      <span className="numero w-5 shrink-0 font-display font-semibold text-text-muted">{numero}</span>
      <span className="min-w-0">
        <span className="block font-semibold">{ex.nome}</span>
        <span className="block text-sm text-text-muted">
          {meta}
          {carga && <> · {carga}</>}
        </span>
        {item.segurar_carga && <span className="block text-sm font-semibold text-xp">Voltando aos poucos: menos séries, mesmo peso</span>}
        {item.repor && <span className="block text-sm font-semibold text-xp">Faltou no {item.repor.treino}</span>}
      </span>
    </li>
  )
}
