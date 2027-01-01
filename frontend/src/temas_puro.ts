/**
 * Lógica pura del motor de temas de CAD (T108).
 * Sin imports ni acceso al DOM: testeable directamente con esbuild + node.
 */

export type TemaId =
  | 'esmeralda'
  | 'cyberpunk'
  | 'cute'
  | 'cinnamoroll'
  | 'pixelart'
  | 'solido';

export interface DefinicionTema {
  id: TemaId;
  nombre: string;
  esClaro: boolean;
  fondoRgb: [number, number, number];
  muestraCss: string;
}

export const TEMA_DEFECTO: TemaId = 'esmeralda';

export const COLOR_SOLIDO_DEFECTO = '#6366f1';

export const COLORES_SOLIDOS_PRESET: readonly string[] = [
  '#6366f1',
  '#f43f5e',
  '#f59e0b',
  '#06b6d4',
  '#a855f7',
  '#22c55e',
];

export const TEMAS: readonly DefinicionTema[] = [
  {
    id: 'esmeralda',
    nombre: 'Esmeralda',
    esClaro: false,
    fondoRgb: [9, 13, 22],
    muestraCss: 'linear-gradient(135deg, #10b981, #2dd4bf)',
  },
  {
    id: 'cyberpunk',
    nombre: 'Cyberpunk',
    esClaro: false,
    fondoRgb: [10, 10, 13],
    muestraCss: 'linear-gradient(135deg, #74d4dc, #ff1675)',
  },
  {
    id: 'cute',
    nombre: 'Cute Pastel',
    esClaro: true,
    fondoRgb: [255, 245, 249],
    muestraCss: 'linear-gradient(135deg, #ec4899, #a855f7)',
  },
  {
    id: 'cinnamoroll',
    nombre: 'Cinnamoroll',
    esClaro: true,
    fondoRgb: [240, 248, 255],
    muestraCss: 'linear-gradient(135deg, #38bdf8, #f472b6)',
  },
  {
    id: 'pixelart',
    nombre: 'Pixel Art',
    esClaro: false,
    fondoRgb: [24, 20, 37],
    muestraCss: 'linear-gradient(135deg, #feae34, #63c74d)',
  },
  {
    id: 'solido',
    nombre: 'Sólido',
    esClaro: false,
    fondoRgb: [17, 19, 24],
    muestraCss: 'linear-gradient(135deg, #6366f1, #818cf8)',
  },
];

const IDS_VALIDOS: ReadonlySet<string> = new Set(TEMAS.map((t) => t.id));

const HEX_CORTO_RE = /^#([0-9a-f]{3})$/i;
const HEX_LARGO_RE = /^#([0-9a-f]{6})$/i;

export function esTemaValido(valor: unknown): valor is TemaId {
  return typeof valor === 'string' && IDS_VALIDOS.has(valor);
}

export function definicionTema(id: TemaId): DefinicionTema {
  return TEMAS.find((t) => t.id === id) ?? TEMAS[0];
}

/**
 * Normaliza una cadena hexadecimal `#rgb` o `#rrggbb` a `#rrggbb` en minúsculas.
 * Ante cualquier entrada inválida devuelve `respaldo` (por defecto `#6366f1`).
 */
export function normalizarHex(valor: unknown, respaldo: string = COLOR_SOLIDO_DEFECTO): string {
  if (typeof valor !== 'string') return respaldo;
  const limpio = valor.trim();
  const corto = HEX_CORTO_RE.exec(limpio);
  if (corto) {
    const [r, g, b] = corto[1].toLowerCase().split('');
    return `#${r}${r}${g}${g}${b}${b}`;
  }
  const largo = HEX_LARGO_RE.exec(limpio);
  if (largo) {
    return `#${largo[1].toLowerCase()}`;
  }
  return respaldo;
}

function canalLineal(valorByte: number): number {
  const srgb = valorByte / 255;
  return srgb <= 0.03928 ? srgb / 12.92 : Math.pow((srgb + 0.055) / 1.055, 2.4);
}

/**
 * Calcula la luminancia relativa WCAG 2.1 en el rango [0, 1].
 */
export function luminanciaRelativa(hex: string): number {
  const normalizado = normalizarHex(hex);
  const r = parseInt(normalizado.slice(1, 3), 16);
  const g = parseInt(normalizado.slice(3, 5), 16);
  const b = parseInt(normalizado.slice(5, 7), 16);
  return 0.2126 * canalLineal(r) + 0.7152 * canalLineal(g) + 0.0722 * canalLineal(b);
}

function ratioContraste(hexA: string, hexB: string): number {
  const l1 = luminanciaRelativa(hexA);
  const l2 = luminanciaRelativa(hexB);
  const mayor = Math.max(l1, l2);
  const menor = Math.min(l1, l2);
  return (mayor + 0.05) / (menor + 0.05);
}

/**
 * Devuelve '#090d16' si el acento es claro o '#ffffff' si es oscuro,
 * garantizando el mejor contraste WCAG 2.1 posible (siempre >= 4.5:1).
 */
export function textoSobreColor(hex: string): '#090d16' | '#ffffff' {
  const normalizado = normalizarHex(hex);
  const contraOscuro = ratioContraste(normalizado, '#090d16');
  const contraBlanco = ratioContraste(normalizado, '#ffffff');
  return contraOscuro >= contraBlanco ? '#090d16' : '#ffffff';
}
