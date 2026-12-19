import { useRef, useState } from 'react'
import { ExternalLink, ImagePlus, Play, Sparkles, Trash2, X } from 'lucide-react'
import { academia } from './api'
import { MapaMuscular } from './MapaMuscular'
import type { Exercicio } from './tipos'
import { ia } from '../ia/api'
import { mensagemDeErro } from '../auth/passkey'
import { botaoSecundario, campo } from '../components/ui/classes'

// Referência visual em 3 camadas:
// 1. Mapa muscular SVG original (sempre disponível, zero copyright)
// 2. Vídeo externo sob demanda (só carrega ao tocar) + instruções + assistente de IA
// 3. Foto própria do aparelho comprimida no navegador + notas de regulagem

type Props = {
  exercicio: Exercicio
  aoAtualizar?: (ex: Exercicio) => void
  aoFechar?: () => void
}

function extrairIdYouTube(url: string | null | undefined): string | null {
  if (!url) return null
  try {
    const u = new URL(url)
    if (u.hostname.includes('youtu.be')) return u.pathname.replace('/', '') || null
    if (u.hostname.includes('youtube.com')) {
      if (u.pathname.startsWith('/shorts/')) return u.pathname.split('/')[2] || null
      if (u.pathname.startsWith('/embed/')) return u.pathname.split('/')[2] || null
      return u.searchParams.get('v')
    }
  } catch {
    return null
  }
  return null
}

async function comprimirImagem(arquivo: File): Promise<{ base64: string; mime: string }> {
  const bitmap = await createImageBitmap(arquivo)
  const ladoMax = 1080
  const escala = Math.min(1, ladoMax / Math.max(bitmap.width, bitmap.height))
  const w = Math.max(1, Math.round(bitmap.width * escala))
  const h = Math.max(1, Math.round(bitmap.height * escala))
  const canvas = document.createElement('canvas')
  canvas.width = w
  canvas.height = h
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('navegador sem suporte a canvas')
  ctx.drawImage(bitmap, 0, 0, w, h)
  const dataUrl = canvas.toDataURL('image/webp', 0.82)
  const fallbackUrl = dataUrl.startsWith('data:image/webp') ? dataUrl : canvas.toDataURL('image/jpeg', 0.85)
  const [cabecalho, b64] = fallbackUrl.split(',')
  const mime = cabecalho.match(/data:([^;]+)/)?.[1] ?? 'image/jpeg'
  return { base64: b64, mime }
}

export function ReferenciaExercicio({ exercicio, aoAtualizar, aoFechar }: Props) {
  const [mostrarVideo, setMostrarVideo] = useState(false)
  const [editando, setEditando] = useState(false)
  const [grupo, setGrupo] = useState(exercicio.grupo ?? '')
  const [secundariosTxt, setSecundariosTxt] = useState((exercicio.musculos_secundarios ?? []).join(', '))
  const [videoUrl, setVideoUrl] = useState(exercicio.video_url ?? '')
  const [notasSetup, setNotasSetup] = useState(exercicio.notas_setup ?? '')
  const [instrucoes, setInstrucoes] = useState(exercicio.instrucoes ?? '')
  const [temFoto, setTemFoto] = useState(Boolean(exercicio.tem_foto))
  const [versaoFoto, setVersaoFoto] = useState(1)
  const [ocupado, setOcupado] = useState(false)
  const [buscandoIA, setBuscandoIA] = useState(false)
  const [buscaYT, setBuscaYT] = useState<string | null>(null)
  const [erro, setErro] = useState<string | null>(null)
  const inputFoto = useRef<HTMLInputElement>(null)

  const ytId = extrairIdYouTube(exercicio.video_url)

  async function salvarDetalhes() {
    setErro(null)
    setOcupado(true)
    try {
      const secundarios = secundariosTxt
        .split(',')
        .map((s) => s.trim())
        .filter(Boolean)
      const atualizado = await academia.editarExercicio(exercicio.id, {
        nome: exercicio.nome,
        grupo: grupo.trim() || null,
        musculos_secundarios: secundarios,
        equipamento: exercicio.equipamento,
        unidade_carga: exercicio.unidade_carga,
        unidade_reps: exercicio.unidade_reps,
        incremento_kg: exercicio.incremento_kg,
        por_lado: exercicio.por_lado,
        video_url: videoUrl.trim() || null,
        notas_setup: notasSetup.trim() || null,
        instrucoes: instrucoes.trim() || null,
      })
      aoAtualizar?.(atualizado)
      setEditando(false)
    } catch (e) {
      setErro(mensagemDeErro(e))
    } finally {
      setOcupado(false)
    }
  }

  async function enviarFoto(arquivo: File) {
    setErro(null)
    setOcupado(true)
    try {
      const { base64, mime } = await comprimirImagem(arquivo)
      await academia.salvarFoto(exercicio.id, base64, mime)
      setTemFoto(true)
      setVersaoFoto((v) => v + 1)
      aoAtualizar?.({ ...exercicio, tem_foto: true })
    } catch (e) {
      setErro(mensagemDeErro(e))
    } finally {
      setOcupado(false)
    }
  }

  async function removerFoto() {
    setErro(null)
    setOcupado(true)
    try {
      await academia.apagarFoto(exercicio.id)
      setTemFoto(false)
      aoAtualizar?.({ ...exercicio, tem_foto: false })
    } catch (e) {
      setErro(mensagemDeErro(e))
    } finally {
      setOcupado(false)
    }
  }

  async function pedirSugestaoIA() {
    setErro(null)
    setBuscandoIA(true)
    try {
      const sug = await ia.sugerirReferencia(exercicio.nome, grupo || exercicio.grupo)
      setInstrucoes(sug.instrucoes)
      if (sug.musculos_secundarios.length > 0 && !secundariosTxt.trim()) {
        setSecundariosTxt(sug.musculos_secundarios.join(', '))
      }
      if (sug.video_url && !videoUrl.trim()) {
        setVideoUrl(sug.video_url)
      }
      setBuscaYT(sug.busca_youtube_url)
      setEditando(true)
    } catch (e) {
      setErro(mensagemDeErro(e))
    } finally {
      setBuscandoIA(false)
    }
  }

  return (
    <div className="space-y-4 rounded-2xl border border-border bg-surface p-4">
      <div className="flex items-start justify-between gap-2">
        <div>
          <p className="text-xs font-semibold uppercase tracking-wider text-text-muted">Execução e aparelho</p>
          <h3 className="text-base font-bold text-text">{exercicio.nome}</h3>
        </div>
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={() => setEditando((v) => !v)}
            className="rounded-lg border border-border bg-surface-2 px-2.5 py-1 text-xs font-semibold text-text"
          >
            {editando ? 'Cancelar' : 'Editar'}
          </button>
          {aoFechar && (
            <button
              type="button"
              onClick={aoFechar}
              aria-label="Fechar referência"
              className="rounded-lg p-1 text-text-muted hover:text-text"
            >
              <X className="size-4" />
            </button>
          )}
        </div>
      </div>

      {/* Camada 1: Mapa muscular SVG */}
      <div className="rounded-xl border border-border bg-surface-2 p-3">
        <MapaMuscular grupo={exercicio.grupo} secundarios={exercicio.musculos_secundarios} />
      </div>

      {/* Camada 3: Foto própria do aparelho + regulagem */}
      <div className="space-y-2">
        <div className="flex items-center justify-between gap-2">
          <p className="text-xs font-semibold uppercase tracking-wider text-text-muted">Foto do aparelho e regulagem</p>
          <div className="flex items-center gap-2">
            <input
              ref={inputFoto}
              type="file"
              accept="image/*"
              capture="environment"
              className="hidden"
              onChange={(e) => {
                const f = e.target.files?.[0]
                if (f) void enviarFoto(f)
                e.target.value = ''
              }}
            />
            <button
              type="button"
              disabled={ocupado}
              onClick={() => inputFoto.current?.click()}
              className="inline-flex items-center gap-1 rounded-lg border border-border bg-surface-2 px-2.5 py-1 text-xs font-medium text-text"
            >
              <ImagePlus className="size-3.5" /> {temFoto ? 'Trocar foto' : 'Adicionar foto'}
            </button>
            {temFoto && (
              <button
                type="button"
                disabled={ocupado}
                onClick={() => void removerFoto()}
                aria-label="Apagar foto"
                className="rounded-lg border border-border bg-surface-2 p-1 text-text-muted hover:text-danger"
              >
                <Trash2 className="size-3.5" />
              </button>
            )}
          </div>
        </div>

        {temFoto && (
          <img
            src={academia.urlFoto(exercicio.id, versaoFoto)}
            alt={`Aparelho de ${exercicio.nome}`}
            className="max-h-56 w-full rounded-xl border border-border object-cover"
          />
        )}

        {exercicio.notas_setup && !editando && (
          <p className="rounded-xl border border-border bg-surface-2 px-3 py-2 text-sm text-text">
            <span className="font-semibold text-xp">Regulagem:</span> {exercicio.notas_setup}
          </p>
        )}
      </div>

      {/* Camada 2: Instruções + vídeo sob demanda + IA */}
      {!editando ? (
        <div className="space-y-2.5">
          {exercicio.instrucoes && (
            <p className="text-sm leading-relaxed text-text-muted">{exercicio.instrucoes}</p>
          )}

          <div className="flex flex-wrap items-center gap-2">
            {exercicio.video_url && ytId && !mostrarVideo && (
              <button
                type="button"
                onClick={() => setMostrarVideo(true)}
                className="inline-flex items-center gap-1.5 rounded-xl bg-xp px-3 py-2 text-xs font-semibold text-bg"
              >
                <Play className="size-3.5" /> Carregar vídeo
              </button>
            )}
            {exercicio.video_url && (
              <a
                href={exercicio.video_url}
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex items-center gap-1.5 rounded-xl border border-border bg-surface-2 px-3 py-2 text-xs font-semibold text-text"
              >
                <ExternalLink className="size-3.5" /> Abrir vídeo
              </a>
            )}
            <button
              type="button"
              disabled={buscandoIA}
              onClick={() => void pedirSugestaoIA()}
              className="inline-flex items-center gap-1.5 rounded-xl border border-border bg-surface-2 px-3 py-2 text-xs font-semibold text-text disabled:opacity-60"
            >
              <Sparkles className="size-3.5 text-xp" /> {buscandoIA ? 'Buscando...' : 'Sugerir execução (IA)'}
            </button>
          </div>

          {mostrarVideo && ytId && (
            <div className="aspect-video overflow-hidden rounded-xl border border-border">
              <iframe
                src={`https://www.youtube-nocookie.com/embed/${ytId}`}
                title={`Vídeo de execução: ${exercicio.nome}`}
                allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture"
                allowFullScreen
                className="size-full"
              />
            </div>
          )}
        </div>
      ) : (
        <div className="space-y-3 rounded-xl border border-border bg-surface-2 p-3">
          <div className="grid gap-2 sm:grid-cols-2">
            <label className="space-y-1 text-xs">
              <span className="font-medium text-text-muted">Grupo principal</span>
              <input value={grupo} onChange={(e) => setGrupo(e.target.value)} placeholder="Peito, Costas, Pernas..." className={campo} />
            </label>
            <label className="space-y-1 text-xs">
              <span className="font-medium text-text-muted">Músculos secundários (vírgula)</span>
              <input
                value={secundariosTxt}
                onChange={(e) => setSecundariosTxt(e.target.value)}
                placeholder="Tríceps, Ombro"
                className={campo}
              />
            </label>
          </div>

          <label className="block space-y-1 text-xs">
            <span className="font-medium text-text-muted">Regulagem do aparelho</span>
            <input
              value={notasSetup}
              onChange={(e) => setNotasSetup(e.target.value)}
              placeholder="Ex.: banco no furo 4, pegada média"
              className={campo}
            />
          </label>

          <label className="block space-y-1 text-xs">
            <span className="font-medium text-text-muted">Link de vídeo (https:// YouTube/Shorts)</span>
            <input
              value={videoUrl}
              onChange={(e) => setVideoUrl(e.target.value)}
              placeholder="https://www.youtube.com/watch?v=..."
              className={campo}
            />
          </label>

          {buscaYT && (
            <a
              href={buscaYT}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-1 text-xs font-medium text-xp underline"
            >
              <ExternalLink className="size-3.5" /> Pesquisar vídeo deste exercício no YouTube
            </a>
          )}

          <label className="block space-y-1 text-xs">
            <span className="font-medium text-text-muted">Dicas de execução</span>
            <textarea
              rows={3}
              value={instrucoes}
              onChange={(e) => setInstrucoes(e.target.value)}
              placeholder="Postura, amplitude e controle excêntrico..."
              className={campo}
            />
          </label>

          <div className="flex items-center gap-2">
            <button
              type="button"
              disabled={ocupado}
              onClick={() => void salvarDetalhes()}
              className="rounded-xl bg-xp px-4 py-2 text-xs font-semibold text-bg disabled:opacity-60"
            >
              {ocupado ? 'Salvando...' : 'Salvar referência'}
            </button>
            <button
              type="button"
              disabled={buscandoIA}
              onClick={() => void pedirSugestaoIA()}
              className={`${botaoSecundario} py-2 text-xs`}
            >
              <Sparkles className="size-3.5 text-xp" /> Preencher com IA
            </button>
          </div>
        </div>
      )}

      {erro && <p className="text-xs font-medium text-danger">{erro}</p>}
    </div>
  )
}
