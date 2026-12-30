/**
 * Controlador puro de la ventana nativa sin marco (T106).
 *
 * Sin dependencias externas ni referencias a Svelte o Wails: todas las
 * operaciones de plataforma entran inyectadas por `DepVentanaNativa`.
 */

export interface DepVentanaNativa {
  esMaximizada(): Promise<boolean>;
  minimizar(): void;
  alternarMaximizar(): void;
  fijarSiempreEncima(activo: boolean): void;
  cerrar(): void;
}

export interface ControladorVentana {
  estado(): { maximizada: boolean; siempreEncima: boolean };
  sincronizarMaximizada(): Promise<boolean>;
  minimizar(): void;
  alternarMaximizar(): Promise<boolean>;
  alternarSiempreEncima(): boolean;
  cerrar(): void;
}

export function crearControladorVentana(dep: DepVentanaNativa): ControladorVentana {
  let maximizada = false;
  let siempreEncima = false;

  async function sincronizarMaximizada(): Promise<boolean> {
    try {
      maximizada = Boolean(await dep.esMaximizada());
    } catch {
      maximizada = false;
    }
    return maximizada;
  }

  return {
    estado() {
      return { maximizada, siempreEncima };
    },

    sincronizarMaximizada,

    minimizar() {
      try {
        dep.minimizar();
      } catch {
        // Sin soporte de ventana nativa: ignorar sin propagar.
      }
    },

    async alternarMaximizar(): Promise<boolean> {
      try {
        dep.alternarMaximizar();
      } catch {
        // Sincroniza igualmente para reflejar el estado real.
      }
      return sincronizarMaximizada();
    },

    alternarSiempreEncima(): boolean {
      const anterior = siempreEncima;
      const nuevo = !siempreEncima;
      siempreEncima = nuevo;
      try {
        dep.fijarSiempreEncima(nuevo);
      } catch {
        siempreEncima = anterior;
      }
      return siempreEncima;
    },

    cerrar() {
      try {
        dep.cerrar();
      } catch {
        // Sin soporte de ventana nativa: ignorar sin propagar.
      }
    },
  };
}

/**
 * Texto contextual para la barra de título personalizada según la vista activa.
 */
export function tituloContextoVentana(
  vistaActual: 'busqueda' | 'detalle' | 'reproductor',
  seleccionActual: { title?: string; provider?: string; episodeNumber?: number } | null,
  nombresProveedor: Record<string, string>
): string {
  const titulo = seleccionActual?.title?.trim() ?? '';
  if (vistaActual === 'busqueda' || !titulo) {
    return 'Comfort Anime Desktop';
  }

  if (vistaActual === 'detalle') {
    const prov = seleccionActual?.provider?.trim() ?? '';
    if (prov) {
      const provNombre = nombresProveedor[prov] ?? prov;
      return `${titulo} — ${provNombre}`;
    }
    return titulo;
  }

  const ep = seleccionActual?.episodeNumber;
  if (typeof ep === 'number' && ep > 0) {
    return `${titulo} · Ep. ${ep} — Reproduciendo`;
  }
  return `${titulo} — Reproduciendo`;
}
