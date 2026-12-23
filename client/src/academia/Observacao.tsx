import { Pencil, StickyNote } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { botao, botaoSecundario, campo } from '../components/ui/classes'
import { apagarRascunho, guardarRascunho, lerRascunho } from './rascunhoObservacao'

// A observação do exercício no treino de hoje. Salva na hora, sem esperar o fim do treino, e
// volta como lembrete na próxima vez do exercício.
export function Observacao({
  itemId,
  texto,
  ocupado,
  aoSalvar,
}: {
  itemId: number
  texto: string | null
  ocupado: boolean
  aoSalvar: (texto: string) => Promise<boolean>
}) {
  // null: fechado. Um rascunho que ficou para trás reabre o campo.
  const [rascunho, setRascunho] = useState<string | null>(() => lerRascunho(itemId))
  // Reaberto sozinho, o campo não puxa o teclado do celular.
  const [tocou, setTocou] = useState(false)
  const [falhou, setFalhou] = useState(false)

  function mudar(valor: string) {
    setRascunho(valor)
    guardarRascunho(itemId, valor)
  }

  function abrir() {
    setTocou(true)
    setRascunho(texto ?? '')
  }

  function fechar() {
    apagarRascunho(itemId)
    setRascunho(null)
    setFalhou(false)
  }

  async function enviar(e: FormEvent) {
    e.preventDefault()
    if (await aoSalvar((rascunho ?? '').trim())) fechar()
    else setFalhou(true)
  }

  if (rascunho !== null) {
    return (
      <form onSubmit={enviar} className="flex flex-col gap-2">
        <label className="flex flex-col gap-1 text-sm font-medium">
          Observação deste exercício
          <textarea
            className={campo}
            rows={3}
            maxLength={500}
            value={rascunho}
            onChange={(e) => mudar(e.target.value)}
            placeholder="Como foi, dor, ajuste do aparelho…"
            autoFocus={tocou}
          />
        </label>
        <p className="text-xs text-text-muted">Aparece aqui na próxima vez que você fizer este exercício.</p>
        {falhou && (
          <p role="alert" className="text-sm">
            Não deu para salvar agora. O texto ficou guardado neste aparelho: toque em Salvar de novo.
          </p>
        )}
        <div className="flex gap-2">
          <button type="button" className={`${botaoSecundario} flex-1`} onClick={fechar}>
            Cancelar
          </button>
          <button type="submit" className={`${botao} flex-1`} disabled={ocupado || (!rascunho.trim() && !texto)}>
            {!rascunho.trim() && texto ? 'Apagar' : 'Salvar'}
          </button>
        </div>
      </form>
    )
  }

  if (texto) {
    return (
      <button
        type="button"
        onClick={abrir}
        className="flex w-full items-start gap-3 rounded-xl border border-border bg-surface-2 p-3 text-left text-sm"
      >
        <StickyNote aria-hidden="true" className="mt-0.5 size-4 shrink-0 text-xp" />
        <span className="min-w-0 flex-1">
          <span className="block font-semibold">Sua observação de hoje</span>
          <span className="block break-words whitespace-pre-line text-text-muted">{texto}</span>
        </span>
        <Pencil aria-hidden="true" className="mt-0.5 size-4 shrink-0 text-text-muted" />
        <span className="sr-only">Toque para editar</span>
      </button>
    )
  }

  return (
    <button type="button" onClick={abrir} className={botaoSecundario}>
      <StickyNote aria-hidden="true" className="size-5 text-xp" />
      Anotar observação
    </button>
  )
}
