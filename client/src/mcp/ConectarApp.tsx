import { Copy, Smartphone } from 'lucide-react'
import { useState } from 'react'

const botaoConta =
  'flex items-center justify-center gap-2 rounded-xl border border-border px-4 py-2.5 text-sm font-medium hover:bg-surface-2'

// Como ligar o app do Claude (celular, claude.ai, Desktop) ao NexusOS. O login é pelo OAuth:
// não há token para copiar, só o endereço.
export function ConectarApp() {
  const endereco = `${window.location.origin}/mcp`
  const [copiado, setCopiado] = useState(false)
  return (
    <div className="flex flex-col gap-3">
      <p className="flex items-center gap-2 font-semibold">
        <Smartphone aria-hidden="true" className="size-5" />
        No app do Claude (celular e claude.ai)
      </p>
      <ol className="flex list-decimal flex-col gap-1 pl-5 text-sm">
        <li>
          Em <strong>claude.ai</strong>, abra Configurações → Conectores → Adicionar → Adicionar conector personalizado.
        </li>
        <li>Cole o endereço abaixo, dê o nome NexusOS e toque em Adicionar.</li>
        <li>Toque em Conectar: o Claude abre esta página para você permitir.</li>
        <li>Pronto: no celular, é só conversar. O conector vale em todos os apps do Claude.</li>
      </ol>
      <div className="flex flex-wrap items-center gap-2">
        <code className="numero rounded-lg bg-surface-2 px-2 py-1.5 text-sm break-all">{endereco}</code>
        <button
          type="button"
          className={botaoConta}
          onClick={() => void navigator.clipboard.writeText(endereco).then(() => setCopiado(true))}
        >
          <Copy aria-hidden="true" className="size-4" />
          {copiado ? 'Copiado' : 'Copiar endereço'}
        </button>
      </div>
    </div>
  )
}
