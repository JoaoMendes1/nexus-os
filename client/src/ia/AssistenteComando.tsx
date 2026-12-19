import { useEffect, useRef, useState } from 'react'
import { Check, Mic, Search, Send, Sparkles, Square, X } from 'lucide-react'
import { ia } from './api'
import type { ComandoEstruturado, EstadoProvedoresIA, ResultadoMemoria } from './tipos'
import { mensagemDeErro } from '../auth/passkey'
import { campo } from '../components/ui/classes'

type Props = {
  aberto: boolean
  aoFechar: () => void
  aoExecutar?: () => void
}

async function blobParaBase64(blob: Blob): Promise<string> {
  const buf = await blob.arrayBuffer()
  const bytes = new Uint8Array(buf)
  let binario = ''
  for (let i = 0; i < bytes.length; i++) {
    binario += String.fromCharCode(bytes[i])
  }
  return btoa(binario)
}

export function AssistenteComando({ aberto, aoFechar, aoExecutar }: Props) {
  const [aba, setAba] = useState<'comando' | 'memoria'>('comando')
  const [estadoIA, setEstadoIA] = useState<EstadoProvedoresIA | null>(null)
  const [texto, setTexto] = useState('')
  const [gravando, setGravando] = useState(false)
  const [ocupado, setOcupado] = useState(false)
  const [previa, setPrevia] = useState<ComandoEstruturado | null>(null)
  const [retorno, setRetorno] = useState<string | null>(null)
  const [memorias, setMemorias] = useState<ResultadoMemoria[]>([])
  const [consultaMem, setConsultaMem] = useState('')
  const [erro, setErro] = useState<string | null>(null)

  const gravadorRef = useRef<MediaRecorder | null>(null)
  const partesRef = useRef<BlobPart[]>([])

  useEffect(() => {
    if (!aberto) return
    ia.estado()
      .then(setEstadoIA)
      .catch(() => setEstadoIA(null))
  }, [aberto])

  useEffect(() => {
    return () => {
      if (gravadorRef.current && gravadorRef.current.state !== 'inactive') {
        gravadorRef.current.stop()
      }
    }
  }, [])

  if (!aberto) return null

  async function enviarTexto(e: React.FormEvent) {
    e.preventDefault()
    if (!texto.trim()) return
    setErro(null)
    setRetorno(null)
    setPrevia(null)
    setOcupado(true)
    try {
      const cmd = await ia.interpretarTexto(texto.trim())
      setPrevia(cmd)
      if (!cmd.requer_confirmacao && (cmd.acao === 'buscar_memoria' || cmd.acao === 'consultar_historico')) {
        const res = await ia.executar(cmd)
        setRetorno(res.mensagem)
        if (res.memorias) setMemorias(res.memorias)
      }
    } catch (err) {
      setErro(mensagemDeErro(err))
    } finally {
      setOcupado(false)
    }
  }

  async function alternarGravacao() {
    setErro(null)
    setRetorno(null)
    if (gravando && gravadorRef.current) {
      gravadorRef.current.stop()
      setGravando(false)
      return
    }
    if (typeof navigator === 'undefined' || !navigator.mediaDevices?.getUserMedia || typeof MediaRecorder === 'undefined') {
      setErro('Seu navegador não suporta gravação de áudio aqui; digite o comando abaixo.')
      return
    }
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
      const mime = MediaRecorder.isTypeSupported('audio/webm') ? 'audio/webm' : ''
      const rec = mime ? new MediaRecorder(stream, { mimeType: mime }) : new MediaRecorder(stream)
      partesRef.current = []
      rec.ondataavailable = (ev) => {
        if (ev.data.size > 0) partesRef.current.push(ev.data)
      }
      rec.onstop = async () => {
        stream.getTracks().forEach((t) => t.stop())
        const blob = new Blob(partesRef.current, { type: rec.mimeType || 'audio/webm' })
        if (blob.size === 0) return
        setOcupado(true)
        try {
          const b64 = await blobParaBase64(blob)
          const cmd = await ia.interpretarAudio(b64, blob.type || 'audio/webm')
          setTexto(cmd.transcricao)
          setPrevia(cmd)
        } catch (err) {
          setErro(mensagemDeErro(err))
        } finally {
          setOcupado(false)
        }
      }
      gravadorRef.current = rec
      rec.start()
      setGravando(true)
    } catch {
      setErro('Permissão de microfone negada ou indisponível.')
    }
  }

  async function confirmar() {
    if (!previa) return
    setErro(null)
    setOcupado(true)
    try {
      const res = await ia.executar(previa)
      setRetorno(res.mensagem)
      setPrevia(null)
      setTexto('')
      if (res.memorias) setMemorias(res.memorias)
      aoExecutar?.()
    } catch (err) {
      setErro(mensagemDeErro(err))
    } finally {
      setOcupado(false)
    }
  }

  async function buscarMemorias(e: React.FormEvent) {
    e.preventDefault()
    if (!consultaMem.trim()) return
    setErro(null)
    setOcupado(true)
    try {
      const res = await ia.buscarMemoria(consultaMem.trim(), 6)
      setMemorias(res)
    } catch (err) {
      setErro(mensagemDeErro(err))
    } finally {
      setOcupado(false)
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-end justify-center bg-bg/80 p-3 backdrop-blur-xs sm:items-center"
      role="dialog"
      aria-modal="true"
      aria-label="Assistente por voz e memória de treino"
    >
      <div className="w-full max-w-lg space-y-4 rounded-2xl border border-border bg-surface p-4 shadow-xl">
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <Sparkles className="size-4 text-xp" />
            <h2 className="text-base font-bold text-text">Assistente de treino</h2>
          </div>
          <button
            type="button"
            onClick={aoFechar}
            aria-label="Fechar assistente"
            className="rounded-lg p-1.5 text-text-muted hover:text-text"
          >
            <X className="size-4" />
          </button>
        </div>

        <div className="grid grid-cols-2 gap-1.5 rounded-xl bg-surface-2 p-1">
          <button
            type="button"
            onClick={() => setAba('comando')}
            className={`rounded-lg py-1.5 text-xs font-semibold ${
              aba === 'comando' ? 'bg-xp text-bg' : 'text-text-muted hover:text-text'
            }`}
          >
            Comando (voz / texto)
          </button>
          <button
            type="button"
            onClick={() => setAba('memoria')}
            className={`rounded-lg py-1.5 text-xs font-semibold ${
              aba === 'memoria' ? 'bg-xp text-bg' : 'text-text-muted hover:text-text'
            }`}
          >
            Memória e execução (RAG)
          </button>
        </div>

        {aba === 'comando' ? (
          <div className="space-y-3">
            <p className="text-xs text-text-muted">
              Fale ou digite como na academia. Nada é gravado sem sua confirmação.
              {estadoIA && !estadoIA.voz_disponivel && ' (Voz exige GROQ_API_KEY ou GEMINI_API_KEY no servidor; texto funciona sempre.)'}
            </p>

            <form onSubmit={(e) => void enviarTexto(e)} className="flex items-center gap-2">
              <button
                type="button"
                onClick={() => void alternarGravacao()}
                disabled={ocupado}
                aria-label={gravando ? 'Parar gravação' : 'Gravar comando de voz'}
                className={`flex size-11 shrink-0 items-center justify-center rounded-xl border transition-colors ${
                  gravando
                    ? 'border-danger bg-danger text-bg'
                    : 'border-border bg-surface-2 text-text hover:border-xp'
                }`}
              >
                {gravando ? <Square className="size-4" /> : <Mic className="size-4" />}
              </button>
              <input
                value={texto}
                onChange={(e) => setTexto(e.target.value)}
                placeholder='Ex.: "supino 26 cada lado 10 reps" ou "bicicleta 30 min"'
                className={campo}
              />
              <button
                type="submit"
                disabled={ocupado || !texto.trim()}
                aria-label="Interpretar comando"
                className="flex size-11 shrink-0 items-center justify-center rounded-xl bg-xp text-bg disabled:opacity-60"
              >
                <Send className="size-4" />
              </button>
            </form>

            {gravando && (
              <p className="text-xs font-semibold text-danger">Gravando áudio... toque no quadrado para enviar.</p>
            )}

            {previa && (
              <div className="space-y-2.5 rounded-xl border border-xp/50 bg-surface-2 p-3">
                <div className="flex items-center justify-between gap-2 text-[11px] uppercase tracking-wider text-text-muted">
                  <span>Prévia do comando</span>
                  <span>via {previa.provedor}</span>
                </div>
                <p className="text-sm font-semibold text-text">{previa.resumo}</p>
                {previa.requer_confirmacao && (
                  <div className="flex items-center gap-2">
                    <button
                      type="button"
                      disabled={ocupado}
                      onClick={() => void confirmar()}
                      className="inline-flex items-center gap-1.5 rounded-xl bg-xp px-3.5 py-2 text-xs font-semibold text-bg disabled:opacity-60"
                    >
                      <Check className="size-3.5" /> Confirmar e executar
                    </button>
                    <button
                      type="button"
                      onClick={() => setPrevia(null)}
                      className="rounded-xl border border-border bg-surface px-3 py-2 text-xs font-medium text-text-muted"
                    >
                      Cancelar
                    </button>
                  </div>
                )}
              </div>
            )}

            {retorno && (
              <p className="rounded-xl border border-disciplina/40 bg-surface-2 px-3 py-2 text-sm font-medium text-text">
                {retorno}
              </p>
            )}
          </div>
        ) : (
          <div className="space-y-3">
            <form onSubmit={(e) => void buscarMemorias(e)} className="flex items-center gap-2">
              <input
                value={consultaMem}
                onChange={(e) => setConsultaMem(e.target.value)}
                placeholder="Ex.: dor no ombro, furo do banco, supino, joelho..."
                className={campo}
              />
              <button
                type="submit"
                disabled={ocupado || !consultaMem.trim()}
                aria-label="Buscar na memória"
                className="flex size-11 shrink-0 items-center justify-center rounded-xl bg-xp text-bg disabled:opacity-60"
              >
                <Search className="size-4" />
              </button>
            </form>
          </div>
        )}

        {memorias.length > 0 && (
          <div className="max-h-60 space-y-2 overflow-y-auto pr-1">
            {memorias.map((m, idx) => (
              <div key={`${m.titulo}-${idx}`} className="rounded-xl border border-border bg-surface-2 p-2.5 text-xs space-y-1">
                <div className="flex items-center justify-between gap-2">
                  <span className="font-semibold text-text">{m.titulo}</span>
                  <span className="rounded-full border border-border bg-surface px-2 py-0.5 text-[10px] text-text-muted">
                    {m.origem === 'memoria_pessoal' ? m.data || 'Sua nota' : 'Guia técnico'}
                  </span>
                </div>
                <p className="leading-relaxed text-text-muted">{m.texto}</p>
              </div>
            ))}
          </div>
        )}

        {erro && <p className="text-xs font-medium text-danger">{erro}</p>}
      </div>
    </div>
  )
}
