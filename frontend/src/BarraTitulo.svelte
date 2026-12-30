<script lang="ts">
  /**
   * Barra de título propia y minimalista para la ventana Frameless (T107).
   *
   * Usa `--wails-draggable: drag` en la barra y `no-drag` en los controles
   * interactivos. Se renderiza solo cuando existe el puente Wails y el
   * reproductor no está en pantalla completa (lo controla `App.svelte`).
   */
  import { onMount } from 'svelte';
  import {
    esVentanaMaximizada,
    ventanaAlternarMaximizar,
    ventanaCerrar,
    ventanaMinimizar,
    ventanaSiempreEncima,
  } from './api';
  import Icono from './Icono.svelte';
  import SelectorTema from './SelectorTema.svelte';
  import { crearControladorVentana } from './ventana_nativa';

  /** Subtítulo contextual vivo de la vista activa. */
  export let contexto = 'Comfort Anime Desktop';

  const controlador = crearControladorVentana({
    esMaximizada: esVentanaMaximizada,
    minimizar: ventanaMinimizar,
    alternarMaximizar: ventanaAlternarMaximizar,
    fijarSiempreEncima: ventanaSiempreEncima,
    cerrar: ventanaCerrar,
  });

  let maximizada = false;
  let siempreEncima = false;

  async function sincronizarEstadoMaximizada(): Promise<void> {
    maximizada = await controlador.sincronizarMaximizada();
  }

  onMount(() => {
    void sincronizarEstadoMaximizada();
  });

  async function alAlternarMaximizar(): Promise<void> {
    maximizada = await controlador.alternarMaximizar();
  }

  function alAlternarPin(): void {
    siempreEncima = controlador.alternarSiempreEncima();
  }

  function alDobleClic(e: MouseEvent): void {
    const objetivo = e.target as HTMLElement | null;
    if (objetivo?.closest('.controles')) return;
    void alAlternarMaximizar();
  }
</script>

<svelte:window on:resize={() => void sincronizarEstadoMaximizada()} />

<!-- svelte-ignore a11y_no_static_element_interactions -->
<header class="barra-titulo" aria-label="Barra de ventana" on:dblclick={alDobleClic}>
  <div class="marca">
    <span class="marca-punto" aria-hidden="true"></span>
    <span class="marca-nombre">CAD</span>
    <span class="marca-sep" aria-hidden="true">·</span>
    <span class="marca-contexto" title={contexto}>{contexto}</span>
  </div>

  <div class="controles">
    <slot name="acciones-extra" />

    <div class="slot-tema">
      <SelectorTema compacto />
    </div>

    <button
      type="button"
      class="ctrl ctrl-pin"
      class:activa={siempreEncima}
      aria-pressed={siempreEncima}
      aria-label="Fijar ventana siempre encima"
      title={siempreEncima ? 'Quitar siempre encima' : 'Fijar ventana siempre encima'}
      on:click={alAlternarPin}
    >
      <Icono nombre="pin" tam={16} />
    </button>

    <button
      type="button"
      class="ctrl"
      aria-label="Minimizar ventana"
      title="Minimizar"
      on:click={() => controlador.minimizar()}
    >
      <Icono nombre="minimizar" tam={16} />
    </button>

    <button
      type="button"
      class="ctrl"
      aria-label={maximizada ? 'Restaurar ventana' : 'Maximizar ventana'}
      title={maximizada ? 'Restaurar' : 'Maximizar'}
      on:click={() => void alAlternarMaximizar()}
    >
      <Icono nombre={maximizada ? 'restaurar' : 'maximizar'} tam={16} />
    </button>

    <button
      type="button"
      class="ctrl ctrl-cerrar"
      aria-label="Cerrar aplicación"
      title="Cerrar"
      on:click={() => controlador.cerrar()}
    >
      <Icono nombre="cerrar" tam={16} />
    </button>
  </div>
</header>

<style>
  .barra-titulo {
    position: sticky;
    top: 0;
    z-index: var(--z-titlebar);
    box-sizing: border-box;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--sp-3);
    height: var(--titlebar-h);
    padding: 0 0 0 var(--sp-3);
    background: var(--surface-titlebar);
    backdrop-filter: blur(var(--blur-md));
    -webkit-backdrop-filter: blur(var(--blur-md));
    border-bottom: 1px solid var(--border);
    color: var(--text-1);
    --wails-draggable: drag;
    user-select: none;
    -webkit-user-select: none;
  }

  .marca {
    display: flex;
    align-items: center;
    gap: var(--sp-2);
    min-width: 0;
    flex: 1;
    overflow: hidden;
  }

  .marca-punto {
    width: 8px;
    height: 8px;
    border-radius: var(--r-full);
    background: var(--grad-brand);
    box-shadow: var(--sh-glow);
    flex-shrink: 0;
  }

  .marca-nombre {
    font-family: var(--font-display);
    font-size: var(--fs-xs);
    font-weight: var(--fw-bold);
    letter-spacing: 0.06em;
    color: var(--text-1);
    flex-shrink: 0;
  }

  .marca-sep {
    color: var(--text-3);
    flex-shrink: 0;
  }

  .marca-contexto {
    font-size: var(--fs-xs);
    font-weight: var(--fw-medium);
    color: var(--text-3);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .controles {
    display: flex;
    align-items: stretch;
    height: 100%;
    flex-shrink: 0;
    --wails-draggable: no-drag;
  }

  .slot-tema {
    display: flex;
    align-items: center;
    padding-right: var(--sp-2);
  }

  .ctrl {
    box-sizing: border-box;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 44px;
    height: 100%;
    padding: 0;
    border: none;
    background: transparent;
    color: var(--text-2);
    cursor: pointer;
    transition: background var(--dur-fast) var(--ease-std), color var(--dur-fast) var(--ease-std);
  }

  .ctrl:hover {
    background: var(--surface-chip-hover);
    color: var(--text-1);
  }

  .ctrl:focus-visible {
    outline: none;
    box-shadow: inset 0 0 0 2px var(--brand-400);
  }

  .ctrl-pin.activa {
    color: var(--brand-400);
    background: color-mix(in srgb, var(--brand-500) 14%, transparent);
  }

  .ctrl-cerrar:hover {
    background: color-mix(in srgb, var(--alert) 88%, var(--bg-0));
    color: white;
  }

  @media (prefers-reduced-transparency: reduce) {
    .barra-titulo {
      background: var(--bg-1);
      backdrop-filter: none;
      -webkit-backdrop-filter: none;
    }
  }
</style>
