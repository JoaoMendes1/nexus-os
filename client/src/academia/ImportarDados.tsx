import { Upload } from 'lucide-react'
import { useState, type ChangeEvent } from 'react'
import { api, ErroApi } from '../api/cliente'
import { mensagemDeErro } from '../auth/passkey'

type Resumo = { exercicios: number; treinos: number; sessoes: number; sessoes_puladas: number; series: number; xp: number }

// Envia o arquivo JSON de importação (formato em docs/exemplos/importacao.exemplo.json).
// O arquivo é lido no aparelho e vai direto para o servidor: não fica guardado em lugar
// nenhum além do banco.
export function ImportarDados() {
  const [resumo, setResumo] = useState<Resumo | null>(null)
  const [erro, setErro] = useState<{ mensagem: string; detalhes: string[] } | null>(null)
  const [ocupado, setOcupado] = useState(false)

  async function escolher(e: ChangeEvent<HTMLInputElement>) {
    const arquivo = e.target.files?.[0]
    e.target.value = '' // o mesmo arquivo pode ser escolhido de novo depois de corrigido
    if (!arquivo) return
    setResumo(null)
    setErro(null)
    let conteudo: unknown
    try {
      conteudo = JSON.parse(await arquivo.text())
    } catch {
      setErro({ mensagem: 'O arquivo não é um JSON válido.', detalhes: [] })
      return
    }
    setOcupado(true)
    try {
      setResumo((await api<{ resumo: Resumo }>('/api/academia/importacao', { metodo: 'POST', corpo: conteudo })).resumo)
    } catch (err) {
      setErro({ mensagem: mensagemDeErro(err), detalhes: err instanceof ErroApi ? err.detalhes : [] })
    } finally {
      setOcupado(false)
    }
  }

  return (
    <div className="flex flex-col gap-3">
      <p className="text-sm text-text-muted">
        Traz catálogo, plano e histórico de um arquivo JSON. Importar de novo atualiza o plano e não duplica treinos. O plano
        importado vira o ativo.
      </p>
      <label
        className={`flex cursor-pointer items-center justify-center gap-2 self-start rounded-xl border border-border px-4 py-2.5 text-sm font-medium hover:bg-surface-2 ${
          ocupado ? 'pointer-events-none opacity-60' : ''
        }`}
      >
        <Upload aria-hidden="true" className="size-4" />
        {ocupado ? 'Importando…' : 'Escolher arquivo JSON'}
        <input type="file" accept="application/json,.json" className="sr-only" onChange={(e) => void escolher(e)} />
      </label>
      {resumo && (
        <p role="status" className="text-sm">
          Importado: {resumo.exercicios} exercícios, {resumo.treinos} treinos no plano, {resumo.sessoes} treinos do histórico (
          {resumo.series} séries)
          {resumo.sessoes_puladas > 0 && `; ${resumo.sessoes_puladas} já estavam no app e foram pulados`}.
          {resumo.xp > 0 && ` Os treinos do histórico renderam ${resumo.xp} pontos.`}
        </p>
      )}
      {erro && (
        <div role="alert" className="rounded-xl border border-forca px-4 py-3 text-sm">
          <p className="font-semibold">{erro.mensagem}</p>
          {erro.detalhes.length > 0 && (
            <ul className="mt-2 list-disc pl-5">
              {erro.detalhes.map((d) => (
                <li key={d} className="numero text-xs">
                  {d}
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </div>
  )
}
