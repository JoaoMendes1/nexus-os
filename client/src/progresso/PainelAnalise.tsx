import { Check, Sparkles, Star } from 'lucide-react'
import { useEffect, useState } from 'react'
import type { Exercicio } from '../academia/tipos'
import { mensagemDeErro } from '../auth/passkey'
import { Esqueleto } from '../components/movimento/Esqueleto'
import { Cartao } from '../components/ui/Cartao'
import { botaoSecundario } from '../components/ui/classes'
import { ia } from '../ia/api'
import type { RevisaoSemanalIA } from '../ia/tipos'
import { progresso } from './api'
import { MapaDeDias } from './MapaDeDias'
import type { Analise, ResumoDaSemana, VolumeDoGrupo } from './tipos'
import { ValeAjustar } from './ValeAjustar'

// A semana de relance: quanto falta, o que ajustar (com o caminho) e o que cada músculo já teve.
// Texto curto de propósito; o detalhe de cada coisa mora na tela para onde o botão leva.
export function PainelAnalise({ exercicios }: { exercicios: Exercicio[] }) {
  const [dados, setDados] = useState<Analise | null>(null)
  const [erro, setErro] = useState('')

  useEffect(() => {
    progresso
      .analise()
      .then(setDados)
      .catch((e: unknown) => setErro(mensagemDeErro(e)))
  }, [])

  if (erro) return <p role="alert">{erro}</p>
  if (!dados) return <Esqueleto linhas={6} />

  return (
    <div className="grid items-start gap-4 lg:grid-cols-2">
      <div className="flex min-w-0 flex-col gap-4">
        <SuaSemana semana={dados.semana} />
        <ValeAjustar dados={dados} exercicios={exercicios} />
        <ResumoDoTreinador />
      </div>
      <div className="flex min-w-0 flex-col gap-4">
        <SeriesPorMusculo volume={dados.volume} />
        <MapaDeDias mapa={dados.mapa} />
      </div>
    </div>
  )
}

function SuaSemana({ semana: s }: { semana: ResumoDaSemana }) {
  const faltam = Math.max(0, s.meta - s.treinos)
  return (
    <Cartao>
      <h2 className="font-display text-lg font-bold">
        {s.treinos} de {s.meta} treinos nesta semana
      </h2>
      <div aria-hidden="true" className="my-3 flex gap-1.5">
        {Array.from({ length: Math.max(s.meta, s.treinos) }, (_, i) => (
          <span key={i} className={`h-2 flex-1 rounded-full ${i < s.treinos ? 'bg-xp' : 'bg-surface-2'}`} />
        ))}
      </div>
      <p className="text-sm text-text-muted">
        {faltam === 0 ? 'Meta batida.' : faltam === 1 ? 'Falta 1 até domingo.' : `Faltam ${faltam} até domingo.`}
        {s.treino_aberto && ' O de agora entra quando você terminar.'}
      </p>
    </Cartao>
  )
}

function SeriesPorMusculo({ volume }: { volume: VolumeDoGrupo[] }) {
  const temPrioridade = volume.some((v) => v.prioridade)
  return (
    <Cartao className="space-y-3">
      <div>
        <h2 className="font-display text-lg font-bold">Séries por músculo</h2>
        <p className="text-sm text-text-muted">O que você já fez do que o plano pede até domingo.</p>
      </div>
      {volume.length === 0 ? (
        <p className="text-sm text-text-muted">Aparece depois do primeiro treino da semana.</p>
      ) : (
        <ul className="flex flex-col gap-3 text-sm">
          {volume.map((v) => {
            const alvo = v.previsto_no_plano
            const completo = alvo > 0 && v.series >= alvo
            return (
              <li key={v.grupo} className="grid grid-cols-[7rem_minmax(0,1fr)_4.5rem] items-center gap-3">
                <span className="flex items-center gap-1 font-medium">
                  {v.grupo}
                  {v.prioridade && <Star aria-label="prioridade" className="size-3.5 shrink-0 text-xp" />}
                </span>
                <span aria-hidden="true" className="h-2 overflow-hidden rounded-full bg-surface-2">
                  <span
                    className={`block h-full rounded-full ${completo ? 'bg-riqueza' : 'bg-xp'}`}
                    style={{ width: `${alvo > 0 ? Math.min(100, (v.series / alvo) * 100) : v.series > 0 ? 100 : 0}%` }}
                  />
                </span>
                <span className="flex items-center justify-end gap-1 whitespace-nowrap text-text-muted">
                  {completo && <Check aria-hidden="true" className="size-3.5 text-riqueza" />}
                  <span>
                    <strong className="text-text">{v.series}</strong>
                    {alvo > 0 && ` de ${alvo}`}
                  </span>
                </span>
              </li>
            )
          })}
        </ul>
      )}
      {temPrioridade && (
        <p className="flex items-center gap-1 text-xs text-text-muted">
          <Star aria-hidden="true" className="size-3 text-xp" /> prioridade sua
        </p>
      )}
    </Cartao>
  )
}

function ResumoDoTreinador() {
  const [revisao, setRevisao] = useState<RevisaoSemanalIA | null>(null)
  const [carregando, setCarregando] = useState(false)
  const [erro, setErro] = useState('')

  async function carregar() {
    setErro('')
    setCarregando(true)
    try {
      setRevisao(await ia.analiseSemanal(revisao !== null))
    } catch (e) {
      setErro(mensagemDeErro(e))
    } finally {
      setCarregando(false)
    }
  }

  return (
    <Cartao className="space-y-3">
      <div>
        <h2 className="font-display text-lg font-bold">Resumo do treinador</h2>
        {!revisao && <p className="text-sm text-text-muted">Um texto curto com o que foi bem e o próximo passo.</p>}
      </div>
      {revisao && (
        <div className="space-y-3 text-sm">
          <p>{revisao.destaque}</p>
          <Lista titulo="Foi bem" itens={revisao.pontos_fortes} />
          <Lista titulo="Para melhorar" itens={revisao.ajustes} />
          <p>
            <strong>Próximo passo:</strong> {revisao.proximo_passo}
          </p>
          {revisao.provedor !== 'local' && <p className="text-xs text-text-muted">Escrito por IA, pode errar.</p>}
        </div>
      )}
      {erro && (
        <p role="alert" className="text-sm">
          {erro}
        </p>
      )}
      <button type="button" disabled={carregando} onClick={() => void carregar()} className={`${botaoSecundario} w-full sm:w-auto`}>
        <Sparkles aria-hidden="true" className="size-4 text-xp" />
        {carregando ? 'Escrevendo…' : revisao ? 'Atualizar' : 'Ver resumo'}
      </button>
    </Cartao>
  )
}

function Lista({ titulo, itens }: { titulo: string; itens: string[] }) {
  if (itens.length === 0) return null
  return (
    <div>
      <p className="font-semibold">{titulo}</p>
      <ul className="list-disc pl-5 text-text-muted">
        {itens.map((t) => (
          <li key={t}>{t}</li>
        ))}
      </ul>
    </div>
  )
}
