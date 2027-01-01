    # PROGRESO — Comfort Anime Desktop (T01–T118e hechas)

> Este archivo es la **memoria entre sesiones**. Cada sesión lo lee al inicio y lo actualiza al final.
> Reglas y layout: `tareas/00_REGLAS.md`. Detalle de cada tarea: `tareas/Txx.md`.
> Firmas reales por paquete: `docs/firmas/<paquete>.md` · Bitácora, desviaciones históricas y pendientes cerrados: `docs/BITACORA.md`.
> **Si una firma de `docs/firmas` no coincide con el código, manda el código (`go doc`).**
> **Archivos históricos**: `docs/PROGRESO_v1.0.md` … `docs/PROGRESO_v1.5.md`, `docs/PROGRESO_v1.5.1.md`, `docs/PROGRESO_v1.6.md`, `docs/PROGRESO_v1.7.md`, `docs/PROGRESO_v1.8.md` (uno por versión) y `docs/PROGRESO_embeds_adds.md` (informe de adds y T60–T63). Aquí solo queda lo vigente. **Estado del producto: v1.8.0 preparada** (T1–T118e, **sin tag ni release**); la última publicada es la **v1.4.0** (tag `v1.4.0`, `main`). Siguiente trabajo sin ficha: ver "Pendientes activos".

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
| [x] | T117 | Build Windows `miapp.exe` (`Frameless`), documentación y cierre v1.7.0 (regla T90) | T116 |
| [x] | T118a | Diagnóstico de solo lectura para acoplar `origin/main` sobre `feature/tipo-historial` (`docs/investigacion/integracion_main.md`) | — |
| [x] | T118b | Rama `integracion/v1.8.0` y merge verde de `origin/main` (SQLite + temas + serie Historial) | T118a |
| [x] | T118c | Descartados en SQLite (esquema v1→v2), apertura única en `Nucleo` y bindings regenerados | T118b |
| [x] | T118d | Reconciliar scripts UI (`verificar_ui.mjs` 22 modos, `a11y_auditoria.mjs` multi-tema + Historial) y verificar | T118c |
| [x] | T118e | Arreglos menores (`SelectorFuente` 44 px, filtro ocultos en `tactiles`), docs y cierre v1.8.0 (regla T90) | T118d |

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
- **v1.7.0 — Ventana `Frameless`, 6 temas y UX/UI desktop (T106–T117)**: `app.go`, `internal/`, `frontend/wailsjs/` y `Dockerfile` **intactos** respecto a `a7648eb`; el único `.go` modificado es `main.go` (`Frameless: true`, `DisableFramelessWindowDecorations: false`). `verificar_ui.mjs` tiene **21 modos** (`temas` añadido; `pantallacompleta` suma el caso `M` para `dblclick` en `<video>` → `.marco`); `verificar_ui.mjs` y `a11y_auditoria.mjs` aceptan `CHROME_PATH` opcional y `a11y_auditoria.mjs` acepta `A11Y_THEME`. Notas conocidas de T116 (no regresiones): `solido` con color por defecto `#6366f1` vs `#ffffff` da `4.47:1` (ya documentado en T108); `pantallacompleta` tuvo 3 fallos de timing (`G`/`F`/`H`) en el dev server mientras `M` pasó; `buscador` mantiene la sensibilidad preexistente con 0 favoritos. `build/bin/miapp.exe` compilado (**16,80 MB** / `17,618,432` bytes), `284/284` comprobaciones TS, `svelte-check` 0/0, 12/12 paquetes Go con `-race`, fichas `T106–T117` en `tareas/archivo/`. Notas largas en `docs/PROGRESO_v1.7.md`. Sin tag ni release.
- **Integración `origin/main` (T118b, commit `63686f8`)**: merge de `origin/main` en `integracion/v1.8.0` (desde `feature/tipo-historial`) resuelto con los 30 conflictos esperados por `docs/investigacion/integracion_main.md`.
  - Go: `internal/db/db.go` (base SQLite de `main`), `DeleteEpisode` añadido en `internal/db/repository_progress.go` con SQL `CASE eff_provider`, `internal/app/nucleo.go` conserva `cacheSQL` + `descartados` (`OpenDescartados` JSON hasta T118c), `internal/db/db_test.go` (`TestDeleteEpisodeInexistenteDevuelveCeroSinReescribir` quitó `nombreArchivo` heredado de JSON) e `internal/app/continuar_test.go` (`updated_at_cero_nunca_reaparece` ahora escribe `historial.json` antes del primer `Arrancar()` para ejercitar `importarJSONLegado`).
  - Frontend: `Chip.svelte` restaurado desde `origin/main`; `App.svelte` (BarraTitulo + `inicializarTema` + `--titlebar-offset` sin cajón), `BarraLateral.svelte` (rail 60 px + solo escritorio + `descartarContinuar`), `VistaInicio.svelte` (3 pestañas + tokens de `main`), `TarjetaAnime.svelte` (`.portada`/`.play-hover` + `<Insignia>` `.tipo`), `TarjetaHistorial.svelte` (tokens/`<Icono>` + sin `:global(.cajon)`), `GridFavoritos.svelte` (CTA + `type: ''`) y `api.ts` (20 métodos Go + 7 envoltorios de ventana nativa).
  - Scripts UI: `verificar_ui.mjs` y `a11y_auditoria.mjs` quedaron **como en `origin/main`** (pendiente reconciliar modo `historial`, adaptaciones T107b y `LAUNCH_OPTS` en T118e). `docs/investigacion/ui/verif_t107/**` (4 JSON) borrados.
  - Docs/config: base `origin/main`, `wails.json` = `1.8.0`, fichas locales `T99–T108`, `T101b`, `T103a`, `T103b`, `T107a`, `T107b` movidas a `L*` en `tareas/archivo/`, `docs/PROGRESO_v1.6.md` local movido a `docs/PROGRESO_v1.8.md`.
  - Compuerta verde: `gofmt -l .` vacío (18 `.go` normalizados de CRLF a LF), `go vet ./...` y `-tags integration` limpios, `CGO_ENABLED=0 go build ./...` OK, `go test -race -count=1 ./...` OK (**496** `--- PASS`, 0 FAIL), `npm run check` 0/0, `npm run build` OK, 7 tests `.ts` OK (**343** comprobaciones). Sin push.
- **Descartados en SQLite v2 y bindings (T118c)**: `internal/db/migrations.go` sube `EsquemaActual = 2` (`continuar_descartados` + `idx_continuar_descartados_dismissed_at`, migración v0→v1→v2 y v1→v2 transaccional); `internal/db/repository_descartados.go` (nuevo) porta `Descartados` a SQLite (`(*DB).Descartados()` vista compartida con `Close` no-op + `OpenDescartados` propietario, `ErrCerrado` tras `Close`, lotes en una transacción); `internal/db/descartados.go` conserva solo tipos y helpers puros (`DescartadoRegistro`, `ClaveAnime`, `claveDescartado`, `clavesValidas`); `internal/app/nucleo.go` usa una única apertura `db.Open` (`n.descartados = almacen.Descartados()`). `importer.go` intacto (no se migra `continuar_descartados.json`). `wails generate module` ejecutado sin diff en `frontend/wailsjs/**`. Tests nuevos top-level (+4, 496 → **500** `--- PASS`, 0 FAIL): `TestMigracionV1AV2ConservaDatos` (`migrations_test.go`, +2 subtests de constraints), `TestDescartadosCerradoDevuelveErrCerrado` y `TestDBDescartadosComparteConexionYCloseEsNoOp` (`descartados_test.go`, lotes verificados con rollback por trigger SQLite), `TestDeleteEpisodeProveedorVacioDesdeEpisodeID` (`db_test.go`). `npm run check` 0/0, `npm run build` OK, 7 tests `.ts` OK (**343** comprobaciones). Sin commit ni push.
- **Scripts de UI y verificación integrada (T118d)**: `verificar_ui.mjs` (CRLF, **22 modos**: `capturar` + 21 ramas con `historial` y `temas`, `LAUNCH_OPTS` en todos los `chromium.launch`, `reproductor` `main.contenedor` → `.contenedor`, `tactiles` vuelve a medir `.chip` en `VistaDetalle`) y `a11y_auditoria.mjs` (CRLF, `A11Y_THEME`/`CHROME_PATH` + flujo Historial sin cajón) reconciliados vía `git merge-file` desde `origin/main` + `feature/tipo-historial`; `node --check` OK en ambos. Verificación en `:34115` (`CHROME_PATH` = `chromium-1248`, tema por defecto `esmeralda` salvo `temas` y `a11y_auditoria` que cubren los 6):
  - **Verdes (10/14)**: `shell` 23/23 (ref. 20), `cabecera` 39/39, `buscador` 61/61 (ref. 56), `continuar` 43/43, `cta` 57/57, `orden` 89/89, `favoritos` 60/60, `historial` 75/75 (ref. 75), `temas` 39/39, `siguiente` 59/59.
  - **Con NO (4/14)**: `tactiles` (`.chip` 8/8 `40 px` OK en 360/768/1280; 4 NO por botones `0×0` ocultos de `.acciones-ficha` en 360/768 — `MEDIR_TACTILES` no filtra `offsetParent !== null`, artefacto de script); `estados` 98/102 (`360`/`1280`: `T65 revelado activo = 0`, `1280: cabecera 32` → `34`, `0 literales de color en *.svelte` → `SelectorTema`/`TarjetaEpisodio`/`VistaDetalle`/`VistaReproductor`: 3 hex + 6 rgb heredados de `origin/main`); `pantallacompleta` 65/68 (caso `M` OK; mismos 3 timings `F`/`F`/`H` conocidos de T116); `reproductor` 43/54 (filtros `Todos`/`SUB`/`DUB` a **40 px** vs 44 px exigido — hallazgo real de UI de T114; otros 10 NO de extras/iframe/cambio de chip dependientes del entorno dev sin proxy de vídeo).
  - **`a11y_auditoria.mjs` (6/6 temas, 12 vistas c/u, salida 0)**: `esmeralda`, `cyberpunk`, `cinnamoroll`, `pixelart` **0/0/0/0** (contraste/sinNombre/saltosH/focoSinAnillo); `cute` **6** `focoSinAnillo` (falso positivo de regex en `input` «Buscar anime»: anillo `rgba(219, 39, 119, 0.992)` sí presente en `pista`); `solido` **14** `fallosContraste`, todos el conocido **4.47:1** `#6366f1`/`#ffffff` (T108/T116). Historial OK en los 6 temas (`panelActivo`, `escapeMantienePanel`, `confirmacionVisible`, `focoEnCancelar`). Sin commit ni push.
- **Cierre v1.8.0 (T118e)**: `SelectorFuente.svelte` sube los chips `Todos / SUB / DUB` a `min-height: var(--tap)` (44 px) → `reproductor` **45/54 OK** (9 NO restantes de extras/iframe sin proxy en dev); `verificar_ui.mjs` (`MEDIR_TACTILES`) excluye ocultos (`display:none`/`visibility:hidden`/`offsetParent === null` salvo `fixed`/`0×0`) con anti falso verde para `.btn` y `.chip` → `tactiles` **0 NO** (`btn=4 chip=8` en 360/768/1280); `temas` **39/39 OK**. `CHANGELOG.md` (`## 1.8.0`), `AGENTS.md`, `docs/DESARROLLO.md`, `tareas/00_REGLAS.md`, `docs/PROGRESO_v1.8.md` y fichas `T118b–T118e` archivadas. Compuerta verde: `gofmt -l .` vacío, `go vet ./...` y `-tags integration`, `CGO_ENABLED=0 go build ./...`, `go test -race -count=1 ./...` (12/12 paquetes), `npm run check` 0/0, `npm run build` OK, 7 tests `.ts` (**343** comprobaciones), `wails build -platform windows/amd64` OK (`build/bin/miapp.exe`, 17,672,704 bytes). Sin commit, tag ni push.

## Pendientes activos

- **Pendientes conocidos de v1.8.0 (T118d/T118e)**:
  - `detalle_jkanime` con título vacío (externo, detectado en L107b).
  - Tope `maxItemsRecientes = 32` en Home de JKAnime (la tarjeta 33 `Special` del fixture no llega al Home).
  - 9 literales de color fuera de tokens en `*.svelte` (`SelectorTema`, `TarjetaEpisodio`, `VistaDetalle`, `VistaReproductor`: 3 hex + 6 rgb).
  - Tema `solido` con color por defecto `#6366f1` vs `#ffffff` da **4.47:1** (14 fallos en `a11y_auditoria.mjs`, conocido desde T108/T116).
  - Regex de anillo de foco en `a11y_auditoria.mjs` marca 6 falsos positivos en `cute` (`input` «Buscar anime» sí tiene anillo `rgba(219, 39, 119, 0.992)`).
  - Prueba manual con `build/bin/miapp.exe` (v1.8.0): validar migración/esquema SQLite v2 (`continuar_descartados`), pestaña «Historial» en móvil/escritorio, descarte con «Deshacer», filtros `Todos / SUB / DUB` táctiles, temas + `Frameless` y pantalla completa en vídeo real HLS/MP4.

- **Checklist manual en Windows 11 con `build/bin/miapp.exe` (v1.7.0, humano)**: (a) controles de `BarraTitulo` (`Frameless`), arrastre desde la barra, doble clic para maximizar/restaurar, Aero Snap (`Win + ←/→`), redimensionado en bordes con límite `360×560`, esquinas redondeadas nativas, botón *Siempre encima* (pin) y cierre limpio; (b) cambio en vivo entre los 6 temas (`esmeralda`, `cyberpunk`, `cute`, `cinnamoroll`, `pixelart`, `solido` con color libre), verificando sincronización de marco claro/oscuro en Windows, `.marco` oscuro (`#05070e`) y texto legible en `.cargando-overlay` en los temas claros, además de persistencia tras cerrar/reabrir; (c) pantalla completa en vídeo HLS/MP4 (botón propio y `dblclick` sobre `<video>` → `.marco`), ocultación de `BarraTitulo`, chip «Siguiente ▸» visible y salida limpia con `Esc`.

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
- Ver `docs/PROGRESO_v1.7.md`, sección «Notas de ejecución (texto literal de PROGRESO.md)».
