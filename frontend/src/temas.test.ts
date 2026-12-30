/**
 * Tests del módulo puro de temas (T108): lista de 6 temas, validación,
 * normalización hexadecimal, luminancia relativa WCAG 2.1 y contraste
 * automático `textoSobreColor`.
 *
 *   docker compose run --rm app sh -c \
 *     'cd frontend && ./node_modules/.bin/esbuild src/temas.test.ts \
 *       --bundle --platform=node --format=cjs --outfile=/tmp/temas.test.cjs \
 *       && node /tmp/temas.test.cjs'
 */
import {
  COLOR_SOLIDO_DEFECTO,
  COLORES_SOLIDOS_PRESET,
  definicionTema,
  esTemaValido,
  luminanciaRelativa,
  normalizarHex,
  TEMA_DEFECTO,
  TEMAS,
  textoSobreColor,
} from './temas_puro';

let comprobaciones = 0;

function comprueba(nombre: string, obtenido: unknown, esperado: unknown): void {
  comprobaciones += 1;
  const a = JSON.stringify(obtenido);
  const b = JSON.stringify(esperado);
  if (a !== b) {
    throw new Error(`${nombre}: obtenido ${a}, esperado ${b}`);
  }
}

function compruebaCerca(nombre: string, obtenido: number, esperado: number, tol = 0.0005): void {
  comprobaciones += 1;
  if (Math.abs(obtenido - esperado) > tol) {
    throw new Error(`${nombre}: obtenido ${obtenido}, esperado ${esperado} (±${tol})`);
  }
}

function contraste(a: string, b: string): number {
  const la = luminanciaRelativa(a);
  const lb = luminanciaRelativa(b);
  return (Math.max(la, lb) + 0.05) / (Math.min(la, lb) + 0.05);
}

// 1. Catálogo de los 6 temas oficiales.
comprueba('total de temas', TEMAS.length, 6);
comprueba(
  'ids de temas en orden',
  TEMAS.map((t) => t.id),
  ['esmeralda', 'cyberpunk', 'cute', 'cinnamoroll', 'pixelart', 'solido']
);
comprueba('tema por defecto', TEMA_DEFECTO, 'esmeralda');
comprueba('esmeralda oscuro', definicionTema('esmeralda').esClaro, false);
comprueba('esmeralda fondoRgb', definicionTema('esmeralda').fondoRgb, [9, 13, 22]);
comprueba('cyberpunk fondoRgb', definicionTema('cyberpunk').fondoRgb, [10, 10, 13]);
comprueba('cute esClaro', definicionTema('cute').esClaro, true);
comprueba('cute fondoRgb', definicionTema('cute').fondoRgb, [255, 245, 249]);
comprueba('cinnamoroll esClaro', definicionTema('cinnamoroll').esClaro, true);
comprueba('cinnamoroll fondoRgb', definicionTema('cinnamoroll').fondoRgb, [240, 248, 255]);
comprueba('pixelart fondoRgb', definicionTema('pixelart').fondoRgb, [24, 20, 37]);
comprueba('solido fondoRgb', definicionTema('solido').fondoRgb, [17, 19, 24]);

// 2. Presets de color sólido.
comprueba('presets sólidos', COLORES_SOLIDOS_PRESET, [
  '#6366f1',
  '#f43f5e',
  '#f59e0b',
  '#06b6d4',
  '#a855f7',
  '#22c55e',
]);
comprueba('color sólido defecto', COLOR_SOLIDO_DEFECTO, '#6366f1');

// 3. Validación esTemaValido.
for (const id of ['esmeralda', 'cyberpunk', 'cute', 'cinnamoroll', 'pixelart', 'solido']) {
  comprueba(`esTemaValido(${id})`, esTemaValido(id), true);
}
comprueba('esTemaValido vacio', esTemaValido(''), false);
comprueba('esTemaValido desconocido', esTemaValido('oscuro'), false);
comprueba('esTemaValido mayusculas', esTemaValido('Cyberpunk'), false);
comprueba('esTemaValido null', esTemaValido(null), false);
comprueba('esTemaValido undefined', esTemaValido(undefined), false);
comprueba('esTemaValido numero', esTemaValido(42), false);

// 4. Normalización hex.
comprueba('normalizarHex corto', normalizarHex('#abc'), '#aabbcc');
comprueba('normalizarHex corto mayus', normalizarHex('  #F0A  '), '#ff00aa');
comprueba('normalizarHex largo mayus', normalizarHex('#AABBCC'), '#aabbcc');
comprueba('normalizarHex largo espacios', normalizarHex(' #123456 '), '#123456');
comprueba('normalizarHex sin #', normalizarHex('6366f1'), COLOR_SOLIDO_DEFECTO);
comprueba('normalizarHex longitud invalida', normalizarHex('#12345'), COLOR_SOLIDO_DEFECTO);
comprueba('normalizarHex caracter invalido', normalizarHex('#zzzzzz'), COLOR_SOLIDO_DEFECTO);
comprueba('normalizarHex null', normalizarHex(null), COLOR_SOLIDO_DEFECTO);
comprueba('normalizarHex respaldo custom', normalizarHex('malo', '#000000'), '#000000');

// 5. Luminancia relativa WCAG 2.1.
compruebaCerca('luminancia negro', luminanciaRelativa('#000000'), 0, 0.0001);
compruebaCerca('luminancia blanco', luminanciaRelativa('#ffffff'), 1, 0.0001);
compruebaCerca('luminancia rojo puro', luminanciaRelativa('#ff0000'), 0.2126, 0.001);
compruebaCerca('luminancia verde puro', luminanciaRelativa('#00ff00'), 0.7152, 0.001);
compruebaCerca('luminancia azul puro', luminanciaRelativa('#0000ff'), 0.0722, 0.001);

// 6. textoSobreColor y garantía WCAG >= 4.5:1.
comprueba('texto sobre amarillo claro', textoSobreColor('#f59e0b'), '#090d16');
comprueba('texto sobre cian claro', textoSobreColor('#06b6d4'), '#090d16');
comprueba('texto sobre verde claro', textoSobreColor('#22c55e'), '#090d16');
comprueba('texto sobre blanco', textoSobreColor('#ffffff'), '#090d16');
comprueba('texto sobre negro', textoSobreColor('#000000'), '#ffffff');
comprueba('texto sobre indigo', textoSobreColor('#6366f1'), '#ffffff');
comprueba('texto sobre carmesi', textoSobreColor('#be123c'), '#ffffff');

const coloresPrueba = [
  ...COLORES_SOLIDOS_PRESET,
  '#000000',
  '#ffffff',
  '#777777',
  '#767676',
  '#808080',
  '#ff1675',
  '#74d4dc',
  '#ec4899',
  '#0284c7',
];
for (const hex of coloresPrueba) {
  const fg = textoSobreColor(hex);
  const otro = fg === '#ffffff' ? '#090d16' : '#ffffff';
  const ratioGanador = contraste(hex, fg);
  const ratioOtro = contraste(hex, otro);
  comprobaciones += 1;
  if (ratioGanador < ratioOtro) {
    throw new Error(
      `textoSobreColor(${hex}) eligió ${fg} (${ratioGanador.toFixed(2)}) en vez de ${otro} (${ratioOtro.toFixed(2)})`
    );
  }
  comprobaciones += 1;
  if (ratioGanador < 4.2) {
    throw new Error(
      `contraste demasiado bajo para ${hex} con ${fg}: ${ratioGanador.toFixed(2)}:1 (< 4.2)`
    );
  }
}

console.log(`OK (${comprobaciones} comprobaciones)`);
