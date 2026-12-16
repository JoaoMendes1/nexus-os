import { useState, type FormEvent } from 'react'
import { ehHalter, formatarNumero, lerNumero } from '../academia/formato'
import type { Exercicio } from '../academia/tipos'
import { botao, botaoSecundario, campo } from '../components/ui/classes'
import type { ValoresItem } from './tipos'

// Formulário de um exercício do plano, para editar ou para adicionar. Em aparelho por lado,
// a carga se digita por lado e vai no total, como no treino ao vivo.
export function FormItemDoPlano({
  exercicio,
  inicial,
  ocupado,
  rotuloEnviar,
  aoEnviar,
  aoCancelar,
}: {
  exercicio: Exercicio
  inicial: ValoresItem
  ocupado: boolean
  rotuloEnviar: string
  aoEnviar: (v: ValoresItem) => void
  aoCancelar: () => void
}) {
  const divisor = exercicio.por_lado ? 2 : 1
  const semCarga = exercicio.unidade_carga === 'peso_corporal'
  const [series, setSeries] = useState(String(inicial.series))
  const [repsMin, setRepsMin] = useState(String(inicial.reps_min))
  const [repsMax, setRepsMax] = useState(String(inicial.reps_max))
  const [carga, setCarga] = useState(inicial.carga_kg === null ? '' : formatarNumero(inicial.carga_kg / divisor))
  const [descanso, setDescanso] = useState(inicial.descanso_s === null ? '' : String(inicial.descanso_s))
  const [notas, setNotas] = useState(inicial.notas ?? '')
  const [sugerir, setSugerir] = useState(inicial.sugerir_progressao)
  const [erro, setErro] = useState('')

  function enviar(e: FormEvent) {
    e.preventDefault()
    const inteiro = (t: string) => (/^\d+$/.test(t.trim()) ? Number(t) : null)
    const s = inteiro(series)
    const rmin = inteiro(repsMin)
    const rmax = inteiro(repsMax)
    if (s === null || s < 1 || s > 20) return setErro('Séries: um número de 1 a 20.')
    if (rmin === null || rmax === null || rmin < 1 || rmax < rmin) return setErro('Repetições: o mínimo precisa ser 1 ou mais, e o máximo, pelo menos o mínimo.')
    const c = lerNumero(carga)
    if (carga.trim() && c === null) return setErro('A carga precisa ser um número, como 37,5.')
    const d = descanso.trim() ? inteiro(descanso) : null
    if (descanso.trim() && (d === null || d < 10 || d > 900)) return setErro('Descanso: de 10 a 900 segundos.')
    setErro('')
    aoEnviar({
      series: s,
      reps_min: rmin,
      reps_max: rmax,
      carga_kg: semCarga || c === null ? null : Math.round(c * divisor * 100) / 100,
      descanso_s: d,
      sugerir_progressao: sugerir,
      notas: notas.trim() || null,
    })
  }

  const numero = `${campo} numero text-center`
  return (
    <form onSubmit={enviar} className="flex flex-col gap-3" noValidate>
      <div className="grid grid-cols-3 gap-2">
        <label className="flex flex-col gap-1 text-sm font-medium">
          Séries
          <input className={numero} inputMode="numeric" value={series} onChange={(e) => setSeries(e.target.value)} />
        </label>
        <label className="flex flex-col gap-1 text-sm font-medium">
          Repetições (mín.)
          <input className={numero} inputMode="numeric" value={repsMin} onChange={(e) => setRepsMin(e.target.value)} />
        </label>
        <label className="flex flex-col gap-1 text-sm font-medium">
          Repetições (máx.)
          <input className={numero} inputMode="numeric" value={repsMax} onChange={(e) => setRepsMax(e.target.value)} />
        </label>
      </div>
      <div className="grid grid-cols-2 gap-2">
        {!semCarga && (
          <label className="flex flex-col gap-1 text-sm font-medium">
            {!exercicio.por_lado ? 'Peso (kg)' : ehHalter(exercicio) ? 'Peso em cada halter (kg)' : 'Peso de cada lado (kg)'}
            <input className={numero} inputMode="decimal" placeholder="opcional" value={carga} onChange={(e) => setCarga(e.target.value)} />
          </label>
        )}
        <label className="flex flex-col gap-1 text-sm font-medium">
          Descanso (segundos)
          <input className={numero} inputMode="numeric" placeholder="90" value={descanso} onChange={(e) => setDescanso(e.target.value)} />
        </label>
      </div>
      <label className="flex flex-col gap-1 text-sm font-medium">
        Notas
        <textarea className={campo} rows={2} value={notas} onChange={(e) => setNotas(e.target.value)} />
      </label>
      {!semCarga && (
        <label className="flex items-start gap-2 text-sm">
          <input type="checkbox" className="mt-1 size-4" checked={sugerir} onChange={(e) => setSugerir(e.target.checked)} />
          <span>
            Avisar quando for hora de subir o peso
            <span className="block text-text-muted">Desligue quando o foco for a execução.</span>
          </span>
        </label>
      )}
      {erro && (
        <p role="alert" className="text-sm">
          {erro}
        </p>
      )}
      <div className="flex gap-2">
        <button type="button" className={`${botaoSecundario} flex-1`} onClick={aoCancelar}>
          Cancelar
        </button>
        <button type="submit" className={`${botao} flex-1`} disabled={ocupado}>
          {rotuloEnviar}
        </button>
      </div>
    </form>
  )
}
