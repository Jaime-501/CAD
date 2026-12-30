<script lang="ts">
  /**
   * T74: cabecera compacta y única de las vistas de detalle y reproductor.
   *
   * "← Atrás" (icono `flecha-izq` + texto), bloque de título (`h1` o `h2`
   * según `nivel`) y subtítulo opcional, con un slot `acciones` a la derecha
   * (la estrella de favorito). T88: detalle y reproductor son la vista
   * principal, así que usan `nivel={1}`; el nivel 2 queda para usos anidados. En
   * modo estrecho (`< 900 px`, mismo corte que `isNarrow`) gana el objetivo
   * táctil de `--tap`, el título se recorta a una línea con elipsis y, con
   * `fija`, la cabecera queda pegada arriba con `--surface-panel` + blur.
   *
   * Sintaxis clásica de Svelte (`export let`), sin runes; solo tokens.
   */
  import Icono from './Icono.svelte';

  export let titulo: string;
  export let subtitulo = '';
  /** Nivel del encabezado: 1 en detalle/reproductor (T88), 2 si va anidada. */
  export let nivel: 1 | 2 = 2;
  /** `true` ⇒ cabecera pegajosa arriba en modo estrecho (detalle). */
  export let fija = false;
  export let onAtras: () => void = () => {};
</script>

<header class="cabecera" class:fija>
  <button type="button" class="atras" aria-label="Volver" on:click={onAtras}>
    <Icono nombre="flecha-izq" tam={20} />
    <span class="etiqueta-atras">Atrás</span>
  </button>

  <div class="titulos">
    <svelte:element this={`h${nivel}`} class="titulo">{titulo}</svelte:element>
    {#if subtitulo !== ''}
      <p class="subtitulo">{subtitulo}</p>
    {/if}
  </div>

  <div class="acciones">
    <slot name="acciones" />
  </div>
</header>

<style>
  .cabecera {
    display: flex;
    align-items: center;
    gap: var(--sp-4);
    margin-bottom: 1.5rem;
  }
  .titulos {
    min-width: 0;
  }
  .cabecera .titulo {
    margin: 0;
    text-align: left;
    font-family: var(--font-display);
    /* Conserva el tamaño por defecto del h2 aunque el nivel sea 1 (T88). */
    font-size: 1.5em;
  }
  .subtitulo {
    margin: var(--sp-1) 0 0;
    color: var(--text-3);
    font-size: var(--fs-sm);
  }
  .acciones {
    display: flex;
    align-items: center;
    flex-shrink: 0;
  }
  /* Botón secundario elegante para que el foco visual primario recaiga en el
     CTA principal de la ficha (T112). */
  .atras {
    display: inline-flex;
    align-items: center;
    flex-shrink: 0;
    gap: var(--sp-2);
    padding: var(--sp-2) var(--sp-3);
    border-radius: var(--r-md);
    border: var(--border-width, 1px) solid var(--border);
    background: var(--surface-chip);
    color: var(--text-1);
    font-weight: var(--fw-semibold);
    cursor: pointer;
    white-space: nowrap;
    transition:
      background var(--dur-fast) var(--ease-std),
      border-color var(--dur-fast) var(--ease-std),
      transform var(--dur-fast) var(--ease-std);
    -webkit-tap-highlight-color: transparent;
  }
  /* El icono de 20 px no debe agrandar el alto de la caja del botón. */
  .atras :global(svg) {
    margin-block: calc(-1 * var(--sp-1));
  }
  @media (hover: hover) and (pointer: fine) {
    .atras:hover {
      background: var(--surface-chip-hover);
      border-color: var(--border-strong);
    }
  }
  .atras:focus-visible {
    outline: none;
    box-shadow: var(--ring);
  }
  @media (prefers-reduced-motion: reduce) {
    .atras {
      transition: none;
    }
  }

  /* Modo estrecho (< 900 px): táctiles, una línea con elipsis y cabecera fija. */
  @media (max-width: 899px) {
    .cabecera {
      padding: calc(var(--sat) + var(--sp-2)) var(--gutter) var(--sp-2);
    }
    /* T83: sin cabecera fija, el gutter lo aporta el `.contenedor`. */
    .cabecera:not(.fija) {
      padding-inline: 0;
    }
    .atras {
      justify-content: center;
      min-width: var(--tap);
      min-height: var(--tap);
    }
    .cabecera .titulo {
      font-size: var(--fs-lg);
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    .subtitulo {
      font-size: var(--fs-sm);
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    .acciones {
      margin-left: auto;
    }
    /* Fondo a todo el ancho del `.contenedor`: los márgenes negativos cancelan
       su padding lateral y el padding propio (gutter) vuelve a alinear el
       contenido. */
    .cabecera.fija {
      position: sticky;
      top: 0;
      z-index: var(--z-sticky);
      margin: 0 calc(-1 * var(--gutter));
      padding: calc(var(--sat) + var(--sp-2)) var(--gutter) var(--sp-2);
      background: var(--surface-panel);
      border-bottom: 1px solid var(--border);
      backdrop-filter: blur(var(--blur-md));
      -webkit-backdrop-filter: blur(var(--blur-md));
    }
    @media (prefers-reduced-motion: reduce) {
      .cabecera,
      .atras {
        transition: none;
      }
    }
    /* T87: sin soporte de blur, la cabecera fija usa fondo opaco. */
    @supports not (backdrop-filter: blur(1px)) {
      .cabecera.fija {
        background: var(--bg-1);
      }
    }
  }
</style>
