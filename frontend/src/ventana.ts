export const FILAS_INICIAL = 5;
export const FILAS_TRAMO = 4;
export const COLUMNAS_POR_DEFECTO = 4;
export const RETARDO_POR_COLUMNA_MS = 50;
export const RETARDO_MAXIMO_MS = 300;

export function normalizarColumnas(n: number): number {
  if (!Number.isFinite(n) || n < 1) return COLUMNAS_POR_DEFECTO;
  return Math.floor(n);
}

export function tamanoInicial(total: number, columnas: number): number {
  if (!Number.isFinite(total) || total <= 0) return 0;
  return Math.min(total, FILAS_INICIAL * normalizarColumnas(columnas));
}

export function siguienteTamano(actual: number, total: number, columnas: number): number {
  if (!Number.isFinite(total) || total <= 0) return 0;
  const base = Number.isFinite(actual) ? actual : 0;
  if (base >= total) return total;
  const cols = normalizarColumnas(columnas);
  const objetivo = base + FILAS_TRAMO * cols;
  const redondeado = Math.ceil(objetivo / cols) * cols;
  const limitado = Math.min(redondeado, total);
  return Math.max(limitado, Math.min(base, total));
}

export function cubrirIndice(
  actual: number,
  indice: number,
  total: number,
  columnas: number
): number {
  if (!Number.isFinite(total) || total <= 0) return 0;
  const base = Number.isFinite(actual) && actual >= 0 ? actual : 0;
  let idx = Number.isFinite(indice) ? indice : 0;
  if (idx < 0) idx = 0;
  if (idx >= total) return total;
  const cols = normalizarColumnas(columnas);
  const necesario = Math.ceil((idx + 1) / cols) * cols;
  const limitado = Math.min(necesario, total);
  return Math.max(limitado, Math.min(base, total));
}

export function retardoEntrada(indice: number, columnas: number): number {
  const cols = normalizarColumnas(columnas);
  let idx = Number.isFinite(indice) ? indice : 0;
  if (idx < 0) idx = 0;
  const columna = idx % cols;
  return Math.min(columna * RETARDO_POR_COLUMNA_MS, RETARDO_MAXIMO_MS);
}

export function claveVentana(provider: string, animeID: string): string {
  return `${provider}:${animeID}`;
}

const visiblesPorClave = new Map<string, number>();

export function recordarVisibles(clave: string, n: number): void {
  if (!Number.isFinite(n) || n < 0) return;
  visiblesPorClave.set(clave, n);
}

export function recuperarVisibles(clave: string): number | undefined {
  return visiblesPorClave.get(clave);
}

export function olvidarVisibles(clave: string): void {
  visiblesPorClave.delete(clave);
}

export const TAMANO_RANGO_EPISODIOS = 50;

export interface RangoEpisodios {
  indice: number;       // 0, 1, 2...
  inicioIndice: number; // índice inclusivo en la lista ascendente
  finIndice: number;    // índice exclusivo en la lista ascendente
  desdeNumero: number;  // número del primer episodio del bloque
  hastaNumero: number;  // número del último episodio del bloque
  etiqueta: string;     // ej. "1 – 50"
}

export function calcularRangosEpisodios(
  numerosOrdenadosAsc: readonly number[],
  tamanoBloque: number = TAMANO_RANGO_EPISODIOS
): RangoEpisodios[] {
  const bloque =
    Number.isFinite(tamanoBloque) && tamanoBloque >= 1
      ? Math.floor(tamanoBloque)
      : TAMANO_RANGO_EPISODIOS;
  const total = numerosOrdenadosAsc.length;
  if (total <= bloque) return [];

  const rangos: RangoEpisodios[] = [];
  for (let inicio = 0, indice = 0; inicio < total; inicio += bloque, indice += 1) {
    const fin = Math.min(inicio + bloque, total);
    const desdeNumero = numerosOrdenadosAsc[inicio];
    const hastaNumero = numerosOrdenadosAsc[fin - 1];
    const etiqueta =
      fin - inicio === 1 ? `${desdeNumero}` : `${desdeNumero} – ${hastaNumero}`;
    rangos.push({
      indice,
      inicioIndice: inicio,
      finIndice: fin,
      desdeNumero,
      hastaNumero,
      etiqueta,
    });
  }
  return rangos;
}

export function buscarIndicePorNumeroEpisodio(
  numeros: readonly number[],
  objetivo: number
): number {
  if (numeros.length === 0 || !Number.isFinite(objetivo) || objetivo <= 0) {
    return -1;
  }

  let mejorIndice = -1;
  let mejorDistancia = Infinity;

  for (let i = 0; i < numeros.length; i += 1) {
    const n = numeros[i];
    if (n === objetivo) return i;
    const distancia = Math.abs(n - objetivo);
    if (distancia < mejorDistancia) {
      mejorDistancia = distancia;
      mejorIndice = i;
    }
  }

  return mejorIndice;
}
