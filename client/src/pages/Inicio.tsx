import { ClipboardList, Dumbbell, Play } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { academia } from '../academia/api'
import type { Estado } from '../academia/tipos'
import { api } from '../api/cliente'
import { CabecalhoPagina } from '../components/ui/CabecalhoPagina'
import { Cartao } from '../components/ui/Cartao'
import { EstadoVazio } from '../components/ui/EstadoVazio'
import { BarraXP } from '../xp/BarraXP'
import { ATIVOS, ATRIBUTOS, nomeDoMotivo, type ResumoXP } from '../xp/tipos'

export function Inicio() {
  const [xp, setXP] = useState<ResumoXP | null>(null)
  const [treino, setTreino] = useState<Estado | null>(null)

  useEffect(() => {
    api<ResumoXP>('/api/xp')
      .then(setXP)
      .catch(() => {})
    academia
      .estado()
      .then(setTreino)
      .catch(() => {})
  }, [])

  return (
    <>
      <CabecalhoPagina titulo="Início" />
      <div className="grid gap-4 lg:grid-cols-3">
        <div className="flex flex-col gap-4 lg:col-span-2">
          <Cartao titulo="Treino do dia">
            <TreinoDoDia estado={treino} />
          </Cartao>
          {xp && xp.extrato.length > 0 && (
            <Cartao titulo="Últimos pontos">
              <ul className="flex flex-col divide-y divide-border">
                {xp.extrato.slice(0, 6).map((l, i) => (
                  <li key={i} className="flex items-center gap-3 py-2">
                    <span className="flex-1">{nomeDoMotivo(l.motivo)}</span>
                    <span className="text-sm text-text-muted">
                      {new Date(l.quando).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })}
                    </span>
                    <span className="numero font-semibold text-xp">+{l.xp}</span>
                  </li>
                ))}
              </ul>
            </Cartao>
          )}
        </div>
        <div className="flex flex-col gap-4">
          <Cartao titulo="Personagem">
            <p className="font-display text-4xl font-bold">
              Nível <span className="numero text-xp">{xp?.geral.nivel ?? 1}</span>
            </p>
            {xp && (
              <div className="mt-3 flex flex-col gap-1.5">
                <BarraXP nivel={xp.geral} rotulo="XP do nível geral" />
                <p className="text-sm text-text-muted">
                  <span className="numero">{xp.geral.xp_no_nivel}</span> de <span className="numero">{xp.geral.xp_do_nivel}</span> XP
                  para o nível {xp.geral.nivel + 1}
                </p>
              </div>
            )}
            {xp && xp.geral.xp === 0 && (
              <p className="mt-2 text-sm text-text-muted">O XP começa a contar no primeiro treino concluído.</p>
            )}
          </Cartao>
          <Cartao titulo="Atributos">
            <ul className="flex flex-col gap-3">
              {(xp?.atributos ?? []).map((a) => {
                const info = ATRIBUTOS[a.atributo]
                const ativo = ATIVOS.includes(a.atributo)
                return (
                  <li key={a.atributo} className={`flex flex-col gap-1.5 ${ativo ? '' : 'opacity-50'}`}>
                    <div className="flex items-center gap-3">
                      <span aria-hidden="true" className={`flex size-9 items-center justify-center rounded-xl text-bg ${info.fundo}`}>
                        <Dumbbell className="size-5" />
                      </span>
                      <span className="flex-1">
                        <span className="block font-semibold">{info.nome}</span>
                        <span className="block text-sm text-text-muted">{ativo ? info.origem : `${info.origem} (em breve)`}</span>
                      </span>
                      <span className="numero text-sm text-text-muted">Nv {a.nivel}</span>
                    </div>
                    {ativo && <BarraXP nivel={a} rotulo={`XP de ${info.nome}`} />}
                  </li>
                )
              })}
            </ul>
          </Cartao>
        </div>
      </div>
    </>
  )
}

function TreinoDoDia({ estado }: { estado: Estado | null }) {
  if (estado === null) return <p className="text-text-muted">Carregando…</p>
  if (estado.sessao) {
    return (
      <Link to="/treino" className="flex items-center justify-between rounded-xl bg-surface-2 px-4 py-3 font-semibold">
        <span>{estado.sessao.treino ?? 'Treino livre'} em andamento</span>
        <Play aria-hidden="true" className="size-5" />
      </Link>
    )
  }
  if (estado.proximo) {
    return (
      <Link to="/treino" className="flex items-center justify-between rounded-xl bg-surface-2 px-4 py-3">
        <span>
          <span className="block text-sm text-text-muted">Próximo da sequência</span>
          <span className="font-display text-2xl font-bold">{estado.proximo.nome}</span>
        </span>
        <Play aria-hidden="true" className="size-6" />
      </Link>
    )
  }
  return (
    <EstadoVazio
      Icone={ClipboardList}
      titulo="Nenhum plano de treino ainda"
      texto="Importe o plano em Ajustes, ou comece um treino livre na aba Treino."
    />
  )
}
