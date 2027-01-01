/**
 * Tests de `historial.ts` (T106): `claveDe`, `agruparPorSerie` y la lógica pura
 * de armado de claves. No toca Wails ni el backend.
 *
 * Se ejecuta a mano con el esbuild de Vite (no hay runner y no se puede tocar
 * `package.json`):
 *
 *   docker compose run --rm app sh -c \
 *     "cd frontend && ./node_modules/.bin/esbuild src/historial.test.ts \
 *       --bundle --platform=node --format=cjs --outfile=/tmp/historial.test.js \
 *       && node /tmp/historial.test.js"
 */
import {
  agruparPorSerie,
  claveDe,
  clavesDe,
  formatearTiempo,
  fraccionProgreso,
  numeroDeEpisodio,
  proveedorDe,
  seleccionDeEpisodio,
  tituloVisible,
} from './historial';
import type { models } from './api';

let comprobaciones = 0;

function comprueba(nombre: string, obtenido: unknown, esperado: unknown): void {
  comprobaciones += 1;
  const a = JSON.stringify(obtenido);
  const b = JSON.stringify(esperado);
  if (a !== b) {
    throw new Error(`${nombre}: obtenido ${a}, esperado ${b}`);
  }
}

function episodios(series: { items: models.WatchProgress[] }[]): number[][] {
  return series.map((s) => s.items.map((i) => i.episode_number));
}

function progreso(partial: Partial<models.WatchProgress>): models.WatchProgress {
  return {
    anime_id: 'bleach',
    episode_id: 'jkanime:bleach:episode:1',
    current_time: 0,
    total_duration: 0,
    is_watched: false,
    provider: 'jkanime',
    anime_title: 'Bleach',
    cover_url: '',
    episode_number: 1,
    updated_at: 0,
    ...partial,
  };
}

// claveDe: usa `provider` cuando está presente.
comprueba(
  'claveDe con provider',
  claveDe(progreso({ provider: 'jkanime', anime_id: 'bleach' })),
  { provider: 'jkanime', anime_id: 'bleach' }
);

// claveDe: sin provider, lo infiere del prefijo de episode_id.
comprueba(
  'claveDe infiere provider del episode_id',
  claveDe(progreso({ provider: '', episode_id: 'animeav1:bleach:episode:3' })),
  { provider: 'animeav1', anime_id: 'bleach' }
);

// claveDe: el campo provider gana sobre el prefijo.
comprueba(
  'claveDe provider antepone al prefijo',
  claveDe(progreso({ provider: 'jkanime', episode_id: 'animeav1:bleach:episode:3' })),
  { provider: 'jkanime', anime_id: 'bleach' }
);

// claveDe: proveedorDe es consistente con claveDe.
comprueba(
  'claveDe usa proveedorDe',
  claveDe(progreso({ episode_id: 'jkanime:naruto:special:5' })).provider,
  proveedorDe(progreso({ episode_id: 'jkanime:naruto:special:5' }))
);

// clavesDe: compone las claves de varios registros (lote de descarte).
comprueba('clavesDe vacío', clavesDe([]), []);
comprueba(
  'clavesDe conserva orden e infiere provider',
  clavesDe([
    progreso({ provider: 'jkanime', anime_id: 'bleach' }),
    progreso({ provider: '', anime_id: 'naruto', episode_id: 'animeav1:naruto:episode:1' }),
  ]),
  [
    { provider: 'jkanime', anime_id: 'bleach' },
    { provider: 'animeav1', anime_id: 'naruto' },
  ]
);

// agruparPorSerie: vacío.
comprueba('agruparPorSerie vacío', agruparPorSerie([]), []);

// agruparPorSerie: un registro → una serie, un episodio.
{
  const s = agruparPorSerie([progreso({ episode_number: 1 })]);
  comprueba('agruparPorSerie uno: 1 serie', s.length, 1);
  comprueba('agruparPorSerie uno: clave', s[0].clave, 'jkanime:bleach');
  comprueba('agruparPorSerie uno: nombre', s[0].nombre, 'Bleach');
  comprueba('agruparPorSerie uno: episodios', episodios(s), [[1]]);
}

// agruparPorSerie: dos registros del mismo proveedor+slug → una serie,
// episodios anidados ordenados por número descendente.
{
  const s = agruparPorSerie([
    progreso({ episode_number: 1 }),
    progreso({ episode_number: 3 }),
  ]);
  comprueba('agruparPorSerie mismo slug: 1 serie', s.length, 1);
  comprueba('agruparPorSerie mismo slug: clave', s[0].clave, 'jkanime:bleach');
  comprueba('agruparPorSerie mismo slug: episodios', episodios(s), [[3, 1]]);
}

// agruparPorSerie: mismo slug en dos proveedores → dos series distintas.
{
  const s = agruparPorSerie([
    progreso({ provider: 'jkanime', anime_id: 'bleach', episode_number: 1 }),
    progreso({ provider: 'animeav1', anime_id: 'bleach', episode_number: 2 }),
  ]);
  comprueba('agruparPorSerie dos proveedores: 2 series', s.length, 2);
  comprueba(
    'agruparPorSerie dos proveedores: claves',
    s.map((x) => x.clave).sort(),
    ['animeav1:bleach', 'jkanime:bleach']
  );
  comprueba('agruparPorSerie dos proveedores: episodios', episodios(s), [[2], [1]]);
}

// agruparPorSerie: updated_at == 0 se tolera y se agrupa igual.
{
  const s = agruparPorSerie([
    progreso({ updated_at: 0 }),
    progreso({ provider: 'animeav1', updated_at: 0 }),
  ]);
  comprueba('agruparPorSerie updated_at 0: 2 series', s.length, 2);
  comprueba('agruparPorSerie updated_at 0: claves', s.map((x) => x.clave).sort(), [
    'animeav1:bleach',
    'jkanime:bleach',
  ]);
  comprueba('agruparPorSerie updated_at 0: sellos', s.map((x) => x.updated_at), [0, 0]);
}

// agruparPorSerie: orden de series por recencia (updated_at máximo, desc).
{
  const s = agruparPorSerie([
    progreso({ provider: 'jkanime', anime_id: 'a', updated_at: 100 }),
    progreso({ provider: 'animeav1', anime_id: 'b', updated_at: 200 }),
  ]);
  comprueba('agruparPorSerie recencia: claves ordenadas', s.map((x) => x.clave), [
    'animeav1:b',
    'jkanime:a',
  ]);
  comprueba('agruparPorSerie recencia: sellos', s.map((x) => x.updated_at), [200, 100]);
}

// agruparPorSerie: registro antiguo sin provider usa el prefijo del id.
{
  const s = agruparPorSerie([
    progreso({ provider: '', anime_id: 'onepiece', episode_id: 'animeav1:onepiece:episode:7' }),
  ]);
  comprueba('agruparPorSerie sin provider: clave', s[0].clave, 'animeav1:onepiece');
  comprueba('agruparPorSerie sin provider: proveedor', s[0].provider, 'animeav1');
}

// actualizar un registro no duplica la serie (mismo proveedor+slug).
{
  const s = agruparPorSerie([
    progreso({ episode_number: 1, updated_at: 50 }),
    progreso({ episode_number: 2, updated_at: 90 }),
  ]);
  comprueba('agruparPorSerie no duplica: 1 serie', s.length, 1);
  comprueba('agruparPorSerie no duplica: sello max', s[0].updated_at, 90);
  comprueba('agruparPorSerie no duplica: episodios desc', episodios(s), [[2, 1]]);
}

// numeroDeEpisodio: campo, respaldo por id, película y vacío.
comprueba('numeroDeEpisodio usa episode_number', numeroDeEpisodio(progreso({ episode_number: 3 })), 'Ep 3');
comprueba(
  'numeroDeEpisodio cae al id',
  numeroDeEpisodio(
    progreso({ episode_number: 0, episode_id: 'jkanime:bleach:episode:7' })
  ),
  'Ep 7'
);
comprueba(
  'numeroDeEpisodio película',
  numeroDeEpisodio(progreso({ episode_number: 0, episode_id: 'jkanime:bleach:movie' })),
  'Película'
);
comprueba(
  'numeroDeEpisodio sin datos',
  numeroDeEpisodio(progreso({ episode_number: 0, episode_id: 'jkanime:bleach:other:1' })),
  ''
);

// tituloVisible: título guardado o slug humanizado.
comprueba('tituloVisible usa anime_title', tituloVisible(progreso({ anime_title: 'Bleach' })), 'Bleach');
comprueba(
  'tituloVisible humaniza el slug',
  tituloVisible(progreso({ anime_title: '', anime_id: 'one-piece' })),
  'One piece'
);

// formatearTiempo: m:ss, h:mm:ss y entradas inválidas.
comprueba('formatearTiempo 0', formatearTiempo(0), '0:00');
comprueba('formatearTiempo 65', formatearTiempo(65), '1:05');
comprueba('formatearTiempo 3661', formatearTiempo(3661), '1:01:01');
comprueba('formatearTiempo negativo', formatearTiempo(-1), '0:00');
comprueba('formatearTiempo NaN', formatearTiempo(Number.NaN), '0:00');

// fraccionProgreso: visto, sin duración, proporción y límites.
comprueba(
  'fraccionProgreso visto',
  fraccionProgreso(progreso({ is_watched: true, current_time: 10, total_duration: 100 })),
  1
);
comprueba(
  'fraccionProgreso sin duración',
  fraccionProgreso(progreso({ is_watched: false, current_time: 10, total_duration: 0 })),
  0
);
comprueba(
  'fraccionProgreso proporción',
  fraccionProgreso(progreso({ is_watched: false, current_time: 30, total_duration: 60 })),
  0.5
);
comprueba(
  'fraccionProgreso recorta a 1',
  fraccionProgreso(progreso({ is_watched: false, current_time: 120, total_duration: 60 })),
  1
);

// seleccionDeEpisodio: forma exacta que consume `navegarA('reproductor', …)`.
comprueba(
  'seleccionDeEpisodio completa',
  seleccionDeEpisodio(
    progreso({
      provider: 'jkanime',
      anime_id: 'bleach',
      anime_title: 'Bleach',
      episode_id: 'jkanime:bleach:episode:4',
      episode_number: 4,
    })
  ),
  {
    provider: 'jkanime',
    animeID: 'bleach',
    title: 'Bleach',
    episodeID: 'jkanime:bleach:episode:4',
    episodeNumber: 4,
  }
);
comprueba(
  'seleccionDeEpisodio infiere proveedor',
  seleccionDeEpisodio(progreso({ provider: '', episode_id: 'animeav1:bleach:episode:2' })).provider,
  'animeav1'
);
comprueba(
  'seleccionDeEpisodio omite número 0',
  seleccionDeEpisodio(
    progreso({ episode_number: 0, episode_id: 'jkanime:bleach:movie' })
  ),
  {
    provider: 'jkanime',
    animeID: 'bleach',
    title: 'Bleach',
    episodeID: 'jkanime:bleach:movie',
    episodeNumber: undefined,
  }
);

console.log(`OK (${comprobaciones} comprobaciones)`);
