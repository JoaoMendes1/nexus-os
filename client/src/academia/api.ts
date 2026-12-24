import { api } from '../api/cliente'
import type {
  ComoComecar,
  Estado,
  Exercicio,
  ItemDoDia,
  NovoExercicio,
  PedidoTreinoFeito,
  SobrasDoExercicio,
  TreinoEditado,
  TreinoFeito,
  TreinoParaEditar,
  ValoresSerie,
} from './tipos'

// Toda rota do treino devolve o Estado inteiro: a tela só troca o que tem pelo que chegou.
const base = '/api/academia'

export const academia = {
  estado: () => api<Estado>(`${base}/treino-atual`),
  exercicios: () => api<{ exercicios: Exercicio[] }>(`${base}/exercicios`).then((r) => r.exercicios),
  criarExercicio: (novo: NovoExercicio) =>
    api<{ exercicio: Exercicio }>(`${base}/exercicios`, { metodo: 'POST', corpo: novo }).then((r) => r.exercicio),
  editarExercicio: (id: number, dados: NovoExercicio) =>
    api<{ exercicio: Exercicio }>(`${base}/exercicios/${id}`, { metodo: 'PUT', corpo: dados }).then((r) => r.exercicio),
  salvarFoto: (id: number, dadosBase64: string, mimeType: string) =>
    api<{ tem_foto: boolean }>(`${base}/exercicios/${id}/foto`, {
      metodo: 'PUT',
      corpo: { dados_base64: dadosBase64, mime_type: mimeType },
    }),
  apagarFoto: (id: number) => api<void>(`${base}/exercicios/${id}/foto`, { metodo: 'DELETE' }),
  urlFoto: (id: number, versao?: number) => `${base}/exercicios/${id}/foto${versao ? `?v=${versao}` : ''}`,

  // curto: só os exercícios da versão curta. semReposicao: sem o que faltou em outro treino.
  // leve: menos séries, sem subir a carga. semEnxugar: faz também o que o app tirou por excesso.
  comecar: (treinoId: number | null, { curto = false, semReposicao = false, leve = false, semEnxugar = false }: ComoComecar = {}) =>
    api<Estado>(`${base}/sessoes`, {
      metodo: 'POST',
      corpo: { treino_id: treinoId, curto, sem_reposicao: semReposicao, leve, sem_enxugar: semEnxugar },
    }),
  adicionar: (sessao: number, exercicioId: number) =>
    api<Estado>(`${base}/sessoes/${sessao}/exercicios`, { metodo: 'POST', corpo: { exercicio_id: exercicioId } }),
  trocar: (sessao: number, item: number, exercicioId: number) =>
    api<Estado>(`${base}/sessoes/${sessao}/exercicios/${item}/trocar`, {
      metodo: 'POST',
      corpo: { exercicio_id: exercicioId },
    }),
  // Substituto aprovado que ainda não está no catálogo: o servidor cadastra e troca.
  trocarPorAprovado: (sessao: number, item: number, nome: string) =>
    api<Estado>(`${base}/sessoes/${sessao}/exercicios/${item}/trocar`, { metodo: 'POST', corpo: { aprovado: nome } }),
  pular: (sessao: number, item: number, motivo: string) =>
    api<Estado>(`${base}/sessoes/${sessao}/exercicios/${item}/pulo`, { metodo: 'PUT', corpo: { motivo } }),
  desfazerPulo: (sessao: number, item: number) =>
    api<Estado>(`${base}/sessoes/${sessao}/exercicios/${item}/pulo`, { metodo: 'DELETE' }),
  // Aceita (tirar) ou recusa a sugestão de deixar o exercício de fora por excesso.
  decidirExcesso: (sessao: number, item: number, tirar: boolean) =>
    api<Estado>(`${base}/sessoes/${sessao}/exercicios/${item}/excesso`, { metodo: 'PUT', corpo: { tirar } }),
  // Texto vazio apaga.
  observar: (sessao: number, item: number, observacao: string) =>
    api<Estado>(`${base}/sessoes/${sessao}/exercicios/${item}/observacao`, { metodo: 'PUT', corpo: { observacao } }),
  // Junta dois cadastros do mesmo aparelho: tudo de `sai` passa para `fica`.
  juntar: (sai: number, fica: number) =>
    api<Estado>(`${base}/exercicios/${sai}/juntar`, { metodo: 'POST', corpo: { fica_id: fica } }),
  registrar: (sessao: number, item: number, valores: ValoresSerie) =>
    api<Estado>(`${base}/sessoes/${sessao}/series`, {
      metodo: 'POST',
      corpo: { sessao_exercicio_id: item, ...valores },
    }),
  corrigir: (serie: number, valores: ValoresSerie) =>
    api<Estado>(`${base}/series/${serie}`, { metodo: 'PUT', corpo: valores }),
  apagar: (serie: number) => api<Estado>(`${base}/series/${serie}`, { metodo: 'DELETE' }),
  concluir: (sessao: number, notas: string) =>
    api<Estado>(`${base}/sessoes/${sessao}/concluir`, { metodo: 'POST', corpo: { notas } }),
  descartar: (sessao: number) => api<Estado>(`${base}/sessoes/${sessao}`, { metodo: 'DELETE' }),

  modeloDoTreino: (treino: number) =>
    api<{ exercicios: ItemDoDia[] }>(`${base}/treinos-feitos/modelo?treino=${treino}`).then((r) => r.exercicios),
  registrarFeito: (pedido: PedidoTreinoFeito) =>
    api<TreinoFeito>(`${base}/treinos-feitos`, { metodo: 'POST', corpo: pedido }),
  sobras: (sessao: number, exercicio: number) => api<SobrasDoExercicio>(`${base}/treinos-feitos/${sessao}/sobras/${exercicio}`),
  anotarSobras: (sessao: number, exercicio: number, series: { id: number; rir: number }[]) =>
    api<void>(`${base}/treinos-feitos/${sessao}/sobras/${exercicio}`, { metodo: 'PUT', corpo: { series } }),
  treinoFeito: (sessao: number) => api<TreinoParaEditar>(`${base}/treinos-feitos/${sessao}`),
  editarFeito: (sessao: number, pedido: PedidoTreinoFeito) =>
    api<TreinoEditado>(`${base}/treinos-feitos/${sessao}`, { metodo: 'PUT', corpo: pedido }),
}
