import { CircleCheck, Copy, Smartphone, Sparkles } from 'lucide-react'
import { useState } from 'react'
import { URL_CLAUDE } from './conexaoClaude'

const botaoConta = 'flex items-center justify-center gap-2 rounded-xl border border-border px-4 py-2.5 text-sm font-medium hover:bg-surface-2'

// Como ligar o app do Claude (celular, claude.ai, Desktop) ao NexusOS. O login é pelo OAuth:
// não há token para copiar, só o endereço. Já conectado, o passo a passo fica recolhido.
export function ConectarApp({ conectado = false }: { conectado?: boolean }) {
  const endereco = `${window.location.origin}/mcp`
  const [copiado, setCopiado] = useState(false)
  const passos = (
    <>
      <ol className="flex list-decimal flex-col gap-1 pl-5 text-sm">
        <li>
          Em <strong>claude.ai</strong>, abra Configurações → Conectores → Adicionar → Adicionar conector personalizado.
        </li>
        <li>Cole o endereço abaixo, dê o nome NexusOS e toque em Adicionar.</li>
        <li>Toque em Conectar: o Claude abre esta página para você permitir.</li>
        <li>Pronto: no celular, é só conversar. O conector vale em todos os apps do Claude.</li>
      </ol>
      {/* O endereço fica numa linha só: quebrado no meio ("/m" e "cp"), parece outro endereço. */}
      <code className="numero sem-barra block overflow-x-auto rounded-lg bg-surface-2 px-3 py-2 text-xs whitespace-nowrap sm:text-sm">
        {endereco}
      </code>
      <button
        type="button"
        className={`${botaoConta} self-start`}
        onClick={() => void navigator.clipboard.writeText(endereco).then(() => setCopiado(true))}
      >
        <Copy aria-hidden="true" className="size-4" />
        {copiado ? 'Copiado' : 'Copiar endereço'}
      </button>
    </>
  )

  if (conectado) {
    return (
      <div className="flex flex-col gap-3">
        <p className="flex items-center gap-2 font-semibold">
          <CircleCheck aria-hidden="true" className="size-5 text-riqueza" />
          App do Claude conectado
        </p>
        <p className="text-sm text-text-muted">Converse com o Claude para registrar treino, ver a última vez e o treino do dia.</p>
        <a href={URL_CLAUDE} target="_blank" rel="noopener noreferrer" className={`${botaoConta} self-start`}>
          <Sparkles aria-hidden="true" className="size-4 text-xp" />
          Abrir o Claude
        </a>
        <details className="group">
          <summary className="cursor-pointer text-sm font-medium text-text-muted">Como conectar</summary>
          <div className="mt-3 flex flex-col gap-3">{passos}</div>
        </details>
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-3">
      <p className="flex items-center gap-2 font-semibold">
        <Smartphone aria-hidden="true" className="size-5" />
        No app do Claude (celular e claude.ai)
      </p>
      {passos}
    </div>
  )
}
