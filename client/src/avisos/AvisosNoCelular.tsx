import { Bell, BellOff, Send } from 'lucide-react'
import { useEffect, useState } from 'react'
import { mensagemDeErro } from '../auth/passkey'
import { botao, botaoSecundario, campo } from '../components/ui/classes'
import { avisos, avisosLigadosAqui, desligarAvisos, ErroAvisos, ligarAvisos, suporteAvisos, type Avisos } from './push'

// Cartão de Ajustes: ligar os avisos neste aparelho, escolher a hora e testar.
export function AvisosNoCelular() {
  const suporte = suporteAvisos()
  const [dados, setDados] = useState<Avisos | null>(null)
  const [ligado, setLigado] = useState(false)
  const [ocupado, setOcupado] = useState(false)
  const [mensagem, setMensagem] = useState('')

  useEffect(() => {
    if (suporte !== 'ok') return
    Promise.all([avisos.ver(), avisosLigadosAqui()])
      .then(([d, l]) => {
        setDados(d)
        setLigado(l && d.aparelhos > 0)
      })
      .catch((e: unknown) => setMensagem(mensagemDeErro(e)))
  }, [suporte])

  async function executar(acao: () => Promise<string>) {
    setOcupado(true)
    setMensagem('')
    try {
      setMensagem(await acao())
    } catch (e) {
      setMensagem(e instanceof ErroAvisos ? e.message : mensagemDeErro(e))
    } finally {
      setOcupado(false)
    }
  }

  const texto = (
    <p className="text-text-muted">
      No máximo um aviso por dia, e só quando há treino previsto e você ainda não treinou. Em dia de folga ou com a meta batida, silêncio.
    </p>
  )
  if (suporte !== 'ok') {
    return (
      <>
        {texto}
        <p className="mt-3">
          {suporte === 'instalar'
            ? 'No iPhone, adicione o app à tela de início (Compartilhar, Adicionar à Tela de Início) e abra por lá para ligar os avisos.'
            : 'Este navegador não recebe avisos. Abra o app no Chrome do celular.'}
        </p>
      </>
    )
  }

  return (
    <>
      {texto}
      {!ligado ? (
        <button
          type="button"
          className={`${botao} mt-4`}
          disabled={ocupado || !dados}
          onClick={() =>
            void executar(async () => {
              setDados(await ligarAvisos(dados!.chave_publica))
              setLigado(true)
              return 'Avisos ligados neste aparelho.'
            })
          }
        >
          <Bell aria-hidden="true" className="size-5" />
          Ligar avisos neste aparelho
        </button>
      ) : (
        <div className="mt-4 flex flex-col gap-3">
          <label className="flex items-center gap-3">
            <span className="flex-1 font-semibold">Me lembre às</span>
            <input
              type="time"
              className={`${campo} w-36`}
              value={dados?.hora ?? ''}
              onChange={(e) => {
                const hora = e.target.value
                if (!hora || !dados) return
                setDados({ ...dados, hora })
                void executar(async () => {
                  await avisos.mudarHora(hora)
                  return `Combinado: aviso às ${hora}.`
                })
              }}
            />
          </label>
          <div className="flex flex-col gap-2 sm:flex-row">
            <button
              type="button"
              className={`${botaoSecundario} flex-1`}
              disabled={ocupado}
              onClick={() =>
                void executar(async () => {
                  await avisos.testar()
                  return 'Aviso enviado. Ele chega em alguns segundos.'
                })
              }
            >
              <Send aria-hidden="true" className="size-4" />
              Mandar um teste
            </button>
            <button
              type="button"
              className={`${botaoSecundario} flex-1`}
              disabled={ocupado}
              onClick={() =>
                void executar(async () => {
                  await desligarAvisos()
                  setLigado(false)
                  return 'Avisos desligados neste aparelho.'
                })
              }
            >
              <BellOff aria-hidden="true" className="size-4" />
              Desligar aqui
            </button>
          </div>
        </div>
      )}
      {mensagem && (
        <p role="status" className="mt-3 text-sm text-text-muted">
          {mensagem}
        </p>
      )}
    </>
  )
}
