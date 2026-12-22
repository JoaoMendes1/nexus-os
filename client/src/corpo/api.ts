import { api } from '../api/cliente'
import type { Medida, Registro } from './medidas'

const base = '/api/corpo'

type Resposta = { registros: Registro[] }

// Toda escrita devolve a lista inteira, do dia mais antigo ao mais novo.
export const corpo = {
  registros: () => api<Resposta>(base).then((r) => r.registros),
  // null apaga aquela medida do dia; a que não vai no pedido fica como está.
  salvar: (dia: string, valores: Partial<Record<Medida, number | null>>) =>
    api<Resposta>(`${base}/${dia}`, { metodo: 'PUT', corpo: { valores } }).then((r) => r.registros),
  apagarDia: (dia: string) => api<Resposta>(`${base}/${dia}`, { metodo: 'DELETE' }).then((r) => r.registros),
}
