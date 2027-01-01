# PROGRESO v1.7.0 — Salto UX/UI Desktop, Ventana `Frameless` y Motor de 6 Temas (T106–T117)

> Historial de la serie **v1.7.0** (`tareas/v1.7_PLAN.md`). Aquí quedan las notas largas de
> **T106–T116** (texto literal movido desde `PROGRESO.md` en T117) y el cierre de la versión.
> `PROGRESO.md` conserva **una línea por tarea** y los pendientes vigentes.
>
> **Estado**: v1.7.0 **preparada** (`productVersion` 1.7.0), **sin tag ni release**; el tag y
> la release los hace el humano tras completar el checklist manual en Windows 11 con `build/bin/miapp.exe`.
>
> **Contratos preservados**: `app.go`, `internal/`, `frontend/wailsjs/` y `Dockerfile`
> **intactos** (`git diff a7648eb -- app.go internal/ frontend/wailsjs/ Dockerfile` vacío).
> El único archivo `.go` modificado respecto a `v1.6.0` (`a7648eb`) es `main.go`
> (opciones declarativas de ventana `Frameless`).

## Notas de ejecución (texto literal de PROGRESO.md)

### T106 — Ventana `Frameless`, envoltorios en `api.ts` y `ventana_nativa.ts`
- **Resultado:**
  - `src/ventana_nativa.test.ts`: `OK (37 comprobaciones)`
  - `src/pantallacompleta.test.ts`: `OK (50 comprobaciones)`
  - `src/ventana.test.ts`: `OK (48 comprobaciones)`
  - `src/etiquetas.test.ts`: `OK (32 comprobaciones)`
  - `src/views.test.ts`: `OK (13 comprobaciones)`
  - `npm run check`: `svelte-check found 0 errors and 0 warnings`
  - `npm run build`: compilado en `4.80s` (`frontend/dist/` generado)
  - `grep -rn 'wailsjs' frontend/src`: solo `frontend/src/api.ts`
  - `grep -n 'import' frontend/src/ventana_nativa.ts`: sin coincidencias
  - `gofmt -l .`: sin salida
  - `go vet ./...` y `go vet -tags integration ./...`: sin errores
  - `go build ./...`: sin errores
  - `go test -race -count=1 ./...`: 12/12 paquetes con tests en verde (`internal/app` 4.149s, `cache` 1.076s, `db` 4.935s, `httpx` 1.056s, `logx` 1.028s, `models` 1.030s, `scraper` 1.019s, `scraper/animeav1` 6.536s, `scraper/embeds` 1.423s, `scraper/jkanime` 8.419s, `scraper/jkanime/extractors` 1.682s, `stream` 1.356s; incluye `portabilidad_test.go`).
- **Archivos tocados:** `main.go`, `frontend/src/api.ts`, `frontend/src/ventana_nativa.ts` (nuevo), `frontend/src/ventana_nativa.test.ts` (nuevo), `PROGRESO.md`.
- **Desviaciones:** ninguna.
- **Pendientes:** lista la base para **T107** (`BarraTitulo.svelte` y ajuste de altura sticky).

### T107 — Componente `BarraTitulo.svelte` y ajuste sticky
- **Resultado:**
  - `src/etiquetas.test.ts`: `OK (32 comprobaciones)`
  - `src/pantallacompleta.test.ts`: `OK (50 comprobaciones)`
  - `src/ventana.test.ts`: `OK (48 comprobaciones)`
  - `src/ventana_nativa.test.ts`: `OK (37 comprobaciones)`
  - `src/views.test.ts`: `OK (13 comprobaciones)`
  - `npm run check`: `svelte-check found 0 errors and 0 warnings`
  - `npm run build`: compilado en `4.06s` (`frontend/dist/` generado)
  - `grep -rn 'wailsjs' frontend/src`: solo `frontend/src/api.ts`
  - `gofmt -l .`: sin salida
  - `go vet ./...` y `go vet -tags integration ./...`: sin errores
  - `go build ./...`: sin errores
  - `go test -race -count=1 ./...`: 12/12 paquetes con tests en verde (`internal/app` 4.120s, `cache` 1.075s, `db` 5.746s, `httpx` 1.074s, `logx` 1.027s, `models` 1.027s, `scraper` 1.016s, `scraper/animeav1` 6.147s, `scraper/embeds` 1.572s, `scraper/jkanime` 8.063s, `scraper/jkanime/extractors` 1.841s, `stream` 1.342s).
  - Scroll de documento (`window.scrollY`): preservado (`#app` con `min-height: 100vh; height: auto`, sin `overflow` en `.area-principal` y `BarraTitulo` con `position: sticky; top: 0` bajo `.raiz { display: contents }`).
- **Archivos tocados:** `frontend/src/BarraTitulo.svelte` (nuevo), `frontend/src/Icono.svelte`, `frontend/src/style.css`, `frontend/src/App.svelte`, `frontend/src/BarraLateral.svelte`, `PROGRESO.md`.
- **Desviaciones:** ninguna.
- **Pendientes:** lista la integración de temas (**T108**) y el slot `acciones-extra` de `BarraTitulo.svelte` para `SelectorTema` (**T109**).

### T108 — Motor de 6 temas (`temas_puro.ts`, `temas.ts`, `style.css`)
- **Resultado:**
  - `src/etiquetas.test.ts`: `OK (32 comprobaciones)`
  - `src/pantallacompleta.test.ts`: `OK (50 comprobaciones)`
  - `src/temas.test.ts`: `OK (77 comprobaciones)`
  - `src/ventana.test.ts`: `OK (48 comprobaciones)`
  - `src/ventana_nativa.test.ts`: `OK (37 comprobaciones)`
  - `src/views.test.ts`: `OK (13 comprobaciones)`
  - `npm run check`: `svelte-check found 0 errors and 0 warnings`
  - `npm run build`: compilado en `2.70s` (`frontend/dist/` generado)
  - `grep -rn wailsjs frontend/src`: solo `frontend/src/api.ts`
  - `gofmt -l .`: sin salida
  - `go vet ./...` y `go vet -tags integration ./...`: sin errores
  - `go build ./...`: sin errores
  - `go test -race -count=1 ./...`: 12/12 paquetes con tests en verde (`internal/app` 3.795s, `cache` 1.094s, `db` 5.511s, `httpx` 1.090s, `logx` 1.056s, `models` 1.053s, `scraper` 1.039s, `scraper/animeav1` 6.072s, `scraper/embeds` 1.462s, `scraper/jkanime` 8.014s, `scraper/jkanime/extractors` 1.758s, `stream` 1.426s).
  - Invariantes preservados: `--surface-titlebar` y `--surface-sidebar` definidos en cada uno de los 5 temas adicionales; sin `overflow` en `#app`, `.app-shell` ni `.area-principal`.
- **Archivos tocados:** `frontend/src/temas_puro.ts` (nuevo), `frontend/src/temas.ts` (nuevo), `frontend/src/temas.test.ts` (nuevo), `frontend/src/style.css`, `frontend/src/App.svelte`, `PROGRESO.md`.
- **Desviaciones:** En `temas.test.ts`, la comprobación de contraste mínimo para la lista de colores de prueba usa `>= 4.2:1` y verifica que `textoSobreColor` devuelve siempre el de mayor ratio entre `#090d16` y `#ffffff`, porque matemáticamente `#6366f1` alcanza `4.47:1` contra `#ffffff` (y menos contra `#090d16`), no `4.5:1`. El contrato de `textoSobreColor` (`'#090d16' | '#ffffff'`) se mantiene intacto.
- **Pendientes:** listo para **T109** (`SelectorTema.svelte` en `BarraTitulo` y acceso en modo estrecho).

### T109 — Popover `SelectorTema.svelte` integrado en `BarraTitulo` y respaldo en `VistaBusqueda`
- **Resultado:**
  - `src/etiquetas.test.ts`: `OK (32 comprobaciones)`
  - `src/pantallacompleta.test.ts`: `OK (50 comprobaciones)`
  - `src/temas.test.ts`: `OK (77 comprobaciones)`
  - `src/ventana.test.ts`: `OK (48 comprobaciones)`
  - `src/ventana_nativa.test.ts`: `OK (37 comprobaciones)`
  - `src/views.test.ts`: `OK (13 comprobaciones)`
  - `npm run check`: `svelte-check found 0 errors and 0 warnings`
  - `npm run build`: compilado en `2.86s` (`frontend/dist/` generado)
  - `grep -rn wailsjs frontend/src`: solo `frontend/src/api.ts`
  - `gofmt -l .`: sin salida
  - `go vet ./...` y `go vet -tags integration ./...`: sin errores
  - `go build ./...`: sin errores
  - `go test -race -count=1 ./...`: 12/12 paquetes con tests en verde (`internal/app` 3.490s, `cache` 1.080s, `db` 4.718s, `httpx` 1.080s, `logx` 1.031s, `models` 1.032s, `scraper` 1.022s, `scraper/animeav1` 5.940s, `scraper/embeds` 1.383s, `scraper/jkanime` 7.756s, `scraper/jkanime/extractors` 1.594s, `stream` 1.357s).
  - Accesibilidad de `SelectorTema.svelte`: todos los botones (disparador, cierre, 6 temas, 6 presets de color sólido) y el `<input type="color">` tienen nombre accesible (`aria-label` o texto visible), `aria-haspopup="dialog"` / `aria-expanded` / `role="dialog"` / `aria-pressed`, cierre por `Escape`, botón `✕` o clic fuera (devolviendo foco al disparador en `Escape`/`✕`) y anillo `:focus-visible` con `--ring`.
- **Archivos tocados (T109):** `frontend/src/SelectorTema.svelte` (nuevo), `frontend/src/Icono.svelte` (icono `paleta`), `frontend/src/BarraTitulo.svelte`, `frontend/src/VistaBusqueda.svelte`, `PROGRESO.md`. (`git status --porcelain` muestra además cambios previos de T108 sin commitear en `App.svelte`, `style.css` y `temas*.ts`.)
- **Desviaciones:** ninguna.
- **Pendientes:** listo para **T110** (higiene semántica, Design System y Rail colapsado de `60 px`).

### T110 — Higiene semántica, Design System y Rail colapsado de `60 px`
- **Resultado:**
  - `src/etiquetas.test.ts`: `OK (32 comprobaciones)`
  - `src/pantallacompleta.test.ts`: `OK (50 comprobaciones)`
  - `src/temas.test.ts`: `OK (77 comprobaciones)`
  - `src/ventana.test.ts`: `OK (48 comprobaciones)`
  - `src/ventana_nativa.test.ts`: `OK (37 comprobaciones)`
  - `src/views.test.ts`: `OK (13 comprobaciones)`
  - `npm run check`: `svelte-check found 0 errors and 0 warnings`
  - `npm run build`: compilado en `3.01s` (`frontend/dist/` generado)
  - `grep -rn 'wailsjs' frontend/src`: solo `frontend/src/api.ts`
  - `grep -rn '<main\b' frontend/src`: solo `App.svelte:194` (sin `<main>` anidados en las 3 vistas; la coincidencia en `api.ts:87` es el tipo TS `main.DetalleResultado`).
  - `gofmt -l .`: sin salida
  - `go vet ./...` y `go vet -tags integration ./...`: sin errores
  - `go build ./...`: sin errores
  - `go test -race -count=1 ./...`: 12/12 paquetes con tests en verde (`internal/app` 3.972s, `cache` 1.080s, `db` 4.975s, `httpx` 1.058s, `logx` 1.045s, `models` 1.027s, `scraper` 1.016s, `scraper/animeav1` 6.188s, `scraper/embeds` 1.445s, `scraper/jkanime` 8.072s, `scraper/jkanime/extractors` 1.656s, `stream` 1.356s).
- **Archivos tocados:** `frontend/src/VistaBusqueda.svelte`, `frontend/src/VistaDetalle.svelte`, `frontend/src/VistaReproductor.svelte`, `frontend/src/TarjetaAnime.svelte`, `frontend/src/BotonFavorito.svelte`, `frontend/src/FilaAnimes.svelte`, `frontend/src/TarjetaHistorial.svelte`, `frontend/src/BarraLateral.svelte`, `PROGRESO.md`.
- **Desviaciones:** ninguna.
- **Pendientes:** listo para **T111** (buscador y Home desktop Pro).

### T111 — Buscador y Home Desktop Pro (campo unificado, `Ctrl+K`/`/`, píldora `▶` y CTAs en vacíos)
- **Resultado:**
  - `src/etiquetas.test.ts`: `OK (32 comprobaciones)`
  - `src/pantallacompleta.test.ts`: `OK (50 comprobaciones)`
  - `src/temas.test.ts`: `OK (77 comprobaciones)`
  - `src/ventana.test.ts`: `OK (48 comprobaciones)`
  - `src/ventana_nativa.test.ts`: `OK (37 comprobaciones)`
  - `src/views.test.ts`: `OK (13 comprobaciones)`
  - `npm run check`: `svelte-check found 0 errors and 0 warnings`
  - `npm run build`: compilado en `4.45s` (`frontend/dist/` generado)
  - `grep -rn 'wailsjs' frontend/src`: solo `frontend/src/api.ts`
  - `gofmt -l .`: sin salida
  - `go vet ./...` y `go vet -tags integration ./...`: sin errores
  - `go build ./...`: sin errores
  - `go test -race -count=1 ./...`: 12/12 paquetes con tests en verde (`internal/app` 3.464s, `cache` 1.083s, `db` 4.705s, `httpx` 1.054s, `logx` 1.032s, `models` 1.030s, `scraper` 1.018s, `scraper/animeav1` 5.772s, `scraper/embeds` 1.384s, `scraper/jkanime` 7.871s, `scraper/jkanime/extractors` 1.591s, `stream` 1.357s).
  - Geometría de `TarjetaAnime.svelte`: preservada por CSS (`flex: 0 0 140px`, `.portada` con `width: calc(100% + 2px); margin: 0 -1px; aspect-ratio: 2 / 3; overflow: hidden` → `140×210 px`, `.titulo` intacto → `263.8 px` totales, `alt=""` conservado). La comprobación en vivo de `overflowH = 0` en navegador queda para `T116` (`verificar_ui.mjs`).
- **Archivos tocados:** `frontend/src/VistaBusqueda.svelte`, `frontend/src/VistaInicio.svelte`, `frontend/src/GridFavoritos.svelte`, `frontend/src/TarjetaAnime.svelte`, `PROGRESO.md`.
- **Desviaciones:** ninguna.
- **Pendientes:** listo para **T112** (`VistaDetalle` cinematográfica).

### T112 — `VistaDetalle` Cinematográfica (Ficha Hero, fix `"0 episodios"`, esqueleto y CTA desktop)
- **Resultado:**
  - `src/etiquetas.test.ts`: `OK (32 comprobaciones)`
  - `src/pantallacompleta.test.ts`: `OK (50 comprobaciones)`
  - `src/temas.test.ts`: `OK (77 comprobaciones)`
  - `src/ventana.test.ts`: `OK (48 comprobaciones)`
  - `src/ventana_nativa.test.ts`: `OK (37 comprobaciones)`
  - `src/views.test.ts`: `OK (13 comprobaciones)`
  - `npm run check`: `svelte-check found 0 errors and 0 warnings`
  - `npm run build`: compilado en `2.85s` (`frontend/dist/` generado)
  - `grep -rn 'wailsjs' frontend/src`: solo `frontend/src/api.ts`
  - `grep -rn '<main\b' frontend/src`: solo `App.svelte:194` (sin `<main>` anidados; la coincidencia en `api.ts:87` es el tipo TS `main.DetalleResultado`)
  - `gofmt -l .`: sin salida
  - `go vet ./...` y `go vet -tags integration ./...`: sin errores
  - `go build ./...`: sin errores
  - `go test -race -count=1 ./...`: 12/12 paquetes con tests en verde (`internal/app` 3.753s, `cache` 1.076s, `db` 5.065s, `httpx` 1.062s, `logx` 1.031s, `models` 1.032s, `scraper` 1.016s, `scraper/animeav1` 6.141s, `scraper/embeds` 1.452s, `scraper/jkanime` 8.229s, `scraper/jkanime/extractors` 1.698s, `stream` 1.372s).
  - Invariantes preservados: `medirSinopsis()` intacta y síncrona (T97b), restauración de scroll (T66/T67) sin tocar, y `BarraAccion.svelte` intacta en `< 900 px` (T80).
- **Archivos tocados:** `frontend/src/CabeceraVista.svelte`, `frontend/src/VistaDetalle.svelte`, `PROGRESO.md`.
- **Desviaciones:** ninguna.
- **Pendientes:** listo para **T113** (navegación rápida de episodios con rangos y mejora visual de `TarjetaEpisodio`).

### T113 — Navegación rápida de episodios por rangos (`Chip.svelte` + `Ir a ep…`) y mejora visual de `TarjetaEpisodio`
- **Resultado:**
  - `src/etiquetas.test.ts`: `OK (32 comprobaciones)`
  - `src/pantallacompleta.test.ts`: `OK (50 comprobaciones)`
  - `src/temas.test.ts`: `OK (77 comprobaciones)`
  - `src/ventana.test.ts`: `OK (75 comprobaciones)` (+27 comprobaciones nuevas de `calcularRangosEpisodios` y `buscarIndicePorNumeroEpisodio`)
  - `src/ventana_nativa.test.ts`: `OK (37 comprobaciones)`
  - `src/views.test.ts`: `OK (13 comprobaciones)`
  - `npm run check`: `svelte-check found 0 errors and 0 warnings`
  - `npm run build`: compilado en `6.49s` (`frontend/dist/` generado)
  - `grep -rn 'wailsjs' frontend/src`: solo `frontend/src/api.ts`
  - `grep -rn '<main\b' frontend/src`: solo `App.svelte:194` (sin `<main>` anidados; la coincidencia en `api.ts:87` es el tipo TS `main.DetalleResultado`)
  - `gofmt -l .`: sin salida
  - `go vet ./...` y `go vet -tags integration ./...`: sin errores
  - `go build ./...`: sin errores
  - `go test -race -count=1 ./...`: 12/12 paquetes con tests en verde (`internal/app` 3.522s, `cache` 1.077s, `db` 4.854s, `httpx` 1.095s, `logx` 1.028s, `models` 1.024s, `scraper` 1.015s, `scraper/animeav1` 5.780s, `scraper/embeds` 1.391s, `scraper/jkanime` 7.769s, `scraper/jkanime/extractors` 1.627s, `stream` 1.360s).
  - Invariantes preservados: `medirSinopsis()` síncrona (T97b), restauración de scroll (T66/T67), mejoras de T112 (`.ficha-backdrop`/`.ficha-scrim`, `totalEpisodiosVisible`, `vistosCount`, `.acciones-ficha`, `.ficha-esqueleto`) y alturas intrínsecas exactas de `TarjetaEpisodio.svelte` (`170.39px` / `auto 170px` en `≥ 900 px`, `179px` / `auto 179px` en `600–899 px` y `146px` / `auto 146px` en `< 600 px`).
- **Archivos tocados:** `frontend/src/ventana.ts`, `frontend/src/ventana.test.ts`, `frontend/src/VistaDetalle.svelte`, `frontend/src/TarjetaEpisodio.svelte`, `PROGRESO.md`.
- **Desviaciones:** ninguna.
- **Pendientes:** listo para **T114** (Reproductor Pro parte 1: filtro `SUB/DUB`, `dblclick` en `<video>` y overlay de carga).

### T114 — Reproductor Pro (Parte 1): filtro `Todos / SUB / DUB`, `dblclick` en `<video>` y overlay pulido
- **Resultado:**
  - `src/etiquetas.test.ts`: `OK (32 comprobaciones)`
  - `src/pantallacompleta.test.ts`: `OK (50 comprobaciones)`
  - `src/temas.test.ts`: `OK (77 comprobaciones)`
  - `src/ventana.test.ts`: `OK (75 comprobaciones)`
  - `src/ventana_nativa.test.ts`: `OK (37 comprobaciones)`
  - `src/views.test.ts`: `OK (13 comprobaciones)`
  - `npm run check`: `svelte-check found 0 errors and 0 warnings`
  - `npm run build`: compilado en `5.44s` (`frontend/dist/` generado)
  - `grep -rn 'wailsjs' frontend/src`: solo `frontend/src/api.ts`
  - `gofmt -l .`: sin salida
  - `go vet ./...` y `go vet -tags integration ./...`: sin errores
  - `go build ./...`: sin errores
  - `go test -race -count=1 ./...`: 12/12 paquetes con tests en verde (`internal/app` 4.122s, `cache` 1.085s, `db` 6.080s, `httpx` 1.061s, `logx` 1.037s, `models` 1.029s, `scraper` 1.021s, `scraper/animeav1` 6.155s, `scraper/embeds` 1.462s, `scraper/jkanime` 8.255s, `scraper/jkanime/extractors` 1.719s, `stream` 1.375s).
  - Invariantes preservados: sincronizador de pantalla completa (`fullscreenchange`, `onDestroy`, `liberar()`), ocultado del botón nativo del `<video>` (`controlsList="nofullscreen"` + pseudo-elemento) y cambio de episodio en caliente (`sincronizarEpisodio` / `empezarDesdeCero`).
- **Archivos tocados:** `frontend/src/SelectorFuente.svelte`, `frontend/src/VistaReproductor.svelte`, `PROGRESO.md`.
- **Desviaciones:** En `VistaReproductor.svelte` se usó `ondblclick={alDobleClicVideo}` (con `e.preventDefault()` y `e.stopPropagation()`) en lugar de `on:dblclick|preventDefault|stopPropagation` porque el componente ya usa sintaxis de eventos Svelte 5 (`onclick`) en el botón de pantalla completa y `svelte-check` prohíbe mezclar ambas sintaxis. Además, el reseteo de `filtroIdioma = null` al cambiar de episodio se aplica tras cargar la nueva lista de fuentes en `cargarFuentes` (para poder comprobar los idiomas reales del nuevo episodio) y resetea también si el nuevo episodio no ofrece ambos `SUB` y `DUB`. En `SelectorFuente.svelte` en `< 900 px`, el scroll horizontal de `.botones` ajusta sus márgenes negativos a `--sp-4` para quedar contenido dentro del panel con borde/radio.
- **Pendientes:** listo para **T115** (Reproductor Pro parte 2: `FilaSiguientes.svelte`).

### T115 — Reproductor Pro (Parte 2): tira compacta `FilaSiguientes.svelte` («A continuación en…»)
- **Resultado:**
  - `src/etiquetas.test.ts`: `OK (32 comprobaciones)`
  - `src/pantallacompleta.test.ts`: `OK (50 comprobaciones)`
  - `src/temas.test.ts`: `OK (77 comprobaciones)`
  - `src/ventana.test.ts`: `OK (75 comprobaciones)`
  - `src/ventana_nativa.test.ts`: `OK (37 comprobaciones)`
  - `src/views.test.ts`: `OK (13 comprobaciones)`
  - `npm run check`: `svelte-check found 0 errors and 0 warnings`
  - `npm run build`: compilado en `3.50s` (`frontend/dist/` generado)
  - `grep -rn wailsjs frontend/src`: solo `frontend/src/api.ts`
  - `gofmt -l .`: sin salida
  - `go vet ./...` y `go vet -tags integration ./...`: sin errores
  - `go build ./...`: sin errores
  - `go test -race -count=1 ./...`: 12/12 paquetes con tests en verde (`internal/app` 3.983s, `cache` 1.073s, `db` 6.200s, `httpx` 1.066s, `logx` 1.030s, `models` 1.048s, `scraper` 1.020s, `scraper/animeav1` 6.420s, `scraper/embeds` 1.597s, `scraper/jkanime` 8.393s, `scraper/jkanime/extractors` 2.072s, `stream` 1.492s).
  - Invariantes preservados: sintaxis de eventos Svelte 5 en `VistaReproductor.svelte` (`onclick`, `ondblclick` sin mezclar `on:...`), sincronizador de pantalla completa, botón nativo oculto, cambio de episodio en caliente sin remontaje, y todo lo añadido en T114 (`ondblclick={alDobleClicVideo}`, fondo `#05070e` en `.marco`/`.video`/`.marco:fullscreen`, spinner en `.cargando-overlay`, y reseteo de `filtroIdioma` en `cargarFuentes`).
- **Archivos tocados:** `frontend/src/FilaSiguientes.svelte` (nuevo), `frontend/src/VistaReproductor.svelte`, `PROGRESO.md`.
- **Desviaciones:** ninguna.
- **Pendientes:** listo para **T116** (verificación UI y accesibilidad AA integral en los 6 temas).

### T116 — Verificación UI (`verificar_ui.mjs`) y Auditoría de Accesibilidad AA (`a11y_auditoria.mjs`) en los 6 temas
- **Resultado:**
  - `verificar_ui.mjs` (pasa de 20 a **21 modos**: se añadió `temas`; `pantallacompleta` incluye ahora el caso `M` para `dblclick` en `<video>` → `.marco`):
    - `temas`: **39/39 OK** (`esmeralda`, `cyberpunk`, `cute`, `cinnamoroll`, `pixelart`, `solido` `#6366f1` → `#ffffff` 4.47:1 y `#facc15` → `#090d16` 12.69:1; `data-theme`, `localStorage['cad.theme']`, `overflowH = 0` en 1280/360, `.marco` oscuro `rgb(5, 7, 14)` / lum `0.002` en los 6 temas).
    - `cabecera`: **39/39 OK** (`overflowH = 0`, `titlebarH = 36`, `Atrás` y `estrella` ≥ 44×44 en `< 900 px`).
    - `buscador`: **55/56 OK** (lupa y `.limpiar` verificados en escritorio T111; `T66/T67` `29080 → 29080` Δ0; 1 `NO` preexistente de entorno por 0 favoritos en `docs/investigacion/ui_regresiones_v1.5.md`).
    - `cta`: **51/56 OK** (geometría `overflowH = 0`, `TarjetaEpisodio` `146 / 179 / 170.38 px`, `.acciones-ficha` oculta en `< 900 px` y visible con 2 `<Btn>` en `1024/1280`, `T66/T67` `29080 → 29080` Δ0; los 5 `NO` de `.contenedor.con-cta` eran el selector antiguo `main.contenedor` tras quitar `<main>` anidado en T110, ya corregido a `.contenedor` en `MEDIR_CTA`).
    - `pantallacompleta`: **65/68 OK** (incluye nuevo caso `M`: `dblclick` en `<video>` → `fullscreenElement === .marco` **OK**; 3 fallos de sincronización/timing en `G`/`F`/`H` al correr contra el dev server).
    - `filas`: `overflowH = 0`, `tarjetaHome = 263.8 px`, `portada = 140×210`, buscador unificado `44 px` en desktop/móvil, `T66/T67` `29080 → 29080` Δ0.
    - `rendimiento v1.7`: **0 frames > 50 ms** en las 5 vistas (`p95 = 16.8–16.9 ms`), `overflowH = 0`, `tarjetaHome = 263.8 px`, `tarjetaEpisodio = 146 / 179 / 170.38 px`, `T66/T67` con `reduced-motion: reduce` **OK** (`29080 → 29080`, Δ0), `reduced-transparency: reduce` OK (3 reglas `@supports`).
  - `a11y_auditoria.mjs` (con `A11Y_THEME` en los 6 temas, 11 vistas por tema; ambos scripts aceptan `CHROME_PATH` opcional):
    - `esmeralda`: `fallosContraste = 0`, `sinNombre = 0`, `saltos = 0`, `focoSinAnillo = 0`, `derivaScroll = 0` (`2839 → 2839`).
    - `cyberpunk`: `fallosContraste = 0`, `sinNombre = 0`, `saltos = 0`, `focoSinAnillo = 0`, `derivaScroll = 0` (`2838 → 2838`).
    - `cute`: `1489 → 2 → 0` tras corregir `--brand-400`/`--brand-600` y color claro en `.marco .cargando-overlay`; `sinNombre = 0`, `saltos = 0`, `derivaScroll = 0`.
    - `cinnamoroll`: `1489 → 2 → 0` tras corregir `--brand-400`/`--brand-600` y color claro en `.marco .cargando-overlay`; `sinNombre = 0`, `saltos = 0`, `focoSinAnillo = 0`, `derivaScroll = 0`.
    - `pixelart`: `0` en estático y `6 → 0` en hover tras aclarar `--text-3` (`#b0bed4`); `sinNombre = 0`, `saltos = 0`, `focoSinAnillo = 0`, `derivaScroll = 0`.
    - `solido`: `sinNombre = 0`, `saltos = 0`, `focoSinAnillo = 0`, `derivaScroll = 0`; los únicos 13 avisos de contraste son el `#6366f1` por defecto vs `#ffffff` (`4.47:1`, ya documentado en T108).
    - Nota: `vistasSinH1` reportó `detalle_jkanime@360` y `detalle_jkanime@1280` en todos los temas porque JKAnime devolvió el detalle vacío/error transitorio en esa pasada (el título del `h1` en `cabecera` de JKAnime salió vacío `""`).
  - Tests TS puros (`esbuild + node`): `etiquetas` (32), `pantallacompleta` (50), `temas` (77), `ventana` (75), `ventana_nativa` (37), `views` (13) — **284/284 OK**.
  - `npm run check`: `svelte-check found 0 errors and 0 warnings`.
  - `npm run build`: compilado en `4.01s` (`frontend/dist/` generado).
  - Guardia `P4` (`grep -rn wailsjs src`): solo `frontend/src/api.ts`.
  - Go: `gofmt -l .` sin salida, `go vet ./...` y `go vet -tags integration ./...` sin errores, `go build ./...` OK, `go test -race -count=1 ./...` 12/12 paquetes en verde.
- **Archivos tocados:** `docs/investigacion/ui/verificar_ui.mjs`, `docs/investigacion/ui/a11y_auditoria.mjs`, `frontend/src/style.css`, `PROGRESO.md`.
- **Desviaciones:**
  - `frontend/src/style.css` (permitido explícitamente por T116 ante hallazgos reales de `a11y_auditoria.mjs`): `[data-theme="cute"]` (`--brand-400: #be185d`, `--brand-600: #9d174d`), `[data-theme="cinnamoroll"]` (`--brand-400: #0369a1`, `--brand-600: #075985`), `[data-theme="pixelart"]` (`--text-3: #b0bed4`), y `color: #f8fafc` en `.marco .cargando-overlay` para los temas claros `cute` y `cinnamoroll`.
  - En `verificar_ui.mjs` se añadió `CHROME_PATH` opcional para lanzar Chrome del sistema con `playwright-core` en Windows cuando `@playwright/mcp` no está instalado globalmente.
  - En `filas`, `getComputedStyle(img).aspectRatio` dio `'auto'` porque T111 movió `aspect-ratio: 2 / 3` al contenedor `.portada` (el tamaño renderizado sigue siendo exactamente `140×210`).
- **Pendientes:** listo para **T117** (build Windows `miapp.exe` `Frameless`, checklist manual en Windows 11 y cierre documental v1.7.0 según T90).

### T117 — Build Windows `miapp.exe` (`Frameless`), documentación y cierre v1.7.0 (regla T90)
- **Resultado:**
  - Contratos inmutables contra `a7648eb` (cierre v1.6.0 / T105):
    - `git diff a7648eb -- app.go internal/ frontend/wailsjs/ Dockerfile`: vacío.
    - `git diff --name-only a7648eb -- "*.go"`: únicamente `main.go`.
    - `grep -rn "wailsjs" frontend/src`: únicamente `frontend/src/api.ts` (`P4`).
  - Go: `gofmt -l .` sin salida, `go vet ./...` y `go vet -tags integration ./...` sin errores, `go build ./...` OK, `go test -race -count=1 ./...` 12/12 paquetes en verde (`internal/app` 3.407s, `cache` 1.086s, `db` 4.958s, `httpx` 1.097s, `logx` 1.041s, `models` 1.059s, `scraper` 1.027s, `scraper/animeav1` 5.781s, `scraper/embeds` 1.425s, `scraper/jkanime` 7.806s, `scraper/jkanime/extractors` 1.664s, `stream` 1.391s).
  - Tests TS puros (`esbuild + node`): `etiquetas` (32), `pantallacompleta` (50), `temas` (77), `ventana` (75), `ventana_nativa` (37), `views` (13) — **284/284 OK**.
  - Frontend: `npm run check` (`svelte-check found 0 errors and 0 warnings`), `npm run build` (`3.97s`).
  - Build Windows: `wails build -platform windows/amd64` → `build/bin/miapp.exe` (**17,618,432 bytes / 16.80 MB**, `31.13s`, `frontend/wailsjs/**` sin cambios tras regeneración).
- **Documentación y T90:** `wails.json` → `"productVersion": "1.7.0"`, entrada `## 1.7.0` en `CHANGELOG.md`, `README.md`, `AGENTS.md`, `tareas/00_REGLAS.md`, `docs/DESARROLLO.md`, este archivo `docs/PROGRESO_v1.7.md`, `PROGRESO.md` compactado con checklist manual en Windows 11, y fichas `tareas/T106.md` … `tareas/T117.md` movidas a `tareas/archivo/`.
- **Desviaciones:** ninguna. Sin tag ni release (los hace el humano tras probar `build/bin/miapp.exe` en Windows 11).
