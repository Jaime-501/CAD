<script lang="ts">
  /**
   * Serie del historial completo (T107): una tarjeta por proveedor + slug con
   * sus episodios anidados. La cabecera retoma la serie (misma función
   * `retomar` que la barra lateral) y su ✕ borra la serie con «Deshacer».
   * Cada episodio abre el reproductor en ese episodio y tiene su propio ✕ de
   * borrado con «Deshacer». Los ✕ son siempre visibles y de 44×44 (sin
   * depender de hover, P6); el hover decorativo solo existe con puntero fino.
   */
  import type { models } from './api';
  import Icono from './Icono.svelte';
  import {
    formatearTiempo,
    fraccionProgreso,
    numeroDeEpisodio,
    NOMBRE_PROVEEDOR,
    type SerieHistorial,
  } from './historial';

  export let serie: SerieHistorial;
  /** Retomar la serie (lo cablea `VistaHistorial` con `retomar`). */
  export let onRetomar: () => void = () => {};
  /** Abrir ese episodio en el reproductor. */
  export let onAbrirEpisodio: (item: models.WatchProgress) => void = () => {};
  /** Borrar todos los episodios de la serie (con «Deshacer»). */
  export let onBorrarSerie: () => void = () => {};
  /** Borrar un episodio (con «Deshacer»). */
  export let onBorrarEpisodio: (item: models.WatchProgress) => void = () => {};
  /** Mientras se resuelve "retomar", la tarjeta queda desactivada. */
  export let resolviendo = false;
  /** Aviso bajo la cabecera (p. ej. el error de la resolución). */
  export let mensaje = '';

  /** La portada puede venir vacía o fallar al cargar: se pinta la inicial. */
  let falloPortada = false;

  /** Cualquier episodio sirve para título/portada: la serie es la misma. */
  $: referencia = serie.items[0];
  $: portada = referencia?.cover_url ?? '';
  $: inicial = serie.nombre.trim().charAt(0).toUpperCase() || '—';
  $: proveedor = NOMBRE_PROVEEDOR[serie.provider] ?? serie.provider;
  $: conteo = serie.items.length === 1 ? '1 episodio' : `${serie.items.length} episodios`;
  $: idTitulo = `serie-${serie.provider}-${serie.anime_id}`;
</script>

<article class="serie-historial" aria-labelledby={idTitulo}>
  <div class="cabecera-serie">
    <button
      type="button"
      class="serie-principal"
      disabled={resolviendo}
      aria-label="Retomar {serie.nombre}"
      on:click={() => onRetomar()}
    >
      {#if portada !== '' && !falloPortada}
        <img
          class="portada"
          src={portada}
          alt=""
          loading="lazy"
          on:error={() => (falloPortada = true)}
        />
      {:else}
        <span class="portada sin-portada" aria-hidden="true">{inicial}</span>
      {/if}

      <span class="datos-serie">
        <span class="titulo-serie" id={idTitulo}>{serie.nombre}</span>
        <span class="meta-serie">{proveedor} · {conteo}</span>
        {#if resolviendo}
          <span class="mensaje" aria-live="polite">Buscando…</span>
        {:else if mensaje !== ''}
          <span class="mensaje" aria-live="polite">{mensaje}</span>
        {/if}
      </span>
    </button>

    <button
      type="button"
      class="borrar-serie"
      disabled={resolviendo}
      aria-label="Borrar historial de {serie.nombre}"
      on:click={onBorrarSerie}
    >
      <Icono nombre="cerrar" tam={16} />
    </button>
  </div>

  <ul class="episodios" aria-label="Episodios de {serie.nombre}">
    {#each serie.items as item (item.episode_id)}
      {@const numero = numeroDeEpisodio(item)}
      {@const etiqueta = numero === '' ? 'Episodio' : numero}
      {@const porcentaje = Math.round(fraccionProgreso(item) * 100)}
      {@const progreso = item.is_watched
        ? 'Visto ✓'
        : `${formatearTiempo(item.current_time)} · ${porcentaje}%`}
      <li class="episodio-historial">
        <button
          type="button"
          class="episodio-principal"
          aria-label="Abrir {etiqueta} de {serie.nombre}"
          on:click={() => onAbrirEpisodio(item)}
        >
          <span class="ep-numero">{etiqueta}</span>
          <span
            class="ep-barra"
            role="progressbar"
            aria-label="Progreso de {etiqueta}"
            aria-valuemin="0"
            aria-valuemax="100"
            aria-valuenow={porcentaje}
          >
            <span class="ep-relleno" style="width: {porcentaje}%"></span>
          </span>
          <span class="ep-progreso">{progreso}</span>
        </button>

        <button
          type="button"
          class="borrar-episodio"
          aria-label="Borrar {etiqueta} de {serie.nombre}"
          on:click={() => onBorrarEpisodio(item)}
        >
          <Icono nombre="cerrar" tam={16} />
        </button>
      </li>
    {/each}
  </ul>
</article>

<style>
  .serie-historial {
    box-sizing: border-box;
    width: 100%;
    min-width: 0;
    background: var(--surface-card);
    border: 1px solid var(--border);
    border-radius: var(--r-lg);
    overflow: hidden;
    text-align: left;
  }
  .cabecera-serie {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--sp-1);
    padding: var(--sp-2);
  }
  .serie-principal {
    box-sizing: border-box;
    display: flex;
    align-items: center;
    gap: var(--sp-3);
    min-width: 0;
    min-height: var(--tap);
    padding: 0;
    background: none;
    border: none;
    border-radius: var(--r-md);
    color: var(--text-1);
    font-family: inherit;
    text-align: left;
    cursor: pointer;
  }
  .serie-principal:focus-visible,
  .borrar-serie:focus-visible,
  .episodio-principal:focus-visible,
  .borrar-episodio:focus-visible {
    outline: none;
    box-shadow: var(--ring);
  }
  .serie-principal:disabled {
    cursor: default;
    opacity: 0.6;
  }
  .portada {
    box-sizing: border-box;
    flex-shrink: 0;
    width: 56px;
    height: 80px;
    border-radius: var(--r-md);
    object-fit: cover;
    background: var(--bg-0);
  }
  .sin-portada {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: var(--text-3);
    font-size: var(--fs-xl);
    font-weight: bold;
  }
  .datos-serie {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }
  .titulo-serie {
    font-weight: bold;
    font-size: var(--fs-md);
    line-height: var(--lh-tight);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
  .meta-serie {
    color: var(--text-3);
    font-size: var(--fs-xs);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .mensaje {
    color: var(--text-3);
    font-size: var(--fs-xs);
  }
  .borrar-serie,
  .borrar-episodio {
    box-sizing: border-box;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: var(--tap);
    height: var(--tap);
    min-width: var(--tap);
    min-height: var(--tap);
    padding: 0;
    background: transparent;
    border: none;
    border-radius: var(--r-md);
    color: var(--text-3);
    cursor: pointer;
  }
  .borrar-serie:hover:not(:disabled),
  .borrar-episodio:hover {
    color: var(--danger);
  }
  .borrar-serie:disabled {
    cursor: default;
    opacity: 0.5;
  }
  .episodios {
    margin: 0;
    padding: 0 var(--sp-2) var(--sp-2);
    list-style: none;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .episodio-historial {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: var(--sp-1);
    min-width: 0;
  }
  .episodio-principal {
    box-sizing: border-box;
    display: grid;
    grid-template-columns: auto minmax(40px, 1fr) auto;
    align-items: center;
    gap: var(--sp-2);
    min-width: 0;
    min-height: var(--tap);
    padding: var(--sp-1) var(--sp-2);
    background: transparent;
    border: none;
    border-radius: var(--r-md);
    color: var(--text-1);
    font-family: inherit;
    text-align: left;
    cursor: pointer;
  }
  .ep-numero {
    font-size: var(--fs-sm);
    white-space: nowrap;
  }
  .ep-barra {
    display: block;
    height: 4px;
    min-width: 40px;
    background: var(--border-strong);
    border-radius: var(--r-sm);
    overflow: hidden;
  }
  .ep-relleno {
    display: block;
    height: 100%;
    background: var(--brand-500);
  }
  .ep-progreso {
    color: var(--text-3);
    font-size: var(--fs-xs);
    white-space: nowrap;
  }
  /* Hover decorativo solo con puntero fino (P6); nada depende de él. */
  @media (hover: hover) and (pointer: fine) {
    .serie-principal:hover:not(:disabled),
    .episodio-principal:hover {
      background: var(--surface-chip-hover);
    }
  }
  @media (max-width: 899px) {
    .cabecera-serie {
      padding: var(--sp-2) var(--sp-2) var(--sp-1);
    }
  }
</style>
