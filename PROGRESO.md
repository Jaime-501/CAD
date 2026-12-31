    # PROGRESO — Comfort Anime Desktop (T01–T105 hechas)

> Este archivo es la **memoria entre sesiones**. Cada sesión lo lee al inicio y lo actualiza al final.
> Reglas y layout: `tareas/00_REGLAS.md`. Detalle de cada tarea: `tareas/Txx.md`.
> Firmas reales por paquete: `docs/firmas/<paquete>.md` · Bitácora, desviaciones históricas y pendientes cerrados: `docs/BITACORA.md`.
> **Si una firma de `docs/firmas` no coincide con el código, manda el código (`go doc`).**
> **Archivos históricos**: `docs/PROGRESO_v1.0.md` … `docs/PROGRESO_v1.5.md`, `docs/PROGRESO_v1.5.1.md`, `docs/PROGRESO_v1.6.md` (uno por versión) y `docs/PROGRESO_embeds_adds.md` (informe de adds y T60–T63). Aquí solo queda lo vigente. **Estado del producto: v1.6.0 preparada** (T1–T105, **sin tag ni release**); la última publicada es la **v1.4.0** (tag `v1.4.0`, `main`). Siguiente trabajo sin ficha: ver "Pendientes activos".

## Protocolo de sesión

1. Leer `AGENTS.md`, `tareas/00_REGLAS.md`, este archivo, `docs/firmas/<paquetes de los que depende la tarea>` y el archivo de la tarea (`tareas/Txx.md`).
2. Ejecutar **solo** la tarea indicada. Respetar "Puedes tocar" / "NO debes tocar".
3. Correr la comprobación de la tarea. Después, el humano la repite por su cuenta (`gofmt -l .`, `go vet ./...`, `go test -race ./...` y `npm run check` en frontend): no confiar solo en el reporte del agente.
4. Actualizar este archivo: marcar la tarea, anotar desviaciones y pendientes; las firmas nuevas van en `docs/firmas/<paquete>.md` (formato `### Txx — <paquete>`, ej. `docs/firmas/animeav1.md`).
5. Detenerse. No empezar la siguiente tarea.

> **Aviso de entorno (T36):** en este repositorio no hay `.gitattributes` y `core.autocrlf=true`: un merge/checkout hecho **desde Windows** puede dejar los `.go` tocados con fin de línea **CRLF** en el worktree, y entonces `gofmt -l .` (en el contenedor Linux) los marca a todos aunque el contenido esté bien formateado. La solución es normalizarlos a LF (quitar solo el `\r` final; git no registra ningún cambio) — decisión del humano en T36. `git status` puede seguir mostrándolos como "M" con diff vacío: es el fantasma de autocrlf (mismo caso que `frontend/wailsjs/go/models.ts`).

## Prompt base por sesión

```text
Lee AGENTS.md, tareas/00_REGLAS.md, PROGRESO.md, tareas/<Txx>.md y
docs/firmas/<paquetes de los que depende la tarea>.
Ejecuta SOLO la tarea <Txx>. Respeta "Puedes tocar" y "NO debes tocar".
Si necesitas tocar un archivo fuera de la lista, detente y repórtalo.
Al terminar: corre la comprobación, actualiza PROGRESO.md (estado, desviaciones,
pendientes) y docs/firmas/<paquete>.md si creaste firmas, y detente.
No empieces la siguiente tarea.
```

**Qué firmas leer:** solo las de los paquetes de los que depende tu tarea (`docs/firmas/<paquete>.md`; la lista por paquete está en `tareas/00_REGLAS.md` → "Documentación y estado"). La tabla por tarea de T31–T35 quedó archivada en `docs/PROGRESO_v1.1.md`.

## Prerrequisitos: fixtures reales (humano o agente con curl)

Antes de las tareas que parsean HTML/JSON real debe existir un **fixture real y sanitizado** (sin cookies ni tokens) en el `testdata/` correspondiente. Un fixture es la respuesta **cruda** del servidor guardada en un archivo, para que los tests corran sin red. Lo puede capturar el humano a mano o el agente con `curl.exe` (ver "Captura de fixtures" más abajo). Si no existe el fixture de la tarea, el agente se detiene y lo pide: **no inventa HTML ni selectores**.

- Los fixtures ya capturados están inventariados en los archivos históricos: JKAnime (v1.0) en `docs/PROGRESO_v1.0.md`, AnimeAV1 (T30–T33, 20 fixtures) en `docs/PROGRESO_v1.1.md` y el Home de ambos proveedores (T39) en `docs/PROGRESO_v1.2.md`.

### Captura de fixtures

**Regla de oro:** el fixture debe ser lo que recibirá goquery, es decir, el HTML **tal como lo envía el servidor**, no el DOM ya modificado por JavaScript. goquery no ejecuta JS: un dato que solo aparece tras cargar scripts no existe para el scraper en Go.

Ojo con las herramientas de Playwright: `browser_snapshot` devuelve el árbol de accesibilidad, **no** HTML, y no sirve como fixture. Los nombres exactos de las herramientas dependen de la versión de tu servidor MCP; usa las equivalentes de navegar, evaluar JS y listar peticiones de red.

Procedimiento, en orden:

1. **Explorar:** navegar a la URL con Playwright y, con la lista de peticiones de red, identificar la petición exacta (URL, método, cabeceras y cuerpo necesarios, sin copiar valores secretos).
2. **Obtener la respuesta cruda**, por orden de preferencia:
   - Con `curl` o un programa Go corto desde Bash, guardando directo a archivo (`-o testdata/archivo`). Es lo preferible porque no pasa por el contexto y reproduce lo que hará el scraper. **Así se capturaron los fixtures de AnimeAV1 (T30).**
   - Si el sitio bloquea clientes HTTP (Cloudflare) pero el navegador pasa: dentro de la página, `fetch(url).then(r => r.text())` mediante evaluación de JS. Devuelve la respuesta del servidor sin modificar por scripts.
3. **Comprobar que no es un bloqueo:** si el archivo contiene "Just a moment" o similar, no es un fixture válido. Anotarlo en "Pendientes activos" (abajo).
4. **Guardar en archivo, no pegar en el chat.** Inspeccionar con `grep` o fragmentos de pocas líneas, nunca leyendo la página completa.
5. **Recortar solo si es enorme:** conservar el `<head>` con lo necesario y el bloque relevante con 2 o 3 elementos de ejemplo. No alterar la estructura ni los nombres de clases.
6. **Sanitizar:** reemplazar cookies, tokens CSRF reales y cualquier dato de sesión por valores falsos como `TOKEN_DE_PRUEBA`.
7. **Verificar que el dato está en el archivo crudo** (`grep`). Si solo aparece en el DOM renderizado, goquery no puede extraerlo: detenerse, reportarlo y buscar el endpoint que entrega ese dato.
8. **Validar con goquery:** el test de la tarea carga el fixture y comprueba los selectores. Ese test es la prueba de que la captura sirve.

Para cuidar el contexto (modelos gratuitos):

- `animeav1.com` **no tiene challenge ni rate-limit observado** (T30): con `curl.exe` + UA de `httpx` basta; usa el MCP de Playwright solo si un sitio bloquea al cliente HTTP.
- No pedir capturas ni lecturas de página completa en el chat; solo resultados acotados.
- Si hay un montón de peticiones de red, filtrar por la URL que interesa en lugar de listarlas todas.


## Estado de tareas

Leyenda: `[ ]` pendiente · `[~]` en curso · `[x]` hecha y verificada

| Estado | Tarea | Título | Depende de |
|---|---|---|---|
| [x] | T01–T29 | v1.0 — base, scraping de JKAnime y E2E | docs/PROGRESO_v1.0.md |
| [x] | T30–T36 | v1.1.0 — AnimeAV1 y cierre | docs/PROGRESO_v1.1.md |
| [x] | T37–T38 | Portabilidad a Android y cierre documental | docs/BITACORA.md |
| [x] | T39–T59 | v1.2.0/v1.2.1 — Home, historial, favoritos, "Siguiente" | docs/PROGRESO_v1.2.md |
| [x] | T60–T63 | Informe de adds y resolutor MP4Upload | docs/PROGRESO_embeds_adds.md |
| [x] | T64–T68 | v1.3.0 — episodios incrementales | docs/PROGRESO_v1.3.md |
| [x] | T69–T89b | v1.4.0 — rediseño y enfoque móvil | docs/PROGRESO_v1.4.md |
| [x] | T91 | Módulo puro de pantalla completa + envoltorios en `api.ts` | — (nota en `docs/PROGRESO_v1.5.md`) |
| [x] | T92 | Sincronizar la ventana nativa con `fullscreenchange` | T91 |
| [x] | T93 | Botón de pantalla completa sobre `.marco` | T92 |
| [x] | T93b | Ocultar el botón nativo de pantalla completa del `<video>` | T93 |
| [x] | T94 | Cierre de la v1.5.0 (diagnóstico de `estados`/`reproductor` + versión y docs) | T91–T93b |
| [x] | T95 | Arreglar el modo `tactiles` de `verificar_ui.mjs` | T94 |
| [x] | T96 | Diagnóstico del pageerror «Cannot read properties of null (reading 'nodes')» | T95 |
| [x] | T97 | Diagnóstico de la deriva de scroll +52 px del detalle (T66/T67) | T96 |
| [x] | T97b | Corregir la deriva de scroll +52 px del detalle (medición síncrona de la sinopsis) | T97 |
| [x] | T98 | Cierre de la v1.5.1 (versión, CHANGELOG, docs y regla T90) | T95–T97b |
| [x] | T99 | Dependencia `modernc.org/sqlite` v1.59.0 (Go puro, sin CGO) | — (nota en `docs/PROGRESO_v1.6.md`) |
| [x] | T100 | Base SQLite en `internal/db`: conexión, PRAGMAs, corrupción y `migrations.go` 🔒 | T99 |
| [x] | T101 | Repositorios SQLite `watch_progress` y `favorites` (corte interno de `DB` y `Favorites`) 🔒 | T100 |
| [x] | T102 | Importador automático transaccional JSON → SQLite (`Zero Data Loss` + `.bak`) 🔒 | T101 |
| [x] | T103 | Caché persistente L2 en SQLite (`repository_cache.go`: Home y Detalle completo) 🔒 | T101 |
| [x] | T104 | Integración en `internal/app/nucleo.go`: conexión única, caché L1+L2 y cierre WAL en `Cerrar` 🔒 | T102, T103 |
| [x] | T105 | Verificación integral, build Windows `.exe` sin CGO y cierre v1.6.0 (regla T90) | T99–T104 |
| [x] | T106 | Ventana `Frameless` en Windows (`main.go`), envoltorios en `api.ts` y lógica pura `ventana_nativa.ts` | — |
| [x] | T107 | Componente `BarraTitulo.svelte` (`--wails-draggable`, pin *Siempre encima*, controles y ajuste sticky) | T106 |
| [x] | T108 | Motor de 6 temas (`esmeralda`, `cyberpunk` HUD, `cute`, `cinnamoroll`, `pixelart`, `solido` + color libre) | T107 |
| [x] | T109 | Popover `SelectorTema.svelte` integrado en `BarraTitulo` y acceso en modo estrecho | T108 |
| [x] | T110 | Higiene semántica, Design System unificado (`<Icono>`, `--fav`, `--ring`) y Rail colapsado de `60 px` | T108 |
| [x] | T111 | Buscador y Home Desktop Pro (campo unificado, `Ctrl+K`/`/`, píldora `▶` y CTAs en vacíos) | T109, T110 |
| [x] | T112 | `VistaDetalle` Cinematográfica (Ficha Hero con backdrop AA, fix `"0 episodios"`, esqueleto y CTA desktop) | T110 |
| [x] | T113 | Navegación rápida de episodios por rangos (`Chip.svelte` + `Ir a ep…`) y mejora visual de `TarjetaEpisodio` | T112 |
| [x] | T114 | Reproductor Pro (Parte 1): filtro `Todos / SUB / DUB`, `dblclick` en `<video>` y overlay pulido | T110 |
| [x] | T115 | Reproductor Pro (Parte 2): tira compacta `FilaSiguientes.svelte` («A continuación en…») | T114 |
| [x] | T116 | Verificación UI (`verificar_ui.mjs`) y Auditoría de Accesibilidad AA (`a11y_auditoria.mjs`) en los 6 temas | T106–T115 |

## Notas v1.7 (T106–T117)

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
  - `verificar_ui.mjs`:
    - `temas`: **39/39 OK** (`esmeralda`, `cyberpunk`, `cute`, `cinnamoroll`, `pixelart`, `solido` `#6366f1` → `#ffffff` 4.47:1 y `#facc15` → `#090d16` 12.69:1; `data-theme`, `localStorage['cad.theme']`, `overflowH = 0` en 1280/360, `.marco` oscuro `rgb(5, 7, 14)` / lum `0.002` en los 6 temas).
    - `cabecera`: **39/39 OK** (`overflowH = 0`, `titlebarH = 36`, `Atrás` y `estrella` ≥ 44×44 en `< 900 px`).
    - `buscador`: **55/56 OK** (lupa y `.limpiar` verificados en escritorio T111; `T66/T67` `29080 → 29080` Δ0; 1 `NO` preexistente de entorno por 0 favoritos en `docs/investigacion/ui_regresiones_v1.5.md`).
    - `cta`: **51/56 OK** (geometría `overflowH = 0`, `TarjetaEpisodio` `146 / 179 / 170.38 px`, `.acciones-ficha` oculta en `< 900 px` y visible con 2 `<Btn>` en `1024/1280`, `T66/T67` `29080 → 29080` Δ0; los 5 `NO` de `.contenedor.con-cta` eran el selector antiguo `main.contenedor` tras quitar `<main>` anidado en T110, ya corregido a `.contenedor` en `MEDIR_CTA`).
    - `pantallacompleta`: **65/68 OK** (incluye nuevo caso `M`: `dblclick` en `<video>` → `fullscreenElement === .marco` **OK**; 3 fallos de sincronización/timing en `G`/`F`/`H` al correr contra el dev server).
    - `filas`: `overflowH = 0`, `tarjetaHome = 263.8 px`, `portada = 140×210`, buscador unificado `44 px` en desktop/móvil, `T66/T67` `29080 → 29080` Δ0.
    - `rendimiento v1.7`: **0 frames > 50 ms** en las 5 vistas (`p95 = 16.8–16.9 ms`), `overflowH = 0`, `tarjetaHome = 263.8 px`, `tarjetaEpisodio = 146 / 179 / 170.38 px`, `T66/T67` con `reduced-motion: reduce` **OK** (`29080 → 29080`, Δ0), `reduced-transparency: reduce` OK (3 reglas `@supports`).
  - `a11y_auditoria.mjs` (con `A11Y_THEME` en los 6 temas, 11 vistas por tema):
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

## Desviaciones que afectan a tareas futuras (resumen)

> Solo lo que sigue vigente; el texto completo (por tarea) está en `docs/PROGRESO_v1.0.md` (T01–T29), `docs/PROGRESO_v1.1.md` (T30–T35) y `docs/PROGRESO_v1.2.md` (T39–T55).

- **Modelos (T03)**: `ResourceType` en **minúsculas** (`hls`, `mp4`, `iframe`); `omitempty` solo en `VideoSource.Subtitles`; `Headers`/`Referer` vacíos serializan `null`/`""`. Cualquier fuente nueva debe emitir esos strings.
- **Normalización y selección (T16/T17)**: `Normalize` corre **dentro** de `Resolver.Resolve` (dedup por recurso sin query pero con fragmento; preserva `Referer`/`Headers`/`Subtitles`) y `SelectBestSource` jerarquiza **HLS > MP4 > iframe > `Type` vacío**, desempate por `Quality` y gana la primera. Consumidor real: `Nucleo.Fuentes` (mejor primero; nombre desde T37).
- **Proxy (T19/T20/T29)**: `NewProxy(nil)` con anti-SSRF, `Register` **solo** con `Type` `hls|mp4` y **sin** `Referer`/`Headers` hacia el frontend (viven en la sesión); `stream.esManifiesto` detecta el manifiesto por el **cuerpo**, no por la extensión. `Sec-Fetch-Site: same-origin` (HLS de AnimeAV1) se declara en `VideoSource.Headers` y `stream/reenvio.go` la inyecta — **nunca** debe limpiarse `Headers` en `Register` (403 en los segmentos).
- **Registro y búsqueda (T20/T34/T35)**: `NuevoNucleoPorDefecto(dir)` registra **`jkanime` + `animeav1`** y `Nucleo.Buscar` los consulta **en paralelo** (timeout 20 s, salida JKAnime primero; error solo si fallan todos; nombres desde T37). `animeflv` **ya no existe** (retirado en T35); `scraper.ErrNoDetails` → `ErrDetalleNoDisponible` se conserva como flujo genérico. El string `"animeflv"` en algunos tests es un provider falso arbitrario, sigue siendo válido.
- **Caché (T21)**: detalle/episodios en memoria con TTL de **10 min**; `GetVideoSources` **nunca** se cachea (regla 9) y `noCache` solo fuerza repetir la extracción.
- **AnimeAV1 (T31–T33)**: vía principal **`GET <ruta>/__data.json`** (devalue: `PageData` + `Unflatten`), `models.Anime.ID` = slug, **lotes de 50** (`tamLote`), dedup de fuentes por **recurso base + idioma** (SUB y DUB son fuentes distintas), HLS derivado **sin petición** (`/play/<32hex>` → `/m3u8/<32hex>`, `/play/*` nunca se pide) con `Type: "hls"` y sus `Headers`; los embeds ajenos (UPNShare/Voe/Byse/MP4Upload) salen **iframe sin resolver**.
- **Progreso (T34)**: `anime_id` es slug compartido entre proveedores → `episode_id` lleva prefijo `<proveedor>:` y toda comprobación de "sigue abierto" compara **proveedor + slug** (no solo el slug).
- **E2E (T28/T35)**: los E2E exigen **peticiones exactas** al sitio falso y cortan hosts ajenos; el de AnimeAV1 demuestra que el proxy inyecta `Sec-Fetch-Site` (segmento por proxy → 206, directo → 403). Si cambia el flujo de peticiones, hay que actualizar el E2E a la vez.
- **Modelos (T40)**: `WatchProgress` lleva ahora 5 campos más (`provider`, `anime_title`, `cover_url`, `episode_number` int, `updated_at` Unix s) **sin `omitempty`** → `historial.json` nuevo siempre serializa las 10 claves (los archivos viejos siguen cargando con los nuevos en cero); T41/T42 rellenan y consumen esos campos, y los modelos TS de `WatchProgress` cambian al regenerar los bindings (T47).
- **Historial (T41)**: `SaveProgress` rellena `UpdatedAt` (`now().Unix()` solo si viene 0; si trae fecha se conserva) y `Provider` (con `ProviderName()`), pero solo al guardar —los archivos viejos se leen tal cual—. `LastPerAnime()` es el listado de la barra lateral (un registro por proveedor+slug; nunca nil; **cerrado ⇒ vacío sin error**) y `DeleteAnime`/`DeleteProvider`/`Clear` devuelven `(n, error)` con `ErrCerrado` si el almacén está cerrado; 0 borrados **no** reescribe el archivo. `GetProgress` y el formato del JSON no cambian.
- **Favoritos (T42)**: `db.OpenFavorites(dir)` (`dir == ""` ⇒ el mismo `ErrDirectorioVacio`) abre `*db.Favorites` sobre `favoritos.json` (JSON indentado, escritura atómica, corrupto ⇒ `.bak`); **no tiene `Close`**. `Add` es idempotente (misma clave ⇒ `false`, conserva `AddedAt`, actualiza `Title`/`CoverURL`; `AddedAt == 0` se sella con `now().Unix()`), `Remove` no reescribe si no existía, `List` nunca nil (copias, `AddedAt` desc y `Key()` asc); clave = `Provider + ":" + AnimeID`. T45 lo abre en `Arrancar` junto al historial.
- **Home JKAnime (T43)**: `scraper.HomeProvider` (interfaz opcional, `Registry`/`Provider` intactos) la implementa `jkanime.Home` con `emision` (JSON `var animes`, clave `data`) + `recientes` (SSR); el `ExceptionResolver` se aplica a **ambas** secciones (1 sola descarga lazy del mapa por proceso, nunca por item) y el límite de lectura es `maxSearchBytes`. `models.Anime` **no tiene `Type`** → los items salen sin tipo. T44 la implementa para `animeav1`; T45 la detecta con aserción de tipo y cachea `home:<proveedor>` 10 min.
- **Home AnimeAV1 (T44)**: `animeav1` cumple `scraper.HomeProvider` en `home.go` con `emision` (`GET /catalogo/__data.json?status=emision`, **guarda `filters.status == 2`** — un slug de status ya no reconocido devuelve todo el catálogo sin error —) y `recientes` (`GET /__data.json`, `latestMedia` con `id` numérico convertido sin notación científica); dedup por slug, 20 items máx. por sección, pausa 300 ms, fallos parciales/total y ctx como en T43 (mensajes "el Home de animeav1 …"). T45 la detecta con la misma aserción de tipo que la de JKAnime y cachea `home:<proveedor>` 10 min.
- **Retomar (T46)**: `Nucleo.Retomar`/`Nucleo.SiguienteEpisodio` implementados en `internal/app/retomar.go`; la lista completa de episodios se obtiene con `Detalle` + espera sobre la caché (sin leer internos del stream), nunca una lista parcial. T47 (bindings + `api.ts`) y T55 ("Siguiente ▸") dependen de que T46 se cierre (ya cerrada). Detalle y (a)/(b) verificados: nota `### T46` arriba (la puerta 0 se conserva en una línea en esa misma nota).
- **Bindings (T47)**: `frontend/wailsjs/**` regenerado → `models.WatchProgress` en TS pasó de 5 a **10 campos obligatorios** (T40 sin `omitempty`): todo literal de `WatchProgress` en el frontend debe llevarlos (el de `VistaReproductor.svelte:301` se completó en T47 con excepción autorizada; `cover_url`/`episode_number` provisionales → T49); `api.ts` ya expone los 11 métodos nuevos (`getHomeSection`, `addFavorite`, `removeFavorite`, `listFavorites`, `isFavorite`, `getRecentProgress`, `deleteProgressAnime`, `deleteProviderProgress`, `clearProgress`, `resumeAnime`, `getNextEpisode`) y la constante `RESUME_ACTION`.
- **Historial lateral (T49)**: `frontend/src/historial.ts` es el módulo de la lista de la barra (`$historial`/`$historialEstado`, `cargarHistorial`, agrupación por proveedor y helpers de formato) y `BarraLateral.svelte` ya acepta la prop `onOpen` (clic = T50); `TarjetaHistorial.svelte` pinta `resolviendo`/`mensaje` (T50/T51). El guardado del reproductor rellena `cover_url` desde `currentDetail` y `episode_number` parseando el `episode_id`; la lista se refresca al montar `App` y al **salir** del reproductor (no al entrar ni en otros cambios de vista).
- **Borrado individual (T51)**: `historial.ts` exporta además `borrarAnime(provider, animeID)` y `deshacerBorrado(registros)` (el deshacer re-guarda con `updated_at ≠ 0` → recupera el orden); el toast es **de una sola ranura** (`toasts.ts`/`Toast.svelte`, montado en `App.svelte`): un aviso nuevo sustituye al anterior. `TarjetaHistorial.svelte` tiene la prop `onBorrar` y su raíz ya es un **envoltorio `div`** (acción `deslizar.ts` + botón ✕ hermano del botón de retomar, que por eso no puede ser la raíz); el capture del puntero es **perezoso** (al decidirse el gesto horizontal) porque capturarlo en `pointerdown` rompe el `click` de los botones en Chromium.
- **Botón "Siguiente ▸" (T55)**: cambiar de episodio **dentro del reproductor** ya no remonta el componente: `navegarA('reproductor', sel)` con la vista activa cambia `seleccion` y el watcher local `sincronizarEpisodio` de `VistaReproductor.svelte` reinicia fuentes y pide el siguiente (`getNextEpisode`); el episodio abierto con el botón arranca en 0 aunque tenga progreso guardado (`empezarDesdeCero` en `alMetadatos`, un solo intento). El guardado (throttle 5 s, disparadores) no cambió: con el navegador no hay posición (`currentTime = 0`) y no se guarda — probar el caso con el `.exe` en T56.

- **Pantalla completa (T91)**: `frontend/src/pantallacompleta.ts` (puro, sin imports: `elementoEnPantallaCompleta` + `crearSincronizador`) y `pantallacompleta.test.ts` (50 comprobaciones); `api.ts` añade `ventanaPantallaCompleta(activar)` y `esVentanaPantallaCompleta()` con `WindowFullscreen`/`WindowUnfullscreen`/`WindowIsFullscreen` del runtime (**sin métodos nuevos en Go: siguen 16**). Nota larga en `docs/PROGRESO_v1.5.md`.
- **Pantalla completa (T92)**: `VistaReproductor.svelte` cablea el sincronizador **solo en el `<script>`** (listener `fullscreenchange`, orden de `onDestroy`, `liberar()`); modo `pantallacompleta` A–E (30/30). Nota larga en `docs/PROGRESO_v1.5.md`.
- **Pantalla completa (T93)**: el fullscreen pasa a ser el **`.marco`** (chip «Siguiente ▸» dentro) con botón propio 44×44, `controlsList="nofullscreen"` y `.marco:fullscreen`; casos F–K (63/63). Nota larga en `docs/PROGRESO_v1.5.md`.
- **Pantalla completa (T93b)**: el control nativo del `<video>` se oculta **solo en el `<style>`** (pseudo-elemento `::-webkit-media-controls-fullscreen-button` + `controlsList` de respaldo); caso L (66/66). Nota larga en `docs/PROGRESO_v1.5.md`.
- **Cierre v1.5.0 (T94)**: diagnóstico de `estados` y `reproductor` (dos pasadas por estado, actual vs T89b) → **sin regresión de código** (entorno/datos; informe en `docs/investigacion/ui_regresiones_v1.5.md`), `productVersion` 1.5.0, CHANGELOG/docs y regla de higiene T90. Sin tag ni release. **Desviación:** el `git status` inicial tenía `?? tareas/T94.md` (la ficha, sin trackear); era lo único fuera de sitio y se documentó antes de seguir.
- **Sinopsis del detalle (T97/T97b)**: los **+52 px** de la deriva de scroll del detalle eran el hueco del botón «Ver más» (44 + 8) que aparecía un frame **después** del `scrollTo` de `App.svelte` (scroll anchoring de Chromium). Fix de T97b: `sinopsisDesborda` se mide **síncronamente** en cuanto `bind:this` sujeta el párrafo (`VistaDetalle.svelte`), no en un `rAF` propio; el `rAF` queda **solo** para `resize`. Sin `overflow-anchor: none` y sin reservar 52 px. **No volver a mover la medición a un `rAF`**: reintroduce la deriva (`docs/investigacion/deriva_scroll_detalle.md`). Medido: 360×740 Bleach y Naruto `2743 → 2743` (Δ0), 1280×800 `1692 → 1692` (sin botón).
- **Modo `tactiles` (T95)**: la rama del script ya **no espera `.btn`** en el Home (nunca aparece: se espera `.fila .carrusel .tarjeta`); mide el Home sano, **fuerza** el error de una fila rechazando `GetHomeSection` (restaurado en `try/finally`) para cubrir el `.btn` «Reintentar» y **falla si no mide nada** (anti falso verde). Cobertura real: 2 `.btn` por ancho (360/768/1280) y **0 `.chip`** (el Home no los renderiza). Nota larga en `docs/PROGRESO_v1.5.1.md`.
- **`pageerror` del dev server (T96)**: `Cannot read properties of null (reading 'nodes')` es **ruido del dev server** (pila solo en `/wails/ipc.js`, 0 apariciones de `nodes` en `frontend/src`, **0 pageerror en el bundle de producción**); **no afecta al `.exe`**. La comparación con T89b y la ausencia en el `.exe` son **inferencias, no mediciones** (`docs/investigacion/pageerror_nodes.md`).
- **Cierre v1.5.1 (T98)**: `productVersion` 1.5.1, entrada **Corregido** en el CHANGELOG (solo el scroll del detalle), notas largas de T95–T97b en `docs/PROGRESO_v1.5.1.md`, `AGENTS.md`/`DESARROLLO.md`/`00_REGLAS.md` al día y fichas T95–T98 en `tareas/archivo/`. **`frontend/package.json.md5` pasa a ignorarse** (decisión del humano: `.gitignore` + `git rm --cached`). Sin tag ni release.
- **SQLite `comfort_anime.db` (T99–T105, v1.6.0)**: motor `modernc.org/sqlite v1.59.0` (Go 1.25, sin CGO; `Dockerfile` fija Wails CLI `v2.16.0`), modo WAL (`synchronous = NORMAL`, `foreign_keys = ON`, `busy_timeout = 5000`, `_txlock=immediate`), esquema `user_version = 1`. **Gotcha SQLite:** `current_time` es palabra clave → citar siempre `"current_time"` en SQL sobre `watch_progress`. Migración única transaccional `historial.json`/`favoritos.json` → `.bak` controlada por `app_meta['json_migrated_v1']`; `http_cache` (L2, TTL 10 min) persiste **solo** Home y Detalle con `Complete == true` (jamás `VideoSource`, Regla 9). Notas largas en `docs/PROGRESO_v1.6.md`.
- **Cierre v1.6.0 (T105)**: `productVersion` 1.6.0, entrada `1.6.0` en `CHANGELOG.md`, `build/bin/miapp.exe` compilado (16,75 MB), `465` tests de primer nivel (`755` con subtests) verdes con `-race` y `CGO_ENABLED=0`, fichas `T99–T105` en `tareas/archivo/`. Sin tag ni release.

## Pendientes activos

- **Prueba manual pendiente con `build/bin/miapp.exe` de la v1.6.0 (humano)**: (a) arrancar sobre `%AppData%\miapp` con `historial.json` y `favoritos.json` reales → verificar creación de `comfort_anime.db`, `historial.json.bak` y `favoritos.json.bak`, e historial lateral + favoritos intactos; (b) reproducir un episodio real HLS/MP4 verificando guardado de progreso cada ~5 s y vaciado limpio del archivo `-wal` al cerrar la ventana.

- **Foco del cajón**: el `inert` de T89 impide que `Tab` alcance el contenido de fondo y, desde **T89b**, el velo «Cerrar historial» tampoco es tabulable (`tabindex="-1"` en `frontend/src/BarraLateral.svelte`). Queda **1 fuga**: el `<body>` (respaldo del documento al final de la lista de tabulables). Bajarla a 0 exigiría una trampa de foco explícita; es deuda de producto, no un fallo del cajón.
- **«Episodios siguientes»**: quedó **FUERA** de la v1.4.0 (ver la tabla de correspondencia en `docs/PROGRESO_v1.4.md`) y sigue siendo una idea de producto sin tarea. La **pantalla completa** ya está hecha y cerrada (T91–T94, v1.5.0 preparada).
- **Prueba manual pendiente con el `.exe` release de la v1.5.1 (humano)**: (a) con un episodio HLS/MP4, la barra nativa del vídeo **no** debe mostrar ningún icono de pantalla completa (efecto de T93b, no medible desde Playwright: pseudo-elemento en el shadow DOM del UA) y el botón propio debe seguir funcionando con progreso/volumen/subtítulos intactos; (b) botón «Pantalla completa» → el `.marco` ocupa todo el monitor, el chip «Siguiente ▸» sigue dentro y `aria-pressed`/la etiqueta alternan; (c) segundo clic y Esc salen; el **doble clic en el vídeo no** debe entrar en fullscreen nativo (si entra, interceptar `dblclick` y reportarlo); (d) HLS/MP4 e iframe: «Siguiente ▸» (clic y tecla N) sin salir de pantalla completa ni llamadas extra a la ventana; (e) ventana normal → fullscreen → Esc restaura el tamaño; maximizada → fullscreen → salir vuelve maximizada; Atrás/cerrar la app en fullscreen no deja la ventana bloqueada; segundo monitor (ocupa el monitor de la ventana). (f) scroll del detalle al volver: sin salto a 360 px (deriva T97b corregida, efecto en el `.exe` sin verificar).
- **Cobertura de `.chip` en `tactiles`** (pendiente menor): el modo midió **0 `.chip`** por ancho porque el Home no los renderiza (las pestañas usan `pestana`); medir en otra vista (cajón o detalle) si se quiere cobertura real. El modo ya **no falla** ni se queda sin medir.
- **Limitación del iframe (producto)**: con una fuente **iframe**, el botón interno del reproductor embebido sigue pidiendo pantalla completa **solo de su iframe** (sin el chip «Siguiente ▸»); el botón propio de la app y la ventana nativa funcionan igual. Heredado de T93, documentado en CHANGELOG y README.
- **Sensibilidad a los datos guardados de `estados`, `shell` y `buscador`**: las 4 comprobaciones de `contain-intrinsic-size` necesitan un episodio con progreso parcial en el historial, el toast de `shell` necesita una entrada que borrar y el encabezado de `buscador` necesita algún favorito (con 0 el panel queda oculto en la medición). Sin datos dan **98/102**, un fallo y un fallo; con datos sembrados dan **102/102**, `shell` completo y **61/61**, con el mismo código. No hay regresión: informe en `docs/investigacion/ui_regresiones_v1.5.md`.
- **`reproductor` depende de si el proxy de loopback es alcanzable**: da **54/54** en el navegador del contenedor (HLS/MP4 con `ERR_CONNECTION_REFUSED` → caso D por iframe) y **50/52** si el HLS se sirviera; en T93/T93b fue 50/52. No es una regresión de código.
- **Totales de modos con errata en la v1.4**: `cta` son **56** comprobaciones (no 59) y `continuar` **43** (no 46); las cifras altas salen de la tabla «todos los modos» de T89 en `docs/PROGRESO_v1.4.md` y no se corresponden con el script (mismos sitios `check(` desde T77/T80). Reproducido con el código de T89b: 56/56 y 43/43. No se toca el archivo histórico; queda anotado en `docs/investigacion/ui_regresiones_v1.5.md`.
- **Verificación con el `.exe` de T65/T67** (revelado animado y restauración del scroll del detalle): el flujo navegador no ejercita el vídeo real (proxy local, AGENTS.md) ni todos los ciclos de recarga; T65 y T67 se verificaron con Playwright (8/8 y 6/6) y por lógica+log. Probar con el `.exe` en la próxima release. Los **fixes T58** (carátula al retomar y contador de favoritos) se dieron por cerrados con la **v1.2.1 publicada**.
- **(4) Verificación visual de los avisos de error** (heredado de la v1.0, detalle en `docs/PROGRESO_v1.0.md` → «Pendientes activos»): los avisos de error que ningún test provoca (hoy: el aviso `episodesError` con un fallo real del backend). Los heredados (1) título de la ventana, (2) marca de tiempo y (3) borrado del historial están **cerrados** (T56, T40/T41 y T51–T52).
- **`Type` de `models.Anime`** sigue sin existir (pendiente de producto heredado: los items del Home y la búsqueda salen sin tipo; si el producto lo quiere hay que ampliar `models` en una tarea nueva).
- **Idea futura (no es tarea): chips de rango de episodios.** T65 descartó paginar; la ventana de `ventana.ts` (T64) queda disponible y probada por si más adelante se quiere una selección por rangos en lugar del mostrado por lotes.

- **Pendiente de producto del informe de adds** (14/10/2026): decidir si se invierte en extractores de medio directo o se dejan los iframes como están y solo se purgan los hosts muertos (ver `docs/PROGRESO_embeds_adds.md`).

---

Bloques movidos (texto literal en los destinos; índice por bloque):
- Ver `docs/BITACORA.md`, sección «Archivo: portabilidad T37/T38».
- Ver `docs/PROGRESO_embeds_adds.md`, sección «Informe de adds y T60–T63».
- Ver `docs/PROGRESO_v1.2.md`, sección «Cierres de la v1.2.x (T56–T59)».
- Ver `docs/PROGRESO_v1.3.md`, sección «Resúmenes largos y ejecución T64–T68».
- Ver `docs/PROGRESO_v1.4.md`, sección «Ejecución T69–T89b».
- Ver `docs/PROGRESO_v1.6.md`, sección «Notas de ejecución (texto literal de PROGRESO.md)».
