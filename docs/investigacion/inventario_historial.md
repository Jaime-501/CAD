# Inventario de solo lectura — «Continuar viendo» / «Historial» (T103a)

Informe compacto de firmas y flujos actuales. SOLO LECTURA: no se modifica código de producto ni tests. Cada dato lleva `archivo:línea`; lo no verificado se marca **(inferencia)**. Las firmas se copian del código (`go doc` / lectura), no de `docs/firmas`. Las cifras se contrastaron con `grep -c` / `grep -n` y se indica el comando.

**Comando de conteo usado:** `grep -n "^func (a \*App)" app.go` → 16 métodos expuestos a Wails (líneas 110–225); `grep -n "^func (n \*Nucleo)" internal/app/nucleo.go internal/app/retomar.go` → métodos del núcleo; `grep -rn "<Chip" frontend/src --include=*.svelte` → 0 (Chip sin usar).

---

## 1. Go — `internal/db`: historial y favoritos

### Historial (`internal/db/db.go`)

| Firma | Línea | Nota |
|---|---:|---|
| `var ErrCerrado = errors.New(...)` | 57 | Devuelto tras `Close`. |
| `var ErrDirectorioVacio = errors.New(...)` | 62 | `dir == ""`. |
| `func Open(dir string) (*DB, error)` | 104 | Crea el dir si falta; archivo inexistente/vacío → sin registros; JSON ilegible → `.bak` y vacío sin error. |
| `func (d *DB) SaveProgress(progress models.WatchProgress) error` | 141 | Calcula `IsWatched` aquí (umbral 0.90); sella `UpdatedAt` si ==0 y rellena `Provider` si vacío; guarda atómico (temporal + rename) bajo mutex; si igual al guardado no reescribe. |
| `func (d *DB) GetProgress(animeID string) ([]models.WatchProgress, error)` | 171 | `animeID == ""` → historial entero; orden de primera guardada; copia. |
| `func (d *DB) LastPerAnime() []models.WatchProgress` | 199 | Último registro por (proveedor, slug) —el que pinta la barra lateral—; nunca nil; cerrado → vacío sin error. |
| `func (d *DB) DeleteAnime(provider, animeID string) (int, error)` | 236 | Borra todos los episodios de un anime de un proveedor; devuelve nº borrados; 0 sin error. |
| `func (d *DB) DeleteProvider(provider string) (int, error)` | 245 | Borra todos los registros de un proveedor. |
| `func (d *DB) Clear() (int, error)` | 253 | Vacía el historial entero; devuelve nº borrados. |
| `func (d *DB) Close() error` | 261 | Idempotente; después las llamadas dan `ErrCerrado`. |

### Favoritos (`internal/db/favoritos.go`)

| Firma | Línea | Nota |
|---|---:|---|
| `func OpenFavorites(dir string) (*Favorites, error)` | 44 | `dir == ""` → `ErrDirectorioVacio`; no tiene `Close` (cada `Add`/`Remove` ya escribió). |
| `func (f *Favorites) Add(fav models.Favorite) (bool, error)` | 75 | Idempotente, nunca toggle; clave `Provider + ":" + AnimeID`; `AddedAt == 0` se sella; existente conserva fecha y actualiza título/portada. |
| `func (f *Favorites) Remove(provider, animeID string) (bool, error)` | 107 | `(true, nil)` si existía; `(false, nil)` si no —no reescribe el archivo—. |
| `func (f *Favorites) Has(provider, animeID string) bool` | 125 | Presencia por proveedor + slug. |
| `func (f *Favorites) List() []models.Favorite` | 136 | Nunca nil; copias; `AddedAt` desc, `Key()` asc. |

### Formato en disco y registros antiguos
- Historial: `historial.json`, JSON **no indentado** (marshal simple), escritura atómica (temporal en mismo dir + `Sync` + `rename`), `.bak` si está corrupto (`db.go:352`, `db.go:367`).
- Favoritos: `favoritos.json`, JSON **indentado** (`MarshalIndent` 2 espacios), misma atómica, `.bak` (`favoritos.go:217`).
- **Registros antiguos (`updated_at` 0):** al cargar (`db.go:288`) se re-aplica `normalizar` (recalcula `IsWatched`), pero los campos nuevos traídos en cero se conservan en cero (no se rellenan `provider`/`updated_at` al cargar —solo al guardar, `db.go:152-157`). Un archivo viejo carga con las 10 claves en cero para las nuevas.

---

## 2. Go — `internal/app`: métodos del núcleo (historial, retomar, favoritos)

### `nucleo.go` (exportados relacionados)

| Firma | Línea | Nota |
|---|---:|---|
| `func (n *Nucleo) GuardarProgreso(progress models.WatchProgress) error` | 506 | Delega en `db.DB.SaveProgress`; `nil` almacén → `ErrHistorialNoDisponible`. |
| `func (n *Nucleo) VerProgreso(animeID string) ([]models.WatchProgress, error)` | 516 | Delega en `db.DB.GetProgress`. |
| `func (n *Nucleo) HistorialReciente() ([]models.WatchProgress, error)` | 530 | `LastPerAnime`; cerrado → vacío sin error (no se traduce en error). |
| `func (n *Nucleo) BorrarHistorialAnime(proveedor, animeID string) (int, error)` | 543 | Valida no vacíos antes de tocar `db`. |
| `func (n *Nucleo) BorrarHistorialProveedor(proveedor string) (int, error)` | 559 | Papelera del encabezado de la barra lateral. |
| `func (n *Nucleo) BorrarHistorialTodo() (int, error)` | 573 | Vacía todo; el frontend pide doble confirmación. |
| `func (n *Nucleo) AgregarFavorito(f models.Favorite) error` | 652 | Valida proveedor+anime no vacíos y proveedor registrado; `ErrFavoritosNoDisponible` si almacén nil. |
| `func (n *Nucleo) QuitarFavorito(proveedor, animeID string) error` | 671 | No falla si no existía. |
| `func (n *Nucleo) ListarFavoritos() ([]models.Favorite, error)` | 682 | Copias, orden `AddedAt` desc. |
| `func (n *Nucleo) EsFavorito(proveedor, animeID string) (bool, error)` | 693 | Sin almacén → error. |

Clave proveedor+slug: sale de `WatchProgress.ProviderName()` (que cubre registros antiguos sin el campo `provider`) + `WatchProgress.AnimeID` (slug compartido entre proveedores, `db.go:74`).

### `retomar.go`

| Firma | Línea | Nota |
|---|---:|---|
| `func (n *Nucleo) Retomar(ctx, provider, animeID) (models.ResumeInfo, error)` | 61 | Busca el registro en `LastPerAnime` por (proveedor, anime); si no visto o película → resuelve sin pedir detalle; si no, `episodiosCompletos` + `decidirRetomar`. |
| `func (n *Nucleo) SiguienteEpisodio(ctx, provider, animeID, episodeID) (models.NextEpisode, error)` | 106 | Película → `Found:false`; si no, lista completa + `siguienteDe`. |
| `func (n *Nucleo) episodiosCompletos(...) (AnimeDetail, []Episode, error)` | 146 | Llama a `Detalle` y espera a que la caché quede `Complete` (máx. 60 s, 50 ms de cadencia); nunca devuelve lista parcial. |
| `func decidirRetomar(...) ResumeInfo` | 194 | Pura: aplica tabla de acciones v1.2. El número actual sale de `ParseEpisodeID` del `EpisodeID` del registro, **nunca** de `EpisodeNumber`. |
| `func siguienteDe(episodes, actual) (Episode, bool)` | 229 | Menor número estrictamente mayor, tolera huecos, ignora películas. |
| `func estaEnEmision(status) bool` | 249 | Solo `true` si normalizado == `"en emision"`. |

¿`Retomar`/`ResumeAnime` actualizan `updated_at`? **No** en el núcleo: el sello lo pone `db.SaveProgress` solo cuando se guarda progreso (`db.go:152`). `Retomar` solo lee (`LastPerAnime`) y no escribe. **(verificado en código)**.

---

## 3. Go — `app.go`: métodos Wails de historial/progreso/retomar/favoritos

Total expuestos a Wails: **16** (`grep -n "^func (a \*App)" app.go` → 19 líneas pero 3 son `startup`/`shutdown`/`contexto`, que no son API de negocio; los 16 de negocio son los de abajo).

| Firma | Línea | Grupo |
|---|---:|---|
| `func (a *App) SaveProgress(progress models.WatchProgress) error` | 142 | Progreso |
| `func (a *App) GetProgress(animeID string) ([]models.WatchProgress, error)` | 149 | Progreso |
| `func (a *App) GetRecentProgress() ([]models.WatchProgress, error)` | 189 | Historial reciente |
| `func (a *App) DeleteProgressAnime(provider, animeID string) (int, error)` | 213 | Historial |
| `func (a *App) DeleteProviderProgress(provider string) (int, error)` | 219 | Historial |
| `func (a *App) ClearProgress() (int, error)` | 225 | Historial |
| `func (a *App) ResumeAnime(provider, animeID string) (models.ResumeInfo, error)` | 198 | Retomar |
| `func (a *App) GetNextEpisode(provider, animeID, episodeID string) (models.NextEpisode, error)` | 207 | Retomar |
| `func (a *App) AddFavorite(f models.Favorite) error` | 165 | Favoritos |
| `func (a *App) RemoveFavorite(provider, animeID string) error` | 171 | Favoritos |
| `func (a *App) ListFavorites() ([]models.Favorite, error)` | 177 | Favoritos |
| `func (a *App) IsFavorite(provider, animeID string) (bool, error)` | 183 | Favoritos |

De estos 16, **12** son de historial/progreso/retomar/favoritos; los 4 restantes son `SearchAnime`, `GetAnimeDetails`, `GetVideoSources`, `GetHomeSection`. Todos con retorno `(valor, error)` y delegación 1:1 en `internal/app` (`app.go:142-227`).

---

## 4. Frontend — flujo de datos (historial, progreso, retomar, favoritos)

### `frontend/src/historial.ts` (store de la barra lateral)

| Export | Línea | Firma / rol |
|---|---:|---|
| `historial` (store) | 20 | `Writable<models.WatchProgress[]>`, lista de `LastPerAnime`. |
| `historialEstado` (store) | 21 | `'idle' \| 'loading' \| 'ready' \| 'error'`. |
| `cargarHistorial()` | 28 | Llama `getRecentProgress()`, rellena `historial`, estado `error` conserva lista previa (barra ofrece "Reintentar"). |
| `proveedorDe(p)` | 49 | `p.provider` o prefijo de `episode_id` antes de `:`. |
| `agruparPorProveedor(items)` | 66 | Agrupa por proveedor (`PROVEEDORES_ORDEN = ['jkanime','animeav1']`), conserva orden de recencia. |
| `borrarAnime(provider, animeID)` | 147 | `getProgress(animeID)` filtrado → `deleteProgressAnime` → `cargarHistorial()` + toast "Deshacer". |
| `deshacerBorrado(registros)` | 168 | `saveProgress` de cada registro (restaura `updated_at ≠ 0` → orden original) + `cargarHistorial()`. |
| `borrarProveedor(provider, nombre)` | 189 | `getProgress('')` filtrado → `deleteProviderProgress` → `cargarHistorial()` + toast "Deshacer". |
| `borrarTodo()` | 208 | `clearProgress()` + `cargarHistorial()` + toast breve (sin Deshacer). |

Refresco: `App.svelte` recarga al **salir del reproductor** (`refrescarHistorialAlSalir`, línea 79), no al entrar.

### `frontend/src/stores.ts` (stores globales + eventos)

| Export | Línea | Firma / rol |
|---|---:|---|
| `currentAnimeID`, `currentProvider`, `currentDetail`, `episodes`, `episodesComplete`, `episodesError`, `progressMap`, `startAt`, `searchResults`, `searchState` | 34-50 | Stores de navegación del detalle/reproductor. |
| `openAnime(provider, animeID)` | 162 | Fija `currentAnimeID`/`currentProvider` **antes** de `getAnimeDetails`; puebla `progressMap` con `progressToMap(historial, provider)`. |
| `initEvents()` / `disposeEvents()` | 116/142 | Suscribe `episodes:update` / `episodes:complete` vía `api.ts`. |
| `progressToMap(historial, proveedor)` | 94 | Mapa por `episode_id` solo del proveedor indicado (T34). |

### `frontend/src/views.ts`

| Export | Línea | Firma / rol |
|---|---:|---|
| `vista` (store) | 29 | `'busqueda' \| 'detalle' \| 'reproductor'`. |
| `seleccion` (store) | 30 | `{provider, animeID, title, episodeID?, episodeNumber?, episodeTitle?}`. |
| `navegarA(destino, sel?)` | 49 | Cambia de vista; apila historial de "atrás". |
| `claveScroll(v)` | 74 | `detalle:<provider>:<animeID>` / `reproductor:<provider>:<episodeID>` / `busqueda`. |

### `frontend/src/ui.ts`

| Export | Línea | Firma / rol |
|---|---:|---|
| `sidebarCollapsed` (store) | 29 | Barra contraída/expandida (escritorio), persiste `localStorage`. |
| `drawerOpen` (store) | 39 | Cajón del historial en modo estrecho (< 900 px), no se persiste. |
| `isNarrow` (readable) | 47 | `matchMedia('(max-width: 899px)')`. |
| `pestanaHome` (store) | 42 | `'descubrir' \| 'favoritos'` (compartida con barra inferior). |

### `frontend/src/toasts.ts`

| Export | Línea | Firma / rol |
|---|---:|---|
| `toast` (store) | 21 | `Writable<AvisoToast \| null>`, una sola ranura (nuevo sustituye al anterior). |
| `mostrarToast(mensaje, opciones?)` | 33 | `accion?: { etiqueta, fn }`, `duracionMs` (default 5000). Usado por "Deshacer" del historial. |
| `cerrarToast()` | 49 | Cierra el aviso actual. |

### `frontend/src/deslizar.ts`

| Export | Línea | Firma / rol |
|---|---:|---|
| `deslizar(nodo, params)` | 35 | Acción Svelte `use:deslizar={{ onBorrar, umbral?: number }}`; `pointerdown` → decide eje → `translateX` → `pointerup` con `|dx| ≥ umbral` llama `onBorrar()`; suprime `click` si desplazó > 6 px. |

---

## 5. Frontend — componentes (props, eventos, vistas, `inert`, borrado)

### Vistas (`views.ts`)
Tres vistas encadenadas: `busqueda` → `detalle` → `reproductor` (`views.ts:16`). El historial vive en la **barra lateral/cajón**, no como vista propia de `vista`.

### `App.svelte`

| Elemento | Línea | Nota |
|---|---:|---|
| `<BarraLateral onOpen={retomar} onCerrarCajon={enfocarHistorialBarra} />` | 167 | Solo si `$vista !== 'reproductor'`. |
| `<main ... inert={cajonAbierto}>` | 170 | `cajonAbierto = $drawerOpen && $isNarrow` (línea 100). El cajón y su velo son **hermanos** de `.area-principal` (renderizados por `BarraLateral` dentro de `.app-shell`), no se inertizan a sí mismos. |
| `<div zona-barra-inferior inert={cajonAbierto}>` | 192 | Envoltorio `display: contents` (Svelte 5 no reenvía atributos a componentes). |
| `refrescarHistorialAlSalir` | 79 | Recarga historial al salir del reproductor (T49). |
| `irAHistorial()` | 139 | `drawerOpen.set(true)`. |
| Vistas renderizadas | 175-181 | `VistaBusqueda`, `VistaDetalle`, `VistaReproductor`. |

### `BarraLateral.svelte`

| Prop / elemento | Línea | Nota |
|---|---:|---|
| `export let onOpen` | 50 | Cableado por `App.svelte` con `retomar` (T50). |
| `export let onCerrarCajon` | 57 | Se llama al cerrar con Escape/velo/botón (no al retomar). |
| `id="barra-historial"` | 201 | Aside; `class:cajon={$isNarrow}`, `class:contraida={!$isNarrow && $sidebarCollapsed}`. |
| `<h2>Continuar viendo</h2>` | 207 | Título del cajón/barra. |
| Botón papelera por grupo | 261 | `alBorrarProveedor(grupo)` → `borrarProveedor` (toast con Deshacer). |
| `<TarjetaHistorial ... onBorrar={() => alBorrar(item)} />` | 278-284 | `alBorrar` → `borrarAnime(proveedorDe(item), item.anime_id)` (T51). |
| Pie "Borrar todo el historial" | 292-309 | `entrarConfirmacion()` (6 s, `Escape` cancela) → `borrarTodo()` (sin Deshacer, doble confirmación local). |
| `<button class="fondo-cajon" tabindex="-1" aria-label="Cerrar historial">` | 196 | Velo del cajón en modo estrecho; **fuga de foco**: el `<body>` queda tabulable (pendiente, PROGRESO.md:140). |

### `BarraInferior.svelte` (solo modo estrecho)

| Prop / elemento | Línea | Nota |
|---|---:|---|
| `export let onHistorial` | 22 | Cableado por `App.svelte` con `irAHistorial`. |
| Botón "Historial" (`bind:this={botonHistorial}`) | 72 | `enfocarHistorial()` devuelve el foco al cerrar el cajón (T73). |
| `aria-label="Navegación principal"` | 34 | 4 destinos: Descubrir, Buscar, Favoritos, Historial. |

### `TarjetaHistorial.svelte`

| Prop | Línea | Nota |
|---|---:|---|
| `export let item: models.WatchProgress` | 17 | Registro del historial. |
| `export let onOpen` | 18 | Clic → retomar. |
| `export let resolviendo` | 20 | Tarjeta desactivada, muestra "Buscando…". |
| `export let mensaje` | 22 | Aviso 4 s ("Completado"/"Al día"/error). |
| `export let onBorrar` | 24 | Borra el historial de este anime (todos sus episodios). |
| Botón ✕ (hermano del de retomar) | 95-105 | `aria-label="Borrar historial de {titulo}"`, `on:click={onBorrar}`; oculto hasta hover/foco (siempre visible en táctil). |
| `Delete` con tarjeta enfocada | 39-44 | Llama `onBorrar()` (T51). |
| Envoltorio `use:deslizar={{ onBorrar, umbral: 96 }}` | 52 | Deslizar a izquierda/derecha borra. |

### `FilaContinuar.svelte` (Home móvil, "Continuar viendo")

| Elemento | Línea | Nota |
|---|---:|---|
| `<section aria-label="Continuar viendo">` | 77 | Solo si `$isNarrow && $historial.length > 0`; 10 primeros registros, sin agrupar. |
| `<TarjetaContinuar ... onOpen={alRetomar} />` | 85-90 | Replica mapeo de `BarraLateral.alRetomar`; mensaje 4 s. **Sin borrado** (eso vive en el cajón de Historial). |

### `TarjetaContinuar.svelte`

| Prop | Línea | Nota |
|---|---:|---|
| `export let item`, `onOpen`, `resolviendo`, `mensaje` | 25-30 | Misma información que `TarjetaHistorial`, ancho fijo 240 px, sin borrado. |

### `GridFavoritos.svelte` (pestaña Favoritos del Home)

| Prop | Línea | Nota |
|---|---:|---|
| `export let onAbrir: (a: models.Anime) => void` | 20 | Clic reutiliza `onAbrir` del Home. |
| `aAnime(f)` | 23 | Convierte `Favorite` → `Anime` con `type: ''` (los favoritos **no** muestran insignia de tipo, T102). |
| `<TarjetaAnime anime={aAnime(fav)} etiqueta={NOMBRE_PROVEEDOR[fav.provider] ?? fav.provider} />` | 48-52 | Etiqueta = nombre del proveedor, no tipo. |

### `EstadoVista.svelte`

| Prop | Línea | Nota |
|---|---:|---|
| `export let variante: 'vacio' \| 'error' \| 'cargando'` | 11 | Pinta `Icono`, `h2` (título), `p` (texto), slot de acción. Usado en historial vacío/error/cargando (`BarraLateral.svelte:239-254`) y favoritos (`GridFavoritos.svelte:36-44`). |

### Dónde está el `inert`
- `App.svelte:170`: `inert={cajonAbierto}` en `.area-principal` (contenido de fondo).
- `App.svelte:192`: `inert={cajonAbierto}` en `.zona-barra-inferior` (envoltorio `display: contents` de `BarraInferior`).
- **No** hay `inert` en el cajón ni en su velo (son hermanos del contenido inertizado).

### Qué borra cada acción de la UI
| Acción | Qué borra | Archivo:línea |
|---|---|---|
| ✕ en tarjeta | Historial de ese anime (todos sus episodios), proveedor del registro | `TarjetaHistorial.svelte:100` → `alBorrar` → `historial.ts:147` |
| Deslizar tarjeta | Igual que ✕ | `TarjetaHistorial.svelte:52` (`use:deslizar`) |
| `Delete` (teclado) | Igual que ✕ | `TarjetaHistorial.svelte:40` |
| Papelera de grupo | Todo el historial de ese proveedor (toast con Deshacer) | `BarraLateral.svelte:261` → `historial.ts:189` |
| "Borrar todo el historial" | Historial entero (sin Deshacer, doble confirmación) | `BarraLateral.svelte:294` → `historial.ts:208` |
| Descarte del carrusel | **No existe** (`FilaContinuar` no tiene borrado; descarte solo si se quita de la lista, `historial.ts:208` vacía todo) |

---

## 6. Tests y scripts afectados al quitar el cajón en móvil (solo listado)

### `docs/investigacion/ui/verificar_ui.mjs`

| Modo | Línea (primer uso) | Qué menciona |
|---|---:|---|
| `shell` | 691 | Barra inferior móvil + cajón de historial; `cajon` en `rep` (línea 743). |
| `continuar` | 1751 | Fila "Continuar viendo"; `cajon` en comprobaciones E (línea 1941, `.barra.cajon .grupo .papelera`). |
| `reproductor` | (inferencia) | `cajonTrasDetalle` (línea 744), abrir cajón al volver del reproductor (línea 790). |
| `favoritos` | 5410 | `.barra.cajon` (deslizar del cajón, línea 5479). |
| `estados` | (inferencia) | Historial sembrado para cajón/fila Continuar. |
| `buscador` | (inferencia) | Depende de datos guardados (favoritos). |

Líneas clave con `.barra.cajon`: 785, 789, 862, 897, 901, 904, 1941, 3039, 3043, 3044, 5479, 5487, 5536, 5538, 5758, 5782, 5787, 5962, 5966, 5980, 5984, 5986, 5989, 5997, 6002, 6007, 6022, 6032, 6034, 6045, 6053, 6058, 6061, 6066, 6070, 6090, 6105, 6106, 6107, 6220.

### `docs/investigacion/ui/a11y_auditoria.mjs`

| Sección | Línea (primer uso) | Qué menciona |
|---|---:|---|
| Foco del cajón | 557 | `auditarCajonFoco`, `.barra.cajon`, Escape cierra y devuelve el foco (566, 574, 585). |
| Historial sembrado (para fila Continuar y cajón) | 116 | `sembrarHistorial`. |

**Nota:** estos archivos están en `docs/investigacion/ui/` y están en la lista "NO debes tocar"; solo se listan, no se ejecutan ni se editan.

---

## 7. Chip

`frontend/src/Chip.svelte` define `class="chip"` (`Chip.svelte:16`) pero **no se importa en ningún archivo de `frontend/src`**.

- `grep -rn "Chip" frontend/src --include=*.ts` → **0 matches**.
- `grep -rn "<Chip" frontend/src --include=*.svelte` → **0 matches**.

Conclusión: `Chip.svelte` es una **primitiva huérfana** (0 usos), heredada de T72 (arnés temporal ya borrado). El modo `tactiles` mide **0 `.chip`** en Home, cajón, búsqueda, detalle y reproductor (360 y 1280 px) y emite un AVISO sin fallar (T99 paso 5).

---

## 8. Hallazgo T102 — «Joshikousei: Girl's High Specials» con `type` vacío

**Dónde se lee el tipo en el Home de JKAnime (sección "Animes recientes", portada SSR):**
- `internal/scraper/jkanime/home.go:211-240` — `parseRecientes` recorre `div.custom_thumb_home` y lee el tipo con `tipoReciente(s)` (línea 238).
- `internal/scraper/jkanime/home.go:262-276` — `tipoReciente` busca `<p class="badge">` dentro de `.card-info`, elige la badge cuya clase sea `TV|ONA|OVA|Movie` (`esClaseDeTipo`, línea 280), y usa su **texto visible** (o la clase inglesa si el texto está vacío).
- `internal/scraper/jkanime/home.go:247-252` — `tipoDirectorio` (sección "En emisión", JSON embebido) prefiere `"tipo"` con respaldo `"type"`.
- `internal/models/tipo.go:15-43` — `NormalizeType("")` devuelve `""` (cadena vacía o en blanco → `""`; el listado no informa del tipo).

**¿Por qué sale `type` vacío para ese anime?**
La tarjeta de "Joshikousei: Girl's High Specials" en la portada de JKAnime **no trae badge de tipo reconocible** (clase `TV|ONA|OVA|Movie`) en el bloque SSR de la portada, o trae solo badges de estado (`finished`/`currently`, que `esClaseDeTipo` descarta). Entonces `tipoReciente` devuelve `""`, `NormalizeType("")` devuelve `""`, y la tarjeta se pinta sin insignia (T102: `etiquetaTipoTarjeta` devuelve `''` para `''`/`unknown`/no reconocido).

**Verificación con fixture local:** NO disponible. `grep -rn "Joshikousei" internal/scraper/jkanime/testdata` → **0 matches**; el anime no aparece en ningún fixture de `testdata/` de jkanime y la regla prohíbe peticiones de red. Por tanto no se puede confirmar si el dato está ausente en el sitio real o es un hueco de la lectura; el informe lo deja como **(inferencia)** basada en la lectura del código: `tipoReciente` devuelve `""` cuando no hay badge de tipo, y ese es el camino que lleva a `type: ''`.

**No se corrige** (tarea de solo lectura).

---

## 9. Huecos y dudas

1. **`Joshikousei` sin tipo**: no se pudo verificar contra un fixture real (no está en `testdata/` y no se hacen peticiones de red). No se sabe si el sitio real omite el badge de tipo para esa tarjeta o si el HTML crudo sí lo trae y el selector `tipoReciente` lo falla. Pendiente de captura real con `curl`.
2. **Única fuga de foco del cajón**: el `<body>` queda tabulable con el cajón abierto (PROGRESO.md:140). Bajarla a 0 requeriría una trampa de foco explícita; es deuda de producto, no fallo del cajón.
3. **Borrado del carrusel "Continuar viendo"**: no existe descarte individual en `FilaContinuar`; el único borrado masivo es `borrarTodo()` (sin Deshacer). No está claro si T103 querrá añadir borrado individual en la fila móvil.
4. **`HistorialReciente` cerrado**: devuelve lista vacía sin error (T41); el llamador (`app.go`) no distingue "almacén cerrado" de "vacío". El frontend no lo distingue tampoco (`historial.ts:31` trata ambos como lista vacía).
5. **Favoritos sin `Close`**: `db.Favorites` no tiene `Close` (por diseño, cada `Add`/`Remove` ya persistió). El núcleo nunca la invalida (`nucleo.go:704`).
6. **`Retomar` no actualiza `updated_at`**: solo lee; el sello de tiempo lo pone `db.SaveProgress` solo al guardar progreso.

---

**Comprobación:** `git status --short` debe mostrar solo `docs/investigacion/inventario_historial.md` y `PROGRESO.md`; `git diff --name-only -- "*.go" frontend` debe estar vacío.
