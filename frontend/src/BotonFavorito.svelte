<script lang="ts">
  /**
   * Estrella de favorito (T54): alterna la marca del anime que se está viendo.
   *
   * El estado sale de `clavesFavoritos` (la lista en memoria): no hay petición
   * `isFavorite` por montaje, solo `cargarFavoritos()` si aún no se ha pedido.
   * El cambio es optimista en `favoritos.ts`; si el backend falla se revierte
   * y aquí se muestra "No se pudo actualizar" durante 3 s.
   */
  import { onDestroy, onMount } from 'svelte';
  import {
    clavesFavoritos,
    cargarFavoritos,
    desmarcarFavorito,
    favoritosEstado,
    marcarFavorito,
  } from './favoritos';
  import Icono from './Icono.svelte';

  export let provider: string;
  export let animeId: string;
  export let titulo: string;
  export let cover: string;

  const AVISO_MS = 3000;

  let ocupado = false;
  let aviso = '';
  let temporizador: ReturnType<typeof setTimeout> | null = null;

  onMount(() => {
    if ($favoritosEstado === 'idle') void cargarFavoritos();
  });

  onDestroy(() => {
    if (temporizador !== null) clearTimeout(temporizador);
  });

  $: clave = `${provider}:${animeId}`;
  $: marcada = $clavesFavoritos.has(clave);

  async function alternar(): Promise<void> {
    if (ocupado) return;
    ocupado = true;
    try {
      if ($clavesFavoritos.has(clave)) {
        await desmarcarFavorito(provider, animeId);
      } else {
        await marcarFavorito({
          provider,
          anime_id: animeId,
          title: titulo,
          cover_url: cover,
        });
      }
      aviso = '';
    } catch (e) {
      console.warn('[BotonFavorito] no se pudo actualizar:', String(e));
      mostrarAviso('No se pudo actualizar');
    } finally {
      ocupado = false;
    }
  }

  function mostrarAviso(texto: string): void {
    if (temporizador !== null) clearTimeout(temporizador);
    aviso = texto;
    temporizador = setTimeout(() => {
      aviso = '';
      temporizador = null;
    }, AVISO_MS);
  }
</script>

<span class="favorito">
  <button
    type="button"
    class="estrella"
    class:marcada
    aria-pressed={marcada}
    aria-label={marcada ? 'Quitar de favoritos' : 'Añadir a favoritos'}
    title={marcada ? 'Quitar de favoritos' : 'Añadir a favoritos'}
    disabled={ocupado}
    on:click={() => void alternar()}
  >
    <Icono nombre={marcada ? 'estrella-llena' : 'estrella'} tam={20} />
  </button>
  {#if aviso !== ''}
    <span class="aviso" role="status">{aviso}</span>
  {/if}
</span>

<style>
  .favorito {
    display: inline-flex;
    align-items: center;
    gap: var(--sp-2);
    flex-shrink: 0;
  }
  .estrella {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 6px;
    background: transparent;
    border: var(--border-width, 1px) solid transparent;
    border-radius: var(--r-md);
    color: var(--text-3);
    cursor: pointer;
    transition:
      color var(--dur-fast) var(--ease-std),
      background var(--dur-fast) var(--ease-std),
      border-color var(--dur-fast) var(--ease-std);
  }
  .estrella.marcada {
    color: var(--fav);
    background: color-mix(in srgb, var(--fav) 12%, transparent);
    border-color: color-mix(in srgb, var(--fav) 40%, transparent);
  }
  /* T74: el hover solo en punteros finos (no se queda pegado en táctil). */
  @media (hover: hover) and (pointer: fine) {
    .estrella:hover:not(:disabled) {
      color: var(--fav);
    }
  }
  .estrella:disabled {
    opacity: 0.6;
    cursor: default;
  }
  .estrella:focus-visible {
    outline: none;
    box-shadow: var(--ring);
  }
  .aviso {
    font-size: var(--fs-xs);
    color: var(--danger);
  }
  /* T74: en modo estrecho, objetivo táctil de 44 px y aviso flotante que no
     cambia la altura de la cabecera. */
  @media (max-width: 899px) {
    .favorito {
      position: relative;
    }
    .estrella {
      min-width: var(--tap);
      min-height: var(--tap);
    }
    .aviso {
      position: absolute;
      top: 100%;
      right: 0;
      z-index: var(--z-sticky);
      background: var(--bg-2);
      padding: var(--sp-1) var(--sp-2);
      border-radius: var(--r-sm);
      font-size: var(--fs-xs);
    }
  }
</style>
