<script lang="ts">
  /**
   * Popover selector de los 6 temas visuales y color sólido libre (T109).
   *
   * Importa todo desde `./temas` (reexporta constantes y tipos de `temas_puro.ts`).
   * Con `compacto = true` se integra a 26 px en `BarraTitulo.svelte`; con
   * `compacto = false` respeta `--tap` (44 px) para su uso fuera de la barra.
   */
  import Icono from './Icono.svelte';
  import {
    aplicarTema,
    COLORES_SOLIDOS_PRESET,
    colorSolido,
    definicionTema,
    fijarColorSolido,
    temaActual,
    TEMAS,
    type TemaId,
  } from './temas';

  /** Modo compacto (26 px) para la barra de título de escritorio. */
  export let compacto = false;

  let abierto = false;
  let contenedorEl: HTMLDivElement | null = null;
  let disparadorEl: HTMLButtonElement | null = null;

  $: temaActivo = definicionTema($temaActual);
  $: muestraDisparador =
    temaActivo.id === 'solido' ? $colorSolido : temaActivo.muestraCss;

  function alternar(): void {
    abierto = !abierto;
  }

  function cerrar(devolverFoco: boolean): void {
    if (!abierto) return;
    abierto = false;
    if (devolverFoco) {
      disparadorEl?.focus();
    }
  }

  function elegirTema(id: TemaId): void {
    aplicarTema(id);
  }

  function activarColorSolido(hex: string): void {
    if ($temaActual !== 'solido') {
      aplicarTema('solido');
    }
    fijarColorSolido(hex);
  }

  function alElegirColorLibre(e: Event): void {
    const input = e.currentTarget as HTMLInputElement | null;
    if (!input) return;
    activarColorSolido(input.value);
  }

  function alPointerDown(e: PointerEvent): void {
    if (!abierto || !contenedorEl) return;
    if (!contenedorEl.contains(e.target as Node)) {
      cerrar(false);
    }
  }

  function alKeydown(e: KeyboardEvent): void {
    if (!abierto) return;
    if (e.key === 'Escape') {
      e.preventDefault();
      cerrar(true);
    }
  }
</script>

<svelte:window on:pointerdown={alPointerDown} on:keydown={alKeydown} />

<div class="selector-tema" class:compacto bind:this={contenedorEl}>
  <button
    type="button"
    class="disparador"
    class:compacto
    class:abierto
    aria-haspopup="dialog"
    aria-expanded={abierto}
    aria-label="Cambiar tema visual"
    title="Tema actual: {temaActivo.nombre}"
    bind:this={disparadorEl}
    on:click={alternar}
  >
    <span class="muestra" style="background: {muestraDisparador};" aria-hidden="true"></span>
    <span class="disparador-icono" aria-hidden="true">
      <Icono nombre="paleta" tam={16} />
    </span>
    <span class="disparador-nombre">{temaActivo.nombre}</span>
  </button>

  {#if abierto}
    <div
      class="popover"
      role="dialog"
      aria-label="Tema de la aplicación"
    >
      <div class="popover-cabecera">
        <span class="popover-titulo">Tema de la aplicación</span>
        <button
          type="button"
          class="btn-cerrar"
          aria-label="Cerrar selector de tema"
          on:click={() => cerrar(true)}
        >
          <Icono nombre="cerrar" tam={16} />
        </button>
      </div>

      <div class="cuadricula">
        {#each TEMAS as t (t.id)}
          <button
            type="button"
            class="opcion-tema"
            class:activa={$temaActual === t.id}
            aria-pressed={$temaActual === t.id}
            on:click={() => elegirTema(t.id)}
          >
            <span class="muestra" style="background: {t.muestraCss};" aria-hidden="true"></span>
            <span class="opcion-nombre">{t.nombre}</span>
          </button>
        {/each}
      </div>

      <div class="bloque-solido">
        <span class="solido-etiqueta">Color sólido:</span>
        <div class="solido-controles">
          {#each COLORES_SOLIDOS_PRESET as preset (preset)}
            <button
              type="button"
              class="muestra-preset"
              class:activa={$temaActual === 'solido' && $colorSolido.toLowerCase() === preset.toLowerCase()}
              style="background: {preset};"
              aria-label="Usar color sólido {preset}"
              aria-pressed={$temaActual === 'solido' && $colorSolido.toLowerCase() === preset.toLowerCase()}
              on:click={() => activarColorSolido(preset)}
            ></button>
          {/each}
          <input
            type="color"
            class="input-color"
            value={$colorSolido}
            aria-label="Elegir color sólido personalizado"
            title="Elegir color personalizado"
            on:input={alElegirColorLibre}
          />
        </div>
      </div>
    </div>
  {/if}
</div>

<style>
  .selector-tema {
    position: relative;
    display: inline-flex;
    align-items: center;
    --wails-draggable: no-drag;
  }

  .disparador {
    box-sizing: border-box;
    display: inline-flex;
    align-items: center;
    gap: var(--sp-2);
    min-height: var(--tap);
    padding: 0 var(--sp-3);
    border: var(--border-width, 1px) solid var(--border);
    border-radius: var(--r-full);
    background: var(--surface-chip);
    color: var(--text-1);
    font-family: inherit;
    font-size: var(--fs-xs);
    font-weight: var(--fw-semibold);
    line-height: 1;
    cursor: pointer;
    white-space: nowrap;
    transition:
      background var(--dur-fast) var(--ease-std),
      border-color var(--dur-fast) var(--ease-std),
      color var(--dur-fast) var(--ease-std);
  }

  .disparador.compacto {
    height: 26px;
    min-height: 26px;
    padding: 0 var(--sp-2);
    gap: 6px;
  }

  .disparador:hover,
  .disparador.abierto {
    background: var(--surface-chip-hover);
    border-color: var(--border-strong);
  }

  .disparador:focus-visible {
    outline: none;
    box-shadow: var(--ring);
  }

  .disparador-icono {
    display: inline-flex;
    color: var(--text-2);
  }

  .disparador-nombre {
    color: var(--text-1);
  }

  .muestra {
    display: inline-block;
    width: 10px;
    height: 10px;
    border-radius: var(--r-full);
    flex-shrink: 0;
    box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.2);
  }

  .popover {
    position: absolute;
    top: calc(100% + 6px);
    right: 0;
    z-index: calc(var(--z-titlebar, 60) + 10);
    box-sizing: border-box;
    width: min(304px, calc(100vw - var(--sp-6)));
    padding: var(--sp-3);
    background: var(--surface-panel);
    border: var(--border-width, 1px) solid var(--border);
    border-radius: var(--r-lg);
    box-shadow: var(--sh-panel);
    backdrop-filter: blur(var(--blur-lg));
    -webkit-backdrop-filter: blur(var(--blur-lg));
    color: var(--text-1);
  }

  .popover-cabecera {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--sp-2);
    margin-bottom: var(--sp-3);
  }

  .popover-titulo {
    font-family: var(--font-display);
    font-size: var(--fs-sm);
    font-weight: var(--fw-bold);
    color: var(--text-1);
  }

  .btn-cerrar {
    box-sizing: border-box;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    padding: 0;
    border: var(--border-width, 1px) solid var(--border-subtle);
    border-radius: var(--r-full);
    background: var(--surface-chip);
    color: var(--text-2);
    cursor: pointer;
    transition:
      background var(--dur-fast) var(--ease-std),
      color var(--dur-fast) var(--ease-std);
  }

  .btn-cerrar:hover {
    background: var(--surface-chip-hover);
    color: var(--text-1);
  }

  .btn-cerrar:focus-visible {
    outline: none;
    box-shadow: var(--ring);
  }

  .cuadricula {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--sp-2);
  }

  .opcion-tema {
    box-sizing: border-box;
    display: flex;
    align-items: center;
    gap: var(--sp-2);
    min-width: 0;
    min-height: 36px;
    padding: 0 var(--sp-3);
    border: var(--border-width, 1px) solid var(--border);
    border-radius: var(--r-full);
    background: var(--surface-chip);
    color: var(--text-1);
    font-family: inherit;
    font-size: var(--fs-xs);
    font-weight: var(--fw-semibold);
    text-align: left;
    cursor: pointer;
    transition:
      background var(--dur-fast) var(--ease-std),
      border-color var(--dur-fast) var(--ease-std),
      box-shadow var(--dur-fast) var(--ease-std);
  }

  .opcion-tema:hover {
    background: var(--surface-chip-hover);
    border-color: var(--border-strong);
  }

  .opcion-tema.activa {
    border-color: var(--brand-400);
    background: color-mix(in srgb, var(--brand-500) 14%, var(--surface-card));
    box-shadow: inset 0 0 0 1px var(--brand-400);
  }

  .opcion-tema:focus-visible {
    outline: none;
    box-shadow: var(--ring);
  }

  .opcion-nombre {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .bloque-solido {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--sp-2);
    margin-top: var(--sp-3);
    padding-top: var(--sp-3);
    border-top: var(--border-width, 1px) solid var(--border);
  }

  .solido-etiqueta {
    font-size: var(--fs-xs);
    font-weight: var(--fw-medium);
    color: var(--text-2);
    white-space: nowrap;
  }

  .solido-controles {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: nowrap;
  }

  .muestra-preset {
    box-sizing: border-box;
    width: 18px;
    height: 18px;
    padding: 0;
    border: 2px solid transparent;
    border-radius: var(--r-full);
    cursor: pointer;
    flex-shrink: 0;
    transition: transform var(--dur-fast) var(--ease-std), border-color var(--dur-fast) var(--ease-std);
  }

  .muestra-preset:hover {
    transform: scale(1.12);
  }

  .muestra-preset.activa {
    border-color: var(--text-1);
    box-shadow: 0 0 0 1px var(--bg-0);
  }

  .muestra-preset:focus-visible {
    outline: none;
    box-shadow: var(--ring);
  }

  .input-color {
    box-sizing: border-box;
    width: 24px;
    height: 20px;
    padding: 0;
    border: var(--border-width, 1px) solid var(--border);
    border-radius: var(--r-sm);
    background: transparent;
    cursor: pointer;
    flex-shrink: 0;
  }

  .input-color::-webkit-color-swatch-wrapper {
    padding: 1px;
  }

  .input-color::-webkit-color-swatch {
    border: none;
    border-radius: 2px;
  }

  .input-color:focus-visible {
    outline: none;
    box-shadow: var(--ring);
  }

  @media (prefers-reduced-motion: reduce) {
    .disparador,
    .btn-cerrar,
    .opcion-tema,
    .muestra-preset {
      transition: none;
    }
  }
</style>
