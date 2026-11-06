<script lang="ts">
  /**
   * Vista «Historial» (T107): tercera pestaña del Home. Pinta el historial
   * **completo** (`historialCompleto`, todos los episodios) agrupado por serie
   * con `agruparPorSerie` (series por recencia, episodios por número desc).
   *
   * Acciones:
   * - pulsar la serie la retoma con `retomar` (la misma función de la barra
   *   lateral y de la fila «Continuar viendo»);
   * - pulsar un episodio abre ese episodio con `navegarA('reproductor', …)`;
   * - ✕ de serie → `borrarAnime`; ✕ de episodio → `borrarEpisodio` (ambos con
   *   «Deshacer» en el toast);
   * - «Borrar todo el historial» pide confirmación local de 6 s antes de
   *   llamar a `borrarTodo` (patrón de `BarraLateral`, sin importarlo).
   *
   * La carga la dispara `VistaInicio` al seleccionar la pestaña y al montarse
   * con la pestaña ya activa (volver del detalle/reproductor remonta el Home).
   * El estado `error` de la carga NO se disfraza de vacío.
   */
  import { onDestroy, tick } from 'svelte';
  import type { models } from './api';
  import Btn from './Btn.svelte';
  import EstadoVista from './EstadoVista.svelte';
  import TarjetaSerieHistorial from './TarjetaSerieHistorial.svelte';
  import {
    agruparPorSerie,
    borrarAnime,
    borrarEpisodio,
    borrarTodo,
    cargarHistorialCompleto,
    historialCompleto,
    historialCompletoEstado,
    seleccionDeEpisodio,
    type SerieHistorial,
  } from './historial';
  import { retomar, type RetomarResultado } from './retomar';
  import { navegarA } from './views';

  /** Duración de la confirmación de «Borrar todo» (misma que la barra, T52). */
  const CONFIRMACION_MS = 6000;
  /** Duración del mensaje de error de una serie antes de borrarlo (T50). */
  const MENSAJE_MS = 4000;

  /** Clave de la serie que se está retomando; null = ninguna. */
  let resolviendoClave: string | null = null;
  let mensajes: Record<string, string> = {};
  let temporizadores: Record<string, ReturnType<typeof setTimeout>> = {};
  /** Confirmación de «Borrar todo» en curso. */
  let confirmando = false;
  let temporizadorConfirmacion: ReturnType<typeof setTimeout> | null = null;
  let botonCancelar: HTMLButtonElement | null = null;

  $: cargando = $historialCompletoEstado === 'idle' || $historialCompletoEstado === 'loading';
  $: series = agruparPorSerie($historialCompleto);
  $: resumen =
    $historialCompleto.length === 0
      ? ''
      : `${series.length} ${series.length === 1 ? 'serie' : 'series'} · ` +
        `${$historialCompleto.length} ${$historialCompleto.length === 1 ? 'episodio' : 'episodios'}`;

  onDestroy(() => {
    for (const temporizador of Object.values(temporizadores)) clearTimeout(temporizador);
    temporizadores = {};
    if (temporizadorConfirmacion !== null) clearTimeout(temporizadorConfirmacion);
    temporizadorConfirmacion = null;
  });

  /** Clic en la serie: una resolución a la vez; el error se queda en la tarjeta. */
  async function alRetomar(serie: SerieHistorial): Promise<void> {
    if (resolviendoClave !== null) return;
    const clave = serie.clave;
    resolviendoClave = clave;
    borrarMensaje(clave);

    let res: RetomarResultado;
    try {
      res = await retomar(serie.items[0]);
    } catch (e) {
      res = { ok: false, error: e instanceof Error ? e.message : String(e) };
    }
    resolviendoClave = null;

    if (!res.ok) {
      console.warn('[VistaHistorial] no se pudo retomar:', res.error);
      ponerMensaje(clave, 'No se pudo retomar');
    }
  }

  function ponerMensaje(clave: string, texto: string): void {
    borrarMensaje(clave);
    mensajes = { ...mensajes, [clave]: texto };
    temporizadores[clave] = setTimeout(() => borrarMensaje(clave), MENSAJE_MS);
  }

  function borrarMensaje(clave: string): void {
    clearTimeout(temporizadores[clave]);
    delete temporizadores[clave];
    if (!(clave in mensajes)) return;
    mensajes = Object.fromEntries(Object.entries(mensajes).filter(([k]) => k !== clave));
  }

  function alBorrarSerie(serie: SerieHistorial): void {
    borrarMensaje(serie.clave);
    void borrarAnime(serie.provider, serie.anime_id);
  }

  function alBorrarEpisodio(item: models.WatchProgress): void {
    void borrarEpisodio(item);
  }

  function alAbrirEpisodio(item: models.WatchProgress): void {
    navegarA('reproductor', seleccionDeEpisodio(item));
  }

  /** Entra en la confirmación y enfoca «Cancelar» (patrón de la barra, T52). */
  async function entrarConfirmacion(): Promise<void> {
    confirmando = true;
    if (temporizadorConfirmacion !== null) clearTimeout(temporizadorConfirmacion);
    temporizadorConfirmacion = setTimeout(() => cancelarConfirmacion(), CONFIRMACION_MS);
    await tick();
    botonCancelar?.focus();
  }

  function cancelarConfirmacion(): void {
    if (temporizadorConfirmacion !== null) clearTimeout(temporizadorConfirmacion);
    temporizadorConfirmacion = null;
    confirmando = false;
  }

  function confirmarBorrado(): void {
    cancelarConfirmacion();
    void borrarTodo();
  }

  /** Escape cancela la confirmación sin cerrar el cajón (T107 conserva el cajón). */
  function alTeclar(e: KeyboardEvent): void {
    if (e.key !== 'Escape' || !confirmando) return;
    e.preventDefault();
    e.stopPropagation();
    cancelarConfirmacion();
  }
</script>

<svelte:window on:keydown|capture={alTeclar} />

<section class="historial">
  <div class="cabecera-historial">
    <div class="titulo-bloque">
      <h2>Historial</h2>
      {#if resumen !== ''}
        <p class="resumen">{resumen}</p>
      {/if}
    </div>

    {#if $historialCompletoEstado === 'ready' && series.length > 0}
      {#if !confirmando}
        <button type="button" class="borrar-todo" on:click={() => void entrarConfirmacion()}>
          Borrar todo el historial
        </button>
      {:else}
        <div class="confirmacion">
          <p class="confirmar-texto" role="status">¿Borrar todo el historial?</p>
          <div class="confirmar-acciones">
            <button type="button" class="confirmar-si" on:click={confirmarBorrado}>
              Sí, borrar todo
            </button>
            <button
              type="button"
              class="confirmar-cancelar"
              bind:this={botonCancelar}
              on:click={cancelarConfirmacion}
            >
              Cancelar
            </button>
          </div>
        </div>
      {/if}
    {/if}
  </div>

  <div class="cuerpo-historial" aria-busy={cargando ? 'true' : undefined}>
    {#if cargando}
      <EstadoVista variante="cargando" titulo="Cargando historial…" />
    {:else if $historialCompletoEstado === 'error'}
      <EstadoVista variante="error" titulo="No se pudo cargar el historial">
        <Btn variante="secundario" onClick={() => void cargarHistorialCompleto()}>
          Reintentar
        </Btn>
      </EstadoVista>
    {:else if series.length === 0}
      <EstadoVista
        variante="vacio"
        titulo="Aún no hay historial"
        texto="Abre un episodio y aparecerá aquí."
      />
    {:else}
      <div class="lista-series">
        {#each series as serie (serie.clave)}
          <TarjetaSerieHistorial
            {serie}
            onRetomar={() => alRetomar(serie)}
            onAbrirEpisodio={alAbrirEpisodio}
            onBorrarSerie={() => alBorrarSerie(serie)}
            onBorrarEpisodio={alBorrarEpisodio}
            resolviendo={resolviendoClave === serie.clave}
            mensaje={mensajes[serie.clave] ?? ''}
          />
        {/each}
      </div>
    {/if}
  </div>
</section>

<style>
  .historial {
    text-align: left;
  }
  .cabecera-historial {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: var(--sp-3);
    margin-bottom: 1.5rem;
  }
  .titulo-bloque {
    min-width: 0;
  }
  h2 {
    margin: 0;
    text-align: left;
  }
  .resumen {
    margin: 2px 0 0;
    color: var(--text-3);
    font-size: var(--fs-sm);
  }
  .borrar-todo,
  .confirmar-si,
  .confirmar-cancelar {
    box-sizing: border-box;
    min-height: var(--tap);
    padding: var(--sp-2) var(--sp-4);
    border-radius: var(--r-md);
    font-family: inherit;
    font-weight: var(--fw-semibold);
    cursor: pointer;
  }
  .borrar-todo,
  .confirmar-cancelar {
    background: var(--surface-chip);
    border: 1px solid var(--border);
    color: var(--text-1);
  }
  .confirmar-si {
    background: var(--danger);
    border: 1px solid var(--danger);
    color: var(--on-brand);
  }
  .borrar-todo:focus-visible,
  .confirmar-si:focus-visible,
  .confirmar-cancelar:focus-visible {
    outline: none;
    box-shadow: var(--ring);
  }
  .confirmacion {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--sp-2);
  }
  .confirmar-texto {
    margin: 0;
    color: var(--text-1);
    font-size: var(--fs-sm);
  }
  .confirmar-acciones {
    display: flex;
    flex-wrap: wrap;
    gap: var(--sp-2);
  }
  .lista-series {
    display: flex;
    flex-direction: column;
    gap: var(--sp-3);
    min-width: 0;
  }
  @media (hover: hover) and (pointer: fine) {
    .borrar-todo:hover,
    .confirmar-cancelar:hover {
      background: var(--surface-chip-hover);
    }
    .confirmar-si:hover {
      border-color: var(--danger);
      filter: brightness(1.06);
    }
  }
</style>
