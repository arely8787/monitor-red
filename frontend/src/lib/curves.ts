/**
 * Curvas para gráficas.
 *
 * Interpolación cúbica monótona (Fritsch–Carlson): la curva pasa por cada
 * dato y nunca inventa picos ni valles que no existen. Una "smooth" común
 * (como la de la gráfica anterior) puede subir por encima del máximo real o
 * bajar de cero entre dos puntos; en un monitor eso es mentir.
 */

export type Interpolador = (x: number) => number

export function monotona (xs: number[], ys: number[]): Interpolador {
  const n = xs.length
  if (n === 0) return () => 0
  if (n === 1) return () => ys[0]!

  const dx: number[] = []
  const m: number[] = []
  for (let i = 0; i < n - 1; i++) {
    dx.push(xs[i + 1]! - xs[i]!)
    m.push((ys[i + 1]! - ys[i]!) / dx[i]!)
  }

  // Tangentes iniciales
  const t: number[] = [m[0]!]
  for (let i = 1; i < n - 1; i++) {
    t.push(m[i - 1]! * m[i]! <= 0 ? 0 : (m[i - 1]! + m[i]!) / 2)
  }
  t.push(m[n - 2]!)

  // Ajuste de Fritsch–Carlson: limita las tangentes para conservar la monotonía.
  for (let i = 0; i < n - 1; i++) {
    if (m[i] === 0) {
      t[i] = 0
      t[i + 1] = 0
      continue
    }
    const a = t[i]! / m[i]!
    const b = t[i + 1]! / m[i]!
    const s = a * a + b * b
    if (s > 9) {
      const k = 3 / Math.sqrt(s)
      t[i] = k * a * m[i]!
      t[i + 1] = k * b * m[i]!
    }
  }

  return (x: number) => {
    if (x <= xs[0]!) return ys[0]!
    if (x >= xs[n - 1]!) return ys[n - 1]!
    let i = 0
    while (i < n - 2 && x > xs[i + 1]!) i++
    const h = dx[i]!
    const u = (x - xs[i]!) / h
    const u2 = u * u
    const u3 = u2 * u
    return (2 * u3 - 3 * u2 + 1) * ys[i]!
      + (u3 - 2 * u2 + u) * h * t[i]!
      + (-2 * u3 + 3 * u2) * ys[i + 1]!
      + (u3 - u2) * h * t[i + 1]!
  }
}

/**
 * Remuestrea una serie de n puntos (repartidos de 0 a 1) en k puntos.
 * Sirve para transformar una serie en otra de distinta longitud: ambas se
 * llevan a la misma cantidad de puntos y se interpola valor a valor.
 */
export function remuestrear (valores: number[], k: number): number[] {
  const n = valores.length
  if (n === 0) return Array.from({ length: k }, () => 0)
  const xs = valores.map((_, i) => (n === 1 ? 0 : i / (n - 1)))
  const f = monotona(xs, valores)
  return Array.from({ length: k }, (_, j) => f(j / (k - 1)))
}

/** Path SVG de una serie ya muestreada en coordenadas de píxel. */
export function trazo (pts: [number, number][]): string {
  if (!pts.length) return ''
  let d = `M${pts[0]![0].toFixed(2)} ${pts[0]![1].toFixed(2)}`
  for (let i = 1; i < pts.length; i++) d += `L${pts[i]![0].toFixed(2)} ${pts[i]![1].toFixed(2)}`
  return d
}

/** Smootherstep: sin velocidad ni aceleración en los extremos. */
export const suave = (t: number) => t * t * t * (t * (t * 6 - 15) + 10)

/**
 * Path SVG suave a partir de puntos con x creciente: curvas de Bézier con
 * tangentes monótonas. Pasa por cada punto y no se sale de sus valores, así
 * que sirve para datos en vivo sin inventar picos.
 */
export function trazoSuave (pts: [number, number][]): string {
  const n = pts.length
  if (n < 3) return trazo(pts)

  const dx: number[] = []
  const m: number[] = []
  for (let i = 0; i < n - 1; i++) {
    const h = pts[i + 1]![0] - pts[i]![0]
    dx.push(h)
    m.push(h === 0 ? 0 : (pts[i + 1]![1] - pts[i]![1]) / h)
  }

  const t: number[] = [m[0]!]
  for (let i = 1; i < n - 1; i++) t.push(m[i - 1]! * m[i]! <= 0 ? 0 : (m[i - 1]! + m[i]!) / 2)
  t.push(m[n - 2]!)

  for (let i = 0; i < n - 1; i++) {
    if (m[i] === 0) {
      t[i] = 0
      t[i + 1] = 0
      continue
    }
    const a = t[i]! / m[i]!
    const b = t[i + 1]! / m[i]!
    const s = a * a + b * b
    if (s > 9) {
      const k = 3 / Math.sqrt(s)
      t[i] = k * a * m[i]!
      t[i + 1] = k * b * m[i]!
    }
  }

  const f = (v: number) => v.toFixed(2)
  let d = `M${f(pts[0]![0])} ${f(pts[0]![1])}`
  for (let i = 0; i < n - 1; i++) {
    const [x0, y0] = pts[i]!
    const [x1, y1] = pts[i + 1]!
    const h = dx[i]! / 3
    d += `C${f(x0 + h)} ${f(y0 + t[i]! * h)} ${f(x1 - h)} ${f(y1 - t[i + 1]! * h)} ${f(x1)} ${f(y1)}`
  }
  return d
}
