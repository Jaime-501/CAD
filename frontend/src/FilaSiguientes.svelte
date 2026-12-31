<script lang="ts">
  import type { models } from './api';

  /**
   * T115: tira compacta «A continuación» bajo el selector de fuentes del
   * reproductor. Muestra el episodio actual y hasta los 7 siguientes del
   * anime abierto para saltar entre episodios sin salir del reproductor.
   */
  export let tituloAnime = '';
  export let episodios: models.Episode[] = [];
  export let actualId = '';
  export let progreso: Record<string, models.WatchProgress> = {};
  export let onElegir: (ep: models.Episode) => void;

  $: indiceActual = episodios.findIndex((ep) => ep.id === actualId);
  $: tramo = indiceActual === -1 ? [] : episodios.slice(indiceActual, indiceActual + 8);
  $: visible = tramo.length > 1;

  function tituloDe(ep: models.Episode): string {
    const limpio = ep.title?.trim() ?? '';
    return limpio !== '' ? limpio : `Episodio ${ep.number}`;
  }

  function estadoDe(ep: models.Episode, posicion: number): string {
    if (ep.id === actualId) return 'Reproduciendo ahora';
    if (posicion === 1) return 'Siguiente episodio';
    if (progreso[ep.id]?.is_watched) return 'Visto ✓';
    return 'Pendiente';
  }

  function elegir(ep: models.Episode): void {
    if (ep.id === actualId) return;
    onElegir(ep);
  }
</script>

{#if visible}
  <section class="fila-siguientes" aria-label="Episodios siguientes">
    <div class="cabecera">
      <h2>A continuación{tituloAnime ? ` en ${tituloAnime}` : ''}</h2>
      <span class="atajo">Atajo tecla N para el siguiente</span>
    </div>

    <div class="lista">
      {#each tramo as ep, posicion (ep.id)}
        {@const esActual = ep.id === actualId}
        {@const esSiguiente = posicion === 1}
        {@const esVisto = !esActual && !esSiguiente && Boolean(progreso[ep.id]?.is_watched)}
        <button
          type="button"
          class="sig-card"
          class:actual={esActual}
          class:siguiente={esSiguiente}
          aria-current={esActual ? 'true' : undefined}
          on:click={() => elegir(ep)}
        >
          <span class="sig-num" aria-hidden="true">
            {#if ep.thumbnail && ep.thumbnail !== ''}
              <img src={ep.thumbnail} alt="" loading="lazy" />
            {:else}
              {ep.number}
            {/if}
          </span>
          <span class="sig-meta">
            <span class="sig-titulo">{tituloDe(ep)}</span>
            <span
              class="sig-estado"
              class:estado-actual={esActual}
              class:estado-visto={esVisto}
            >
              {estadoDe(ep, posicion)}
            </span>
          </span>
        </button>
      {/each}
    </div>
  </section>
{/if}

<style>
  .fila-siguientes {
    margin-top: var(--sp-5);
  }
  .cabecera {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    justify-content: space-between;
    gap: var(--sp-2);
    margin-bottom: var(--sp-3);
  }
  .cabecera h2 {
    margin: 0;
    font-family: var(--font-display);
    font-size: var(--fs-md);
    font-weight: var(--fw-semibold);
    color: var(--text-1);
    line-height: 1.3;
  }
  .atajo {
    font-size: 12px;
    color: var(--text-3);
  }
  .lista {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(210px, 1fr));
    gap: var(--sp-3);
  }
  .sig-card {
    display: flex;
    align-items: center;
    gap: var(--sp-3);
    min-width: 0;
    min-height: 64px;
    padding: var(--sp-2) var(--sp-3);
    border-radius: var(--r-md);
    border: var(--border-width, 1px) solid var(--border-subtle);
    background: var(--surface-card);
    color: var(--text-1);
    text-align: left;
    font: inherit;
    cursor: pointer;
    transition:
      border-color var(--dur-fast) var(--ease-out),
      background-color var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-out);
  }
  .sig-card:focus-visible {
    outline: none;
    box-shadow: var(--ring);
  }
  .sig-card:active {
    transform: scale(0.98);
  }
  .sig-card.actual {
    border-color: var(--brand-400);
    background: color-mix(in srgb, var(--brand-500) 14%, var(--surface-card));
    cursor: default;
  }
  .sig-card.actual:active {
    transform: none;
  }
  .sig-num {
    flex: 0 0 44px;
    width: 44px;
    height: 44px;
    border-radius: var(--r-sm);
    background: var(--surface-chip);
    border: 1px solid var(--border);
    color: var(--text-1);
    font-family: var(--font-display);
    font-size: var(--fs-sm);
    font-weight: var(--fw-semibold);
    display: grid;
    place-items: center;
    overflow: hidden;
  }
  .sig-card.actual .sig-num {
    border-color: var(--border-accent);
    color: var(--brand-400);
  }
  .sig-num img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }
  .sig-meta {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
    flex: 1;
  }
  .sig-titulo {
    font-size: var(--fs-sm);
    font-weight: var(--fw-medium);
    color: var(--text-1);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .sig-estado {
    font-size: 12px;
    color: var(--text-3);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .sig-estado.estado-actual {
    color: var(--brand-400);
    font-weight: var(--fw-semibold);
  }
  .sig-estado.estado-visto {
    color: var(--text-2);
  }
  @media (hover: hover) and (pointer: fine) {
    .sig-card:not(.actual):hover {
      border-color: var(--brand-400);
      background: var(--surface-chip-hover);
    }
  }
  @media (max-width: 899px) {
    .atajo {
      display: none;
    }
    .lista {
      display: flex;
      overflow-x: auto;
      scroll-snap-type: x proximity;
      scrollbar-width: none;
      margin-inline: calc(-1 * var(--gutter));
      padding-inline: var(--gutter);
      scroll-padding-inline: var(--gutter);
      overscroll-behavior-x: contain;
    }
    .lista::-webkit-scrollbar {
      display: none;
    }
    .sig-card {
      flex: 0 0 min(260px, 78vw);
      scroll-snap-align: start;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .sig-card {
      transition: none;
    }
  }
</style>
