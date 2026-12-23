import type { Plato } from './tipos'

export const ENDERECO_DA_ANALISE = '/progresso?visao=geral'

// Para onde cada aviso leva: o lugar em que se resolve, já aberto no exercício. `soVer` é quando
// não há nada a preencher agora, só no próximo treino.
export function correcaoDoPlato(p: Plato): { para: string; rotulo: string; soVer?: boolean } {
  if (p.a_fazer) return { para: `/treino?exercicio=${p.exercicio_id}`, rotulo: 'Abrir no treino de agora' }
  if (p.causa === 'sem_sobra') return { para: `/treino/sobra/${p.sessao_id}/${p.exercicio_id}`, rotulo: 'Responder agora' }
  if (p.no_plano && p.causa !== 'sobra_forca') return { para: `/planos?exercicio=${p.exercicio_id}&ajuste=${p.causa}`, rotulo: 'Ajustar no plano' }
  return { para: `/progresso/${p.exercicio_id}`, rotulo: 'Ver a evolução', soVer: true }
}
