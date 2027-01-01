/**
 * Historial de la barra lateral (T49): store, carga y helpers de formato.
 *
 * La lista la pinta `BarraLateral.svelte` agrupada por proveedor. El orden lo
 * decide el backend (`LastPerAnime`, ya viene por recencia): aquí solo se
 * agrupa y se formatea, sin reordenar dentro de cada grupo.
 */
import { writable, type Writable } from 'svelte/store';
import {
  borrarProgresoEpisodio,
  clearProgress,
  deleteProgressAnime,
  deleteProviderProgress,
  descartarContinuarClaves,
  getHistorialCompleto,
  getProgress,
  getRecentProgress,
  restaurarContinuarClaves,
  saveProgress,
  type models,
} from './api';
import { cerrarToast, mostrarToast } from './toasts';
import type { SeleccionAnime } from './views';

export const historial: Writable<models.WatchProgress[]> = writable([]);
export const historialEstado: Writable<'idle' | 'loading' | 'ready' | 'error'> =
  writable('idle');

/**
 * Recarga la lista desde el backend. En error: estado `error` y la lista
 * anterior se conserva (la barra ofrece "Reintentar").
 */
export async function cargarHistorial(): Promise<void> {
  historialEstado.set('loading');
  try {
    const items = await getRecentProgress();
    historial.set(items ?? []);
    historialEstado.set('ready');
  } catch (e) {
    console.warn('[historial] no se pudo cargar:', String(e));
    historialEstado.set('error');
  }
}

/** Orden fijo de los grupos en la barra (solo los que traigan items). */
export const PROVEEDORES_ORDEN = ['jkanime', 'animeav1'] as const;

export const NOMBRE_PROVEEDOR: Record<string, string> = {
  jkanime: 'JKAnime',
  animeav1: 'AnimeAV1',
};

/** Proveedor de un registro: `provider` o el prefijo de `episode_id` (T41/plan). */
export function proveedorDe(p: models.WatchProgress): string {
  if (p.provider) return p.provider;
  const i = (p.episode_id ?? '').indexOf(':');
  return i > 0 ? p.episode_id.slice(0, i) : '';
}

export interface GrupoHistorial {
  provider: string;
  nombre: string;
  items: models.WatchProgress[];
}

/**
 * Agrupa por proveedor: primero `PROVEEDORES_ORDEN` (solo los que tengan
 * items) y después los desconocidos por nombre. Dentro de cada grupo se
 * CONSERVA el orden recibido (ya viene por recencia desde Go).
 */
export function agruparPorProveedor(items: models.WatchProgress[]): GrupoHistorial[] {
  const porProveedor = new Map<string, models.WatchProgress[]>();
  for (const item of items ?? []) {
    const clave = proveedorDe(item);
    const lista = porProveedor.get(clave);
    if (lista) lista.push(item);
    else porProveedor.set(clave, [item]);
  }

  const grupos: GrupoHistorial[] = [];
  for (const provider of PROVEEDORES_ORDEN) {
    const lista = porProveedor.get(provider);
    if (lista && lista.length > 0) {
      grupos.push({ provider, nombre: NOMBRE_PROVEEDOR[provider] ?? provider, items: lista });
      porProveedor.delete(provider);
    }
  }
  const desconocidos = [...porProveedor.keys()].sort((a, b) => {
    const na = NOMBRE_PROVEEDOR[a] ?? a;
    const nb = NOMBRE_PROVEEDOR[b] ?? b;
    return na.localeCompare(nb) || a.localeCompare(b);
  });
  for (const provider of desconocidos) {
    grupos.push({
      provider,
      nombre: NOMBRE_PROVEEDOR[provider] ?? provider,
      items: porProveedor.get(provider) ?? [],
    });
  }
  return grupos;
}

/** Segundos → `m:ss` (<1 h) o `h:mm:ss`; negativos/NaN → `0:00`. */
export function formatearTiempo(seg: number): string {
  if (!Number.isFinite(seg) || seg < 0) return '0:00';
  const s = Math.floor(seg);
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const ss = String(s % 60).padStart(2, '0');
  if (h > 0) return `${h}:${String(m).padStart(2, '0')}:${ss}`;
  return `${m}:${ss}`;
}

const RE_EPISODIO = /:(?:episode|special):(\d+)$/;

/**
 * Etiqueta del episodio: `Ep N` (de `episode_number` si >0; si no, del id),
 * `Película` si el id termina en `:movie`; '' si nada.
 */
export function numeroDeEpisodio(p: models.WatchProgress): string {
  if (p.episode_number > 0) return `Ep ${p.episode_number}`;
  const coincidencia = RE_EPISODIO.exec(p.episode_id ?? '');
  if (coincidencia) return `Ep ${coincidencia[1]}`;
  if ((p.episode_id ?? '').endsWith(':movie')) return 'Película';
  return '';
}

/** Título visible: `anime_title` o el slug del id con espacios y mayúscula inicial. */
export function tituloVisible(p: models.WatchProgress): string {
  const titulo = (p.anime_title ?? '').trim();
  if (titulo !== '') return titulo;
  const base = (p.anime_id ?? '').replace(/-/g, ' ');
  return base.charAt(0).toUpperCase() + base.slice(1);
}

/** Fracción 0..1 del progreso: visto = 1; sin duración utilizable = 0. */
export function fraccionProgreso(p: models.WatchProgress): number {
  if (p.is_watched) return 1;
  const total = p.total_duration;
  if (!Number.isFinite(total) || total <= 0) return 0;
  const fraccion = p.current_time / total;
  if (!Number.isFinite(fraccion)) return 0;
  return Math.min(1, Math.max(0, fraccion));
}

/**
 * Borra el historial de **un anime** (todos sus episodios) de un proveedor
 * (T51): guarda copia de sus registros, borra en el backend, recarga la
 * lista y ofrece "Deshacer" durante 5 s. Sin diálogo de confirmación.
 * Si no hay registros de ese (proveedor, anime) no se borra ni se avisa.
 */
export async function borrarAnime(provider: string, animeID: string): Promise<void> {
  try {
    const registros = (await getProgress(animeID)).filter((r) => proveedorDe(r) === provider);
    if (registros.length === 0) return;
    await deleteProgressAnime(provider, animeID);
    await cargarHistorial();
    await cargarHistorialCompleto();
    const titulo = tituloVisible(registros[0]);
    mostrarToast(`Historial de “${titulo}” borrado`, {
      accion: {
        etiqueta: 'Deshacer',
        fn: async () => {
          await deshacerBorrado(registros);
          await cargarHistorialCompleto();
        },
      },
    });
  } catch (e) {
    console.warn('[historial] no se pudo borrar el anime:', String(e));
    mostrarToast('No se pudo borrar el historial');
  }
}

/**
 * Deshace el borrado de `borrarAnime` (T51): vuelve a guardar cada registro
 * tal cual (los que traen `updated_at ≠ 0` conservan su fecha y con ella su
 * orden original), recarga la lista y cierra el toast.
 */
export async function deshacerBorrado(registros: models.WatchProgress[]): Promise<void> {
  let fallo = false;
  for (const registro of registros) {
    // `saveProgress` no lanza: devuelve false si el backend rechazó el guardado.
    const guardado = await saveProgress(registro);
    if (!guardado) fallo = true;
  }
  await cargarHistorial();
  if (fallo) {
    mostrarToast('No se pudo deshacer el borrado');
    return;
  }
  cerrarToast();
}

/**
 * Borra el historial de **un proveedor** (T52): guarda copia de todos sus
 * registros, borra en el backend, recarga la lista y ofrece "Deshacer"
 * durante 5 s (reutiliza `deshacerBorrado`). Sin diálogo de confirmación.
 * Si no hay registros de ese proveedor no se borra ni se avisa.
 */
export async function borrarProveedor(provider: string, nombre: string): Promise<void> {
  try {
    const registros = (await getProgress('')).filter((r) => proveedorDe(r) === provider);
    if (registros.length === 0) return;
    await deleteProviderProgress(provider);
    await cargarHistorial();
    await cargarHistorialCompleto();
    mostrarToast(`Historial de ${nombre} borrado (${registros.length})`, {
      accion: {
        etiqueta: 'Deshacer',
        fn: async () => {
          await deshacerBorrado(registros);
          await cargarHistorialCompleto();
        },
      },
    });
  } catch (e) {
    console.warn('[historial] no se pudo borrar el historial del proveedor:', String(e));
    mostrarToast('No se pudo borrar el historial');
  }
}

/**
 * Borra el historial **entero** (T52): sin Deshacer (la confirmación vive en
 * la barra) y con aviso breve "Historial borrado".
 */
export async function borrarTodo(): Promise<void> {
  try {
    await clearProgress();
    await cargarHistorial();
    await cargarHistorialCompleto();
    mostrarToast('Historial borrado');
  } catch (e) {
    console.warn('[historial] no se pudo borrar todo el historial:', String(e));
    mostrarToast('No se pudo borrar el historial');
  }
}

/** Clave (proveedor, anime_id) de un registro de progreso, para descarte. */
export function claveDe(p: models.WatchProgress): models.ContinuarClave {
  return { provider: proveedorDe(p), anime_id: p.anime_id };
}

/** Compone la lista de claves de descarte a partir de varios registros. */
export function clavesDe(registros: models.WatchProgress[]): models.ContinuarClave[] {
  return (registros ?? []).map(claveDe);
}

/**
 * Selección de navegación para abrir directamente un episodio del historial
 * (T107) con la misma forma que usa `VistaDetalle.abrirEpisodio`:
 * proveedor, slug, título visible y episodio. `episodeNumber` solo se publica
 * si es mayor que 0 para no pintar «Ep. 0» en el reproductor.
 */
export function seleccionDeEpisodio(p: models.WatchProgress): SeleccionAnime {
  return {
    provider: proveedorDe(p),
    animeID: p.anime_id,
    title: tituloVisible(p),
    episodeID: p.episode_id,
    episodeNumber: p.episode_number > 0 ? p.episode_number : undefined,
  };
}

/**
 * Descarta en «Continuar viendo» los registros indicados: compone las claves,
 * llama al backend, recarga con `cargarHistorial()` y muestra un toast con
 * «Deshacer». El Deshacer llama a `restaurarContinuarClaves` con exactamente
 * las claves de esa acción y recarga. Fallo del backend → toast de error y la
 * lista no cambia. Lista vacía → no llama al backend.
 */
export async function descartarContinuar(registros: models.WatchProgress[]): Promise<void> {
  if (registros.length === 0) return;
  const claves = clavesDe(registros);
  try {
    await descartarContinuarClaves(claves);
    await cargarHistorial();
    mostrarToast(`Descartados ${registros.length} de «Continuar viendo»`, {
      accion: {
        etiqueta: 'Deshacer',
        fn: async () => {
          try {
            await restaurarContinuarClaves(claves);
            await cargarHistorial();
            cerrarToast();
          } catch (e) {
            console.warn('[historial] no se pudo deshacer el descarte:', String(e));
            mostrarToast('No se pudo deshacer el descarte');
          }
        },
      },
    });
  } catch (e) {
    console.warn('[historial] no se pudo descartar:', String(e));
    mostrarToast('No se pudo descartar');
  }
}

/** Historial completo: todos los episodios, sin filtrar descartes. */
export const historialCompleto: Writable<models.WatchProgress[]> = writable([]);
export const historialCompletoEstado: Writable<'idle' | 'loading' | 'ready' | 'error'> =
  writable('idle');

/**
 * Carga el historial completo (todos los episodios). A diferencia de
 * `cargarHistorial`, un error **no** se disfraza de vacío: queda en `error`.
 */
export async function cargarHistorialCompleto(): Promise<void> {
  historialCompletoEstado.set('loading');
  try {
    const items = await getHistorialCompleto();
    historialCompleto.set(items ?? []);
    historialCompletoEstado.set('ready');
  } catch (e) {
    console.warn('[historial] no se pudo cargar el historial completo:', String(e));
    historialCompletoEstado.set('error');
  }
}

export interface SerieHistorial {
  provider: string;
  nombre: string;
  anime_id: string;
  clave: string;
  items: models.WatchProgress[];
  updated_at: number;
}

/**
 * Agrupa registros por serie (proveedor + slug) con sus episodios anidados.
 * Series por recencia (`updated_at` máximo, desc); episodios por número desc.
 * Tolera `updated_at == 0` y registros antiguos sin `provider` (usa
 * `proveedorDe`). Función pura.
 */
export function agruparPorSerie(registros: models.WatchProgress[]): SerieHistorial[] {
  const porSerie = new Map<
    string,
    { provider: string; anime_id: string; items: models.WatchProgress[]; updated_at: number }
  >();
  for (const r of registros ?? []) {
    const provider = proveedorDe(r);
    const animeID = r.anime_id;
    const clave = `${provider}:${animeID}`;
    const entrada = porSerie.get(clave);
    if (entrada) {
      entrada.items.push(r);
      if (r.updated_at > entrada.updated_at) entrada.updated_at = r.updated_at;
    } else {
      porSerie.set(clave, { provider, anime_id: animeID, items: [r], updated_at: r.updated_at });
    }
  }
  const series: SerieHistorial[] = [];
  for (const [clave, entrada] of porSerie) {
    const items = [...entrada.items].sort(
      (a, b) =>
        b.episode_number - a.episode_number ||
        (b.episode_id ?? '').localeCompare(a.episode_id ?? '')
    );
    series.push({
      provider: entrada.provider,
      nombre: tituloVisible(entrada.items[0]),
      anime_id: entrada.anime_id,
      clave,
      items,
      updated_at: entrada.updated_at,
    });
  }
  series.sort(
    (a, b) => b.updated_at - a.updated_at || a.clave.localeCompare(b.clave)
  );
  return series;
}

/**
 * Borra un episodio del historial (`borrarProgresoEpisodio`), recarga el
 * historial completo y Continuar, y ofrece «Deshacer» que re-guarda ese
 * registro con `saveProgress` (patrón de `deshacerBorrado`).
 */
export async function borrarEpisodio(registro: models.WatchProgress): Promise<void> {
  const { provider, anime_id, episode_id } = registro;
  if (!provider || !anime_id || !episode_id) return;
  try {
    const borrados = await borrarProgresoEpisodio(provider, anime_id, episode_id);
    if (borrados === 0) return;
    await cargarHistorialCompleto();
    await cargarHistorial();
    mostrarToast('Episodio borrado del historial', {
      accion: {
        etiqueta: 'Deshacer',
        fn: async () => {
          const guardado = await saveProgress(registro);
          if (!guardado) {
            mostrarToast('No se pudo deshacer el borrado');
            return;
          }
          await cargarHistorialCompleto();
          await cargarHistorial();
          cerrarToast();
        },
      },
    });
  } catch (e) {
    console.warn('[historial] no se pudo borrar el episodio:', String(e));
    mostrarToast('No se pudo borrar el episodio');
  }
}
