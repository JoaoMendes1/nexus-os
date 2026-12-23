import { Check } from 'lucide-react'
import { useEffect, useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { academia } from '../academia/api'
import { dataRelativa, descreverSerie } from '../academia/formato'
import { OpcoesSobra } from '../academia/OpcoesSobra'
import type { SobrasDoExercicio } from '../academia/tipos'
import { mensagemDeErro } from '../auth/passkey'
import { BotaoAcao } from '../components/movimento/BotaoAcao'
import { useAcao } from '../components/movimento/useAcao'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { Cartao } from '../components/ui/Cartao'
import { botao } from '../components/ui/classes'
import { Guia } from '../components/ui/Guia'
import { ENDERECO_DA_ANALISE } from '../progresso/enderecos'

// Destino do aviso "parou de evoluir" quando falta saber o esforço: uma pergunta por série, num
// treino já feito. Só essa resposta é gravada; peso e repetições não mudam.
export function ResponderSobra() {
  const { sessao, exercicio } = useParams()
  const [dados, setDados] = useState<SobrasDoExercicio | null>(null)
  const [respostas, setRespostas] = useState<Record<number, number | null>>({})
  const [erro, setErro] = useState('')
  const [ocupado, setOcupado] = useState(false)
  const acao = useAcao()
  const navegar = useNavigate()

  useEffect(() => {
    academia
      .sobras(Number(sessao), Number(exercicio))
      .then((d) => {
        setDados(d)
        setRespostas(Object.fromEntries(d.series.map((s) => [s.id, s.rir])))
      })
      .catch((e: unknown) => setErro(mensagemDeErro(e)))
  }, [sessao, exercicio])

  async function salvar(e: FormEvent) {
    e.preventDefault()
    const series = Object.entries(respostas).flatMap(([id, rir]) => (rir === null ? [] : [{ id: Number(id), rir }]))
    setErro('')
    setOcupado(true)
    const ok = await acao.rodar(async () => {
      try {
        await academia.anotarSobras(Number(sessao), Number(exercicio), series)
        return true
      } catch (err) {
        setErro(mensagemDeErro(err))
        return false
      }
    })
    setOcupado(false)
    // A análise já volta com o conselho novo, tirado destas respostas.
    if (ok) void navegar(ENDERECO_DA_ANALISE)
  }

  const algumaResposta = Object.values(respostas).some((r) => r !== null)
  return (
    <>
      <CabecalhoPagina titulo="Quanto ainda sobrava?" subtitulo={dados ? `${dados.exercicio.nome}, ${dataRelativa(dados.data)}` : undefined} />
      {dados && (
        <form onSubmit={salvar} className="flex max-w-xl flex-col gap-4">
          <Guia
            titulo="Como responder"
            passos={[
              'Lembre do fim de cada série: quantas repetições ainda dariam para fazer?',
              'Toque no número. Zero é quando não saía mais nenhuma.',
              'Salve, e o app diz o que mudar no próximo treino.',
            ]}
          />
          {dados.series.map((s, i) => (
            <Cartao key={s.id}>
              <p className="mb-3 font-semibold">
                Série {i + 1} <span className="font-normal text-text-muted">{descreverSerie(s, dados.exercicio)}</span>
              </p>
              <OpcoesSobra
                rotulo={`Quantas repetições sobravam na série ${i + 1}`}
                valor={respostas[s.id] ?? null}
                aoMudar={(v) => setRespostas((r) => ({ ...r, [s.id]: v }))}
              />
            </Cartao>
          ))}
          <BotaoAcao
            className={botao}
            disabled={ocupado || !algumaResposta}
            estado={acao.estado}
            icone={<Check aria-hidden="true" className="size-5" />}
            rotulo="Salvar"
          />
          <p className="text-sm text-text-muted">
            Não lembra? Tudo bem: o app pergunta na próxima vez que você fizer este exercício.{' '}
            <Link to={ENDERECO_DA_ANALISE} className="font-semibold text-text underline">
              Voltar
            </Link>
          </p>
        </form>
      )}
      {!dados && !erro && <p className="text-text-muted">Carregando…</p>}
      {erro && (
        <p role="alert" className="mt-4 text-sm">
          {erro}
        </p>
      )}
    </>
  )
}
