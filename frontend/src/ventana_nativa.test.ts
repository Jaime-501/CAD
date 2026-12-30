/**
 * Tests del módulo puro de ventana nativa (T106): controlador de estado
 * (minimizar, maximizar, siempre encima, cerrar), tolerancia a fallos de las
 * dependencias y composición de título contextual.
 *
 *   docker compose run --rm app sh -c \
 *     "cd frontend && ./node_modules/.bin/esbuild src/ventana_nativa.test.ts \
 *       --bundle --platform=node --format=cjs --outfile=/tmp/ventana_nativa.test.js \
 *       && node /tmp/ventana_nativa.test.js"
 */
import { crearControladorVentana, tituloContextoVentana } from './ventana_nativa';
import type { DepVentanaNativa } from './ventana_nativa';

let comprobaciones = 0;

function comprueba(nombre: string, obtenido: unknown, esperado: unknown): void {
  comprobaciones += 1;
  const a = JSON.stringify(obtenido);
  const b = JSON.stringify(esperado);
  if (a !== b) {
    throw new Error(`${nombre}: obtenido ${a}, esperado ${b}`);
  }
}

interface RegistroVentana {
  maximizada: boolean;
  siempreEncima: boolean;
  consultas: number;
  minimizaciones: number;
  alternanciasMax: number;
  cierres: number;
  llamadasEncima: boolean[];
}

function ventanaFalsa(inicial = false): { dep: DepVentanaNativa; reg: RegistroVentana } {
  const reg: RegistroVentana = {
    maximizada: inicial,
    siempreEncima: false,
    consultas: 0,
    minimizaciones: 0,
    alternanciasMax: 0,
    cierres: 0,
    llamadasEncima: [],
  };
  const dep: DepVentanaNativa = {
    async esMaximizada() {
      reg.consultas += 1;
      return reg.maximizada;
    },
    minimizar() {
      reg.minimizaciones += 1;
    },
    alternarMaximizar() {
      reg.alternanciasMax += 1;
      reg.maximizada = !reg.maximizada;
    },
    fijarSiempreEncima(activo: boolean) {
      reg.siempreEncima = activo;
      reg.llamadasEncima.push(activo);
    },
    cerrar() {
      reg.cierres += 1;
    },
  };
  return { dep, reg };
}

async function principal(): Promise<void> {
  // 1. Estado inicial e inmutabilidad del objeto devuelto por estado().
  {
    const { dep } = ventanaFalsa(false);
    const ctrl = crearControladorVentana(dep);
    const est = ctrl.estado();
    comprueba('estado inicial', est, { maximizada: false, siempreEncima: false });
    est.maximizada = true;
    est.siempreEncima = true;
    comprueba('estado interno no mutado', ctrl.estado(), {
      maximizada: false,
      siempreEncima: false,
    });
  }

  // 2. Delegación directa de minimizar y cerrar.
  {
    const { dep, reg } = ventanaFalsa(false);
    const ctrl = crearControladorVentana(dep);
    ctrl.minimizar();
    ctrl.cerrar();
    comprueba('minimizar delega 1 vez', reg.minimizaciones, 1);
    comprueba('cerrar delega 1 vez', reg.cierres, 1);
  }

  // 3. sincronizarMaximizada lee el estado real.
  {
    const { dep, reg } = ventanaFalsa(true);
    const ctrl = crearControladorVentana(dep);
    const res1 = await ctrl.sincronizarMaximizada();
    comprueba('sincronizar true', res1, true);
    comprueba('estado tras sincronizar true', ctrl.estado().maximizada, true);
    reg.maximizada = false;
    const res2 = await ctrl.sincronizarMaximizada();
    comprueba('sincronizar false', res2, false);
    comprueba('consultas acumuladas', reg.consultas, 2);
  }

  // 4. alternarMaximizar con doble con estado (ida y vuelta).
  {
    const { dep, reg } = ventanaFalsa(false);
    const ctrl = crearControladorVentana(dep);
    const m1 = await ctrl.alternarMaximizar();
    comprueba('alternarMax 1 → true', m1, true);
    comprueba('estado alternarMax 1', ctrl.estado().maximizada, true);
    const m2 = await ctrl.alternarMaximizar();
    comprueba('alternarMax 2 → false', m2, false);
    comprueba('estado alternarMax 2', ctrl.estado().maximizada, false);
    comprueba('llamadas alternarMaximizar', reg.alternanciasMax, 2);
    comprueba('llamadas esMaximizada tras alternar', reg.consultas, 2);
  }

  // 5. alternarSiempreEncima ida y vuelta.
  {
    const { dep, reg } = ventanaFalsa(false);
    const ctrl = crearControladorVentana(dep);
    comprueba('encima 1 → true', ctrl.alternarSiempreEncima(), true);
    comprueba('estado encima 1', ctrl.estado().siempreEncima, true);
    comprueba('encima 2 → false', ctrl.alternarSiempreEncima(), false);
    comprueba('estado encima 2', ctrl.estado().siempreEncima, false);
    comprueba('llamadas fijarSiempreEncima', reg.llamadasEncima, [true, false]);
  }

  // 6. Tolerancia a fallos: esMaximizada rechaza.
  {
    const { dep } = ventanaFalsa(true);
    const ctrl = crearControladorVentana(dep);
    await ctrl.sincronizarMaximizada();
    dep.esMaximizada = () => Promise.reject(new Error('sin runtime'));
    const res = await ctrl.sincronizarMaximizada();
    comprueba('esMaximizada rechaza → false', res, false);
    comprueba('estado maximizada tras rechazo', ctrl.estado().maximizada, false);
  }

  // 7. Tolerancia a fallos: alternarMaximizar lanza, pero sincroniza igual.
  {
    const { dep, reg } = ventanaFalsa(true);
    dep.alternarMaximizar = () => {
      throw new Error('fallo alternar');
    };
    const ctrl = crearControladorVentana(dep);
    const res = await ctrl.alternarMaximizar();
    comprueba('alternarMaximizar lanza → respeta esMaximizada', res, true);
    comprueba('consulta ejecutada tras fallo', reg.consultas, 1);
  }

  // 8. Tolerancia a fallos: fijarSiempreEncima lanza y revierte estado.
  {
    const { dep } = ventanaFalsa(false);
    dep.fijarSiempreEncima = () => {
      throw new Error('no soportado');
    };
    const ctrl = crearControladorVentana(dep);
    comprueba('fijarSiempreEncima lanza → sigue false', ctrl.alternarSiempreEncima(), false);
    comprueba('estado revertido a false', ctrl.estado().siempreEncima, false);
  }

  // 9. Tolerancia a fallos: minimizar y cerrar lanzan sin propagar.
  {
    const { dep } = ventanaFalsa(false);
    dep.minimizar = () => {
      throw new Error('sin minimizar');
    };
    dep.cerrar = () => {
      throw new Error('sin cerrar');
    };
    const ctrl = crearControladorVentana(dep);
    let lanzo = false;
    try {
      ctrl.minimizar();
      ctrl.cerrar();
    } catch {
      lanzo = true;
    }
    comprueba('minimizar/cerrar no propagan', lanzo, false);
  }

  // 10. tituloContextoVentana: todos los casos.
  const nombres = { jkanime: 'JKAnime', animeav1: 'AnimeAV1' };
  comprueba(
    'titulo busqueda null',
    tituloContextoVentana('busqueda', null, nombres),
    'Comfort Anime Desktop'
  );
  comprueba(
    'titulo busqueda con anime',
    tituloContextoVentana('busqueda', { title: 'Frieren', provider: 'jkanime' }, nombres),
    'Comfort Anime Desktop'
  );
  comprueba(
    'titulo detalle sin seleccion',
    tituloContextoVentana('detalle', null, nombres),
    'Comfort Anime Desktop'
  );
  comprueba(
    'titulo detalle titulo vacio',
    tituloContextoVentana('detalle', { title: '   ', provider: 'jkanime' }, nombres),
    'Comfort Anime Desktop'
  );
  comprueba(
    'titulo detalle proveedor conocido',
    tituloContextoVentana('detalle', { title: 'Frieren', provider: 'jkanime' }, nombres),
    'Frieren — JKAnime'
  );
  comprueba(
    'titulo detalle proveedor desconocido',
    tituloContextoVentana('detalle', { title: 'Frieren', provider: 'otro' }, nombres),
    'Frieren — otro'
  );
  comprueba(
    'titulo detalle sin proveedor',
    tituloContextoVentana('detalle', { title: 'Frieren' }, nombres),
    'Frieren'
  );
  comprueba(
    'titulo reproductor episodio normal',
    tituloContextoVentana(
      'reproductor',
      { title: '  Dungeon Meshi  ', provider: 'animeav1', episodeNumber: 12 },
      nombres
    ),
    'Dungeon Meshi · Ep. 12 — Reproduciendo'
  );
  comprueba(
    'titulo reproductor pelicula (ep 0)',
    tituloContextoVentana(
      'reproductor',
      { title: 'Akira', provider: 'jkanime', episodeNumber: 0 },
      nombres
    ),
    'Akira — Reproduciendo'
  );
  comprueba(
    'titulo reproductor sin episodeNumber',
    tituloContextoVentana('reproductor', { title: 'Your Name' }, nombres),
    'Your Name — Reproduciendo'
  );
  comprueba(
    'titulo reproductor sin seleccion',
    tituloContextoVentana('reproductor', null, nombres),
    'Comfort Anime Desktop'
  );

  console.log(`OK (${comprobaciones} comprobaciones)`);
}

principal().catch((e: unknown) => {
  console.error(e instanceof Error ? e.message : String(e));
  throw e;
});
