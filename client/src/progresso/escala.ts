// Marcas "redondas" do eixo Y (0, 2,5, 5, 10, 20...), cobrindo do menor ao maior valor.
// O eixo não começa no zero: num gráfico de linha o que importa é a variação, e começar no
// zero achataria a evolução de 40 para 45 kg numa linha reta.
export function marcasDoEixo(min: number, max: number, quantas = 4): number[] {
  if (min === max) {
    const folga = min === 0 ? 1 : Math.abs(min) * 0.1
    min -= folga
    max += folga
  }
  const bruto = (max - min) / quantas
  const potencia = 10 ** Math.floor(Math.log10(bruto))
  const passo = [1, 2, 2.5, 5, 10].map((m) => m * potencia).find((p) => p >= bruto) ?? 10 * potencia
  const inicio = Math.floor(min / passo) * passo
  const marcas: number[] = []
  for (let v = inicio; v <= max + passo * 1e-9; v += passo) marcas.push(Number(v.toFixed(6)))
  if (marcas[marcas.length - 1] < max) marcas.push(Number((marcas[marcas.length - 1] + passo).toFixed(6)))
  return marcas
}

// Escolhe quais pontos ganham data no eixo X sem que os rótulos se encostem: o primeiro, o
// último e os do meio que couberem.
export function rotulosDoEixoX(xs: number[], larguraRotulo: number): number[] {
  if (xs.length === 0) return []
  const escolhidos = [0]
  const ultimo = xs.length - 1
  for (let i = 1; i < ultimo; i++) {
    const anterior = xs[escolhidos[escolhidos.length - 1]]
    if (xs[i] - anterior >= larguraRotulo && xs[ultimo] - xs[i] >= larguraRotulo) escolhidos.push(i)
  }
  if (ultimo > 0 && xs[ultimo] - xs[escolhidos[escolhidos.length - 1]] >= larguraRotulo) escolhidos.push(ultimo)
  return escolhidos
}
