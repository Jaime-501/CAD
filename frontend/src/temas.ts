/**
 * Stores reactivos y sincronización DOM/ventana nativa del motor de temas (T108).
 */
import { writable, type Writable } from 'svelte/store';
import { ventanaColorFondo, ventanaTemaNativo } from './api';
import {
  COLOR_SOLIDO_DEFECTO,
  definicionTema,
  esTemaValido,
  normalizarHex,
  TEMA_DEFECTO,
  textoSobreColor,
  type TemaId,
} from './temas_puro';

export {
  COLOR_SOLIDO_DEFECTO,
  COLORES_SOLIDOS_PRESET,
  definicionTema,
  esTemaValido,
  normalizarHex,
  TEMA_DEFECTO,
  TEMAS,
  textoSobreColor,
  type DefinicionTema,
  type TemaId,
} from './temas_puro';

const CLAVE_TEMA = 'cad.theme';
const CLAVE_COLOR_SOLIDO = 'cad.solidColor';

export const temaActual: Writable<TemaId> = writable(TEMA_DEFECTO);
export const colorSolido: Writable<string> = writable(COLOR_SOLIDO_DEFECTO);

function leerStorage(clave: string): string | null {
  try {
    if (typeof localStorage === 'undefined') return null;
    return localStorage.getItem(clave);
  } catch {
    return null;
  }
}

function escribirStorage(clave: string, valor: string): void {
  try {
    if (typeof localStorage === 'undefined') return;
    localStorage.setItem(clave, valor);
  } catch {
    // Storage no disponible o lleno: se ignora sin romper la UI.
  }
}

function aplicarColorAlDom(hex: string): void {
  if (typeof document === 'undefined') return;
  const raiz = document.documentElement;
  raiz.style.setProperty('--custom-accent', hex);
  raiz.style.setProperty('--custom-on-accent', textoSobreColor(hex));
}

function aplicarTemaAlDom(id: TemaId): void {
  const def = definicionTema(id);
  if (typeof document !== 'undefined') {
    const raiz = document.documentElement;
    raiz.dataset.theme = def.id;
    raiz.style.colorScheme = def.esClaro ? 'light' : 'dark';
  }
  ventanaTemaNativo(def.esClaro);
  ventanaColorFondo(...def.fondoRgb);
}

/** Aplica y persiste el tema indicado. Si es inválido cae a `esmeralda`. */
export function aplicarTema(id: TemaId): void {
  const valido: TemaId = esTemaValido(id) ? id : TEMA_DEFECTO;
  temaActual.set(valido);
  escribirStorage(CLAVE_TEMA, valido);
  aplicarTemaAlDom(valido);
}

/** Normaliza, aplica y persiste el color de acento libre para el tema `solido`. */
export function fijarColorSolido(hex: string): void {
  const normalizado = normalizarHex(hex, COLOR_SOLIDO_DEFECTO);
  colorSolido.set(normalizado);
  escribirStorage(CLAVE_COLOR_SOLIDO, normalizado);
  aplicarColorAlDom(normalizado);
}

/** Lee las preferencias persistidas y sincroniza DOM y ventana nativa al arrancar. */
export function inicializarTema(): void {
  const temaGuardado = leerStorage(CLAVE_TEMA);
  const tema: TemaId = esTemaValido(temaGuardado) ? temaGuardado : TEMA_DEFECTO;
  const colorGuardado = leerStorage(CLAVE_COLOR_SOLIDO);
  const color = normalizarHex(colorGuardado, COLOR_SOLIDO_DEFECTO);

  colorSolido.set(color);
  temaActual.set(tema);
  aplicarColorAlDom(color);
  aplicarTemaAlDom(tema);
}
