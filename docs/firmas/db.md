# Firmas reales — internal/db

> Firmas **tal como quedaron** (no como estaban en el plan); las sesiones siguientes se basan en esto.
> **Si una firma de este archivo no coincide con el código, manda el código (`go doc ./internal/db`).**
> Añade bloques nuevos con el formato `### Txx — <paquete>` (ejemplo de formato en `docs/firmas/httpx.md`).

**Bloques de este archivo y tarea que los creó:**

- `### T22 — internal/db` → creado por **T22** (Persistencia del historial); corregido en **T38** (contrato T37 de `Open(dir)`: `dir == ""` ⇒ `ErrDirectorioVacio`, sin `rutaPorDefecto`).
- `### T22 — integración en el núcleo` → creado por **T22** (documentada también en `docs/firmas/app.md`); actualizado en **T38** (el núcleo vive desde T37 en `internal/app/nucleo.go`, `package app`).
- `### T41 — db` → creado por **T41** (historial con fecha, `LastPerAnime` y borrados por anime/proveedor/todo).
- `### T42 — db favoritos` → creado por **T42** (almacén de favoritos en `favoritos.json`).
- `### T100 — db sqlite base` → creado por **T100** (conexión SQLite, PRAGMAs, corrupción, migraciones de esquema y `cierre` limpio de WAL).
- `### T101 — db repositorios SQLite` → creado por **T101** (repositorios SQLite de `watch_progress` y `favorites`; `DB` y `Favorites` dejan el JSON).
- `### T102 — db importador JSON a SQLite` → creado por **T102** (migración única transaccional de `historial.json`/`favoritos.json` a SQLite con respaldo `.bak` post-commit).
- `### T103 — db caché persistente L2` → creado por **T103** (caché persistente en SQLite de Home y Detalle completo sobre `http_cache`, caducidad por reloj inyectado y limpieza al abrir).
- `### T118c — db descartados SQLite v2 y DeleteEpisode` → creado por **T118c** (esquema SQLite v2 con tabla `continuar_descartados` + índice, migración v1→v2, `(*DB).Descartados()` / `OpenDescartados` sobre SQLite y `DeleteEpisode`).

---

### T22 — internal/db

Historial de visualización persistido en un archivo **JSON** dentro de un directorio **inyectable**. Sin dependencias nuevas (nada de sqlite/CGO) y sin goroutines: todo es mutex + E/S.

- `const UmbralIsWatched = 0.90` — umbral del criterio "visto": `CurrentTime/TotalDuration >= 0.90`. **Único punto donde se decide** (constante configurable en el código).
- `var ErrCerrado = errors.New("el historial de visualización está cerrado")` — para `errors.Is`; lo devuelven `SaveProgress`/`GetProgress` después de `Close`.
- `var ErrDirectorioVacio = errors.New("el historial necesita un directorio no vacío")` — lo que devuelve `Open` con `dir == ""` (símbolo nuevo en **T37**: este paquete **no** decide rutas — P3; la ruta por defecto la calcula el llamador).
- `func Open(dir string) (*DB, error)` — **entregable de T22** (contrato **T37**: el directorio lo elige quien llama). Crea el directorio si falta (`MkdirAll`). **`dir == ""` ⇒ `ErrDirectorioVacio`** (no hay directorio por defecto: la app production pasa `os.UserConfigDir()/miapp`, calculado en `app.go`; los tests inyectan `t.TempDir()`). Carga el archivo `historial.json` del directorio:
  - no existe (primera ejecución) o **vacío** ⇒ almacén vacío, **sin `.bak`**;
  - **no parseable como JSON** ⇒ se renombra a `historial.json.bak` (sustituye a un `.bak` previo) y se empieza **vacío sin devolver error** (un corrupto nunca hace fallar el arranque); si el renombrado falla, solo `slog.Warn`;
  - error de E/S real (permisos, ruta inaccesible) ⇒ sí devuelve error.
  - Los registros cargados pasan por el mismo normalizado que al guardar (`is_watched` al día).
- `func (d *DB) SaveProgress(progress models.WatchProgress) error` — guarda o **actualiza** un episodio y lo persiste **ahora mismo** (write-through, para el llamado de ~5 s del reproductor):
  - exige `AnimeID` y `EpisodeID` no vacíos;
  - **`IsWatched` lo calcula el backend** (se ignora el que traiga el llamador);
  - registro idéntico al guardado ⇒ **no reescribe** el archivo;
  - si la escritura a disco falla, el dato **queda en memoria** (el próximo guardado reintenta) y se devuelve el error;
  - con `cerrado` ⇒ `ErrCerrado`.
- `func (d *DB) GetProgress(animeID string) ([]models.WatchProgress, error)` — registros de un anime **en orden de primera guardada** (una guardada posterior actualiza en su sitio, sin moverlo). **`animeID == ""` ⇒ historial entero.** Devuelve **copias** (mutarlo no toca el almacén). Sin registros ⇒ lista vacía, no nil y sin error.
- `func (d *DB) Close() error` — marca el almacén como cerrado (**idempotente**). No hay búfer que volcar —cada `SaveProgress` ya escribió a disco—, así que solo evita guardados tardíos tras el shutdown. No borra ni toca el archivo.

**Formato y concurrencia:**

- Archivo: `<dir>/historial.json`, **array plano** de `models.WatchProgress` (tags snake_case: `anime_id`, `episode_id`, `current_time`, `total_duration`, `is_watched`), compacto. Clave de upsert = `(anime_id, episode_id)` (`type clave struct{anime, episodio string}`); **no hay borrado**.
- Escritura **atómica**: `os.CreateTemp` **en el mismo directorio** (para que el rename sea del mismo sistema de ficheros) → `Write` → `Sync` → `Close` → `os.Rename` sobre el definitivo; si algo falla se elimina el temporal y el archivo anterior queda intacto. Los tests comprueban que no quedan `*.tmp`.
- Un **único `sync.Mutex`** cubre memoria + marshal + escritura: dos guardadas nunca se entrelazan y `GetProgress` espera como mucho a esa escritura (JSON pequeño).
- **`IsWatched`**: `esVisto(current, total)` = `total > 0 && current/total >= UmbralIsWatched`. `TotalDuration <= 0` ⇒ **nunca** visto. `NaN`/`±Inf` (el `<video>` los produce; JSON no los admite) se sanean a `0` antes de guardar.
- **No hay `time.Sleep`, goroutines ni reloj**: los tests usan `t.TempDir()` y cierres explícitos.

**Tests** (`internal/db/db_test.go`, 13 tests con subtests, sin red; logs descartados con `TestMain`): guardar/recibir con orden y filtros · actualizar sin duplicar ni mover · copia devuelta · sin identificadores falla · umbral de `IsWatched` (7 subtests: justo en el umbral, por debajo, completado, sin empezar, `TotalDuration` 0/negativa, `CurrentTime` negativo) · `esVisto` con el umbral (`Nextafter`) · `NaN`/`Inf` · **corrupto ⇒ `.bak` con la basura + historial nuevo** · inexistente/vacío sin `.bak` · **persistencia tras reabrir** · **escrituras concurrentes** (8 goroutines × 25 guardadas + 4 peleando por el mismo episodio + lectoras, y relectura desde disco) · `Close` idempotente y bloqueante · `Open` con `dir == ""` ⇒ `ErrDirectorioVacio` (`TestOpenConDirectorioVacioFalla`, desde T37).

---

### T22 — integración en el núcleo

(Actualizado en **T38**: desde **T37** el núcleo vive en `internal/app/nucleo.go` (`package app`); los nombres exportados de abajo son los actuales. El detalle de los métodos Wails está en `docs/firmas/app.md`, cuyo bloque **T37** manda para el estado actual del núcleo.)

- `app.ErrHistorialNoDisponible = errors.New("El historial de visualización no está disponible")` — error tipado con mensaje para la UI (mismo criterio que `ErrDetalleNoDisponible`). Aparece cuando **no hay almacén abierto**: antes de `Arrancar`, o si su apertura falló.
- `type Nucleo` gana dos campos: **`rutaHistorial string`** (directorio inyectado por el llamador; **vacío no es un valor especial** desde T37: `db.Open` devuelve `ErrDirectorioVacio`) y **`historial *db.DB`** (nil hasta abrirse).
- `func NuevoNucleo(reg RegistroProviders, px ProxyLocal, sel Resolutor, emis Emisor, c *cache.Cache, rutaHistorial string) *Nucleo` — el **6º argumento** es el directorio (los tests pasan `t.TempDir()`); `NuevoNucleoPorDefecto(rutaHistorial)` monta el resto con las dependencias reales y recibe el mismo directorio (`app.go` calcula `os.UserConfigDir()/miapp`).
- `func (n *Nucleo) Arrancar(emis Emisor) error` — además de emisor, caché y proxy, **abre el historial**. Si `db.Open` falla **NO se devuelve error**: solo `slog.Warn("la app sigue sin historial de visualización")` y la app continúa sin historial (el proxy y la reproducción no dependen de él).
- `func (n *Nucleo) Cerrar() error` — además de lo de T21, **cierra el historial** (idempotente). **No borra el puntero**: tras el shutdown, `GuardarProgreso`/`VerProgreso` devuelven `db.ErrCerrado` (no hay carrera con un `Arrancar` posterior).
- `func (n *Nucleo) GuardarProgreso(progress models.WatchProgress) error` / `func (n *Nucleo) VerProgreso(animeID string) ([]models.WatchProgress, error)` — toman el almacén con `historialAbierto()` (mutex) y delegan; sin almacén ⇒ `ErrHistorialNoDisponible`.
- `func (n *Nucleo) historialAbierto() *db.DB` — lectura del puntero bajo `n.mu`.
- `app.go` solo delega: **`func (a *App) SaveProgress(progress models.WatchProgress) error`** (un único retorno: `binding.BoundMethod.Call` admite 1 o 2) y **`func (a *App) GetProgress(animeID string) ([]models.WatchProgress, error)`**.

**Tests** (`internal/app/app_nucleo_historial_test.go`, 3 tests, sin red): abrir en `Arrancar` + guardar/leer + cerrar y relectura desde disco con otro `db.Open` · sin arrancar ⇒ `ErrHistorialNoDisponible` con su mensaje de UI · ruta inaccesible ⇒ `Arrancar` sigue funcionando (proxy escucha) y el historial queda nil.

---

### T41 — db

Historial con fecha, listado reciente y borrados (la barra lateral de la v1.2). Todo sigue en el mismo `*DB` de T22: un único mutex, escritura atómica, sin goroutines nuevas. Símbolos y comportamientos nuevos:

- `DB` gana el campo **no exportado `now func() time.Time`** —reloj inyectable; `time.Now` por defecto, fijado en `Open`—. Los tests del paquete lo sustituyen antes de arrancar goroutines.
- **`SaveProgress` (comportamiento añadido; el resto del método no cambia)**: después del normalizado de T22, si **`UpdatedAt == 0` ⇒ `now().Unix()`**; si trae otra fecha **se conserva** (así un "Deshacer" restaura el orden original). Si **`Provider == ""` ⇒ `ProviderName()`** (el prefijo de `EpisodeID`). Solo al **guardar**: `cargar` no toca esos campos, así que un `historial.json` anterior a T41 se lee con los nuevos en cero (`UpdatedAt == 0` = "registro sin fecha"). Sin cambios en: exige `AnimeID`/`EpisodeID`, `IsWatched` calculado aquí, no-reescritura si el registro sale idéntico, escritura atómica, `.bak` ante corruptos y `ErrCerrado`.
- `func (d *DB) LastPerAnime() []models.WatchProgress` — el **último** registro de cada anime, lo que pinta la barra lateral: un registro por **`(ProviderName(), AnimeID)`**; gana el de mayor `UpdatedAt` y, con empate, el de mayor `EpisodeNumber` y después el de `EpisodeID` **descendente** lexicográfico. El conjunto sale ordenado por `UpdatedAt` **descendente**, con empate por proveedor y `anime_id` **ascendentes**; los `UpdatedAt == 0` quedan al final. El proveedor se compara con `ProviderName()` (cubre los registros antiguos sin el campo). **Nunca nil** (lista vacía sin registros) y sus elementos son **copias**. **Cerrado ⇒ lista vacía sin error** (la firma no admite `error`: quien necesite distinguirlo mira `GetProgress`).
- `func (d *DB) DeleteAnime(provider, animeID string) (int, error)` — borra **todos** los episodios de ese anime de ese proveedor y devuelve el nº de registros eliminados. Proveedor comparado con `ProviderName()`. No existe ⇒ `0, nil`.
- `func (d *DB) DeleteProvider(provider string) (int, error)` — borra todos los registros del proveedor; mismas reglas.
- `func (d *DB) Clear() (int, error)` — borra el historial entero y devuelve cuántos registros había.
- Los tres van por el privado `borrar(predicado)`: rehacen el índice (`reindexar`), **persisten con la misma escritura atómica que `SaveProgress`** y, si no se borra **nada**, **no reescriben** el archivo. Si la escritura falla, los borrados ya no están en memoria (el próximo guardado los persiste) y se devuelve `(borrados, err)`. `cerrado` ⇒ `(0, ErrCerrado)`.
- El formato del `historial.json` **no cambia**: sigue siendo el array plano de `models.WatchProgress` con sus 10 claves.
- Tests: **`internal/db/historial_reciente_test.go`** (16 tests nuevos; `internal/db/db_test.go` **sin tocar**): `TestSaveAsignaUpdatedAtConRelojInyectado` · `TestSaveConservaUpdatedAtNoCero` · `TestSaveNormalizaProviderDesdeEpisodeID` · `TestSaveUpdatedAtPersisteTrasReabrir` · `TestLastPerAnimeUnoPorAnimeYProveedor` (mismo slug en 2 proveedores ⇒ 2 entradas) · `TestLastPerAnimeOrdenPorRecencia` (y copias) · `TestLastPerAnimeDesempate` · `TestLastPerAnimeRegistrosAntiguosSinFechaAlFinal` · `TestLastPerAnimeVacioEsSliceNoNil` · `TestDeleteAnimeBorraTodosLosEpisodiosYDevuelveCuenta` · `TestDeleteAnimeNoAfectaOtroProveedorConMismoSlug` · `TestDeleteAnimeInexistenteDevuelveCeroSinError` · `TestDeleteProveedor` · `TestClear` · `TestBorradosPersistenAlReabrir` · `TestBorradoConcurrenteConSave` (🔒, con `-race`). Los registros "antiguos" (sin fecha ni provider) se fabrican **escribiendo el JSON a mano** (`escribirHistorialViejo`): `Save` ya no los admite. `internal/db`: **13 → 29** tests.

---

### T42 — db favoritos

Almacén de los animes marcados con la estrella (pestaña "Favoritos" del Home), en **`<dir>/favoritos.json`** —mismo directorio que `historial.json`, sin tocarlo— y con la misma robustez que el historial. Archivos: `favoritos.go` (+ `favoritos_test.go`); `db.go` **sin cambios**.

- `type Favorites struct { /* opaco */ }` — cero valor **no** es válido: usa `OpenFavorites`. Un único `sync.Mutex`, sin goroutines. **No tiene `Close`** (a diferencia de `DB`): la API fija el plan v1.2 no lo incluye y no hay ciclo de vida que gestionar —cada `Add`/`Remove` ya escribió a disco—.
- `func OpenFavorites(dir string) (*Favorites, error)` — crea el directorio si falta (`MkdirAll`) y carga `favoritos.json`. **`dir == ""` ⇒ `ErrDirectorioVacio`** (el mismo símbolo que `Open`, de T37). Archivo inexistente o vacío ⇒ almacén vacío **sin `.bak`** y **sin crear el archivo**; JSON inválido ⇒ se renombra a `favoritos.json.bak` (sustituye a un `.bak` previo) y se empieza **vacío sin error**; error de E/S real ⇒ sí devuelve error.
- `func (f *Favorites) Add(fav models.Favorite) (bool, error)` — **idempotente, nunca toggle**: clave `Favorite.Key()` (`Provider + ":" + AnimeID`).
  - `Provider` y `AnimeID` no vacíos; si no, error en español que nombra los dos campos ("el favorito necesita provider y anime_id") y no se escribe nada.
  - `AddedAt == 0` ⇒ se sella con `now().Unix()` (reloj inyectable **no exportado**, `time.Now` por defecto); un valor distinto de 0 **se conserva**.
  - Clave ya existente ⇒ **`(false, nil)`**: se conserva el `AddedAt` guardado, se actualizan `Title`/`CoverURL`, la entrada **no cambia de sitio** y se persiste igualmente.
  - Si la escritura a disco falla, el favorito queda en memoria (el próximo `Add`/`Remove` lo reintenta) y se devuelve `(eraNuevo, err)`.
- `func (f *Favorites) Remove(provider, animeID string) (bool, error)` — `(true, nil)` si existía (se reindexa y persiste); `(false, nil)` si no —**no reescribe el archivo**—. Escritura fallida ⇒ `(true, err)` con el favorito ya fuera de memoria.
- `func (f *Favorites) Has(provider, animeID string) bool` — presencia por proveedor + slug.
- `func (f *Favorites) List() []models.Favorite` — **nunca nil**, **copias**, orden `AddedAt` **descendente** y empate por `Key()` **ascendente**.
- **Formato**: array JSON de `models.Favorite` **indentado** (`MarshalIndent` con 2 espacios; legible a mano). Escritura **atómica** idéntica a la del historial (temporal en el mismo directorio + `Sync` + `Rename`; temporal eliminado si algo falla); se reutiliza la constante de paquete `sufijoRespaldo` (`.bak`). Cargar un archivo con claves duplicadas (editado a mano) hace upsert por `Key()` conservando la posición (último gana); inalcanzable desde la UI.
- Tests: **`internal/db/favoritos_test.go`** (14 tests; `internal/db/db.go` y `db_test.go` **sin tocar**; reutiliza los helpers `abrir` y `sinTemporales`): `TestOpenFavoritosDirectorioVacio` (+ subtest de `MkdirAll`) · `TestFavoritosInicialVacio` (no nil, sin crear archivo) · `TestAddNuevoDevuelveTrueYPersiste` (reloj inyectado, JSON indentado) · `TestAddExistenteDevuelveFalseConservaAddedAtActualizaTitulo` · `TestAddMismoSlugDistintoProveedorSonDistintos` · `TestAddRechazaProveedorOIDVacio` · `TestRemoveExistenteYInexistente` (el inexistente no reescribe) · `TestHas` · `TestListOrdenAddedAtDescDesempateClave` (y copias) · `TestFavoritosPersistenTrasReabrir` · `TestFavoritosArchivoCorruptoSeRenombraABakYEmpiezaVacio` · `TestFavoritosEscrituraAtomicaNoDejaTemporales` · `TestFavoritosConcurrentes` (🔒, con `-race`) · `TestFavoritosYHistorialConviveEnMismoDirectorio`. `internal/db`: **29 → 43** tests.

---

### T100 — db sqlite base

Infraestructura SQLite de `internal/db` agregada **sin tocar `db.go` ni `favoritos.go`** (el corte de repositorios es T101). Archivos nuevos: `sqlite.go` (`sqlite.go` usa el driver `"sqlite"` registrado en `driver_sqlite.go`, sin CGO) y `migrations.go`; tests en `migrations_test.go`. Símbolos y contratos:

- `const NombreArchivoDB = "comfort_anime.db"` — nombre fijo del archivo dentro de `dir` (la ruta de usuario la sigue decidiendo `app.go`, P3).
- `const EsquemaActual = 1` — versión vigente de `PRAGMA user_version`.
- `func abrirSQLite(dir string) (*sql.DB, error)` (no exportada) — `dir == ""` ⇒ `ErrDirectorioVacio`; `os.MkdirAll(dir, 0o755)`; DSN `ruta?<params>` con `_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate` (vía `url.Values`; la ruta plana con espacios/acentos y `?query` funciona en Linux y Windows); pool `SetMaxOpenConns(1)` + `SetMaxIdleConns(1)`; valida con `PRAGMA quick_check(1)` y después aplica `migrarEsquema`.
  - **Corrupción** (`SQLITE_NOTADB` / `SQLITE_CORRUPT` — mensajes `file is not a database`, `database disk image is malformed`): cierra `*sql.DB`, renombra `comfort_anime.db` → `.bak` (y `-wal`/`-shm` → `.bak` si existen; borra el `.bak` previo antes del rename para Windows), `slog.Warn("base de datos SQLite corrupta respaldada; se empieza vacía", ...)` y reabre una base limpia con esquema aplicado. Los errores de E/S/permisos o de versión futura sí se devuelven.
- `func cerrarSQLite(sqlDB *sql.DB) error` (no exportada) — best-effort `PRAGMA wal_checkpoint(TRUNCATE);` + `sqlDB.Close()` (nil es no-op).
- `func migrarEsquema(sqlDB *sql.DB) error` (no exportada) — lee `PRAGMA user_version`; `> EsquemaActual` ⇒ `fmt.Errorf("versión de esquema SQLite %d no soportada (máxima %d)", version, EsquemaActual)`; `< 1` crea en una transacción (`tx := sqlDB.Begin()`) las **4 tablas** (`app_meta`, `watch_progress`, `favorites`, `http_cache`) y los **4 índices** (`idx_watch_progress_anime_seq`, `idx_watch_progress_provider_anime_recency`, `idx_favorites_added_at`, `idx_http_cache_expires_at`) exactos de `tareas/v1.6_PLAN.md` §2 y fija `PRAGMA user_version = 1;` antes del `tx.Commit()`; idempotente al reabrir una BD en versión 1.
- **Tests** (`internal/db/migrations_test.go`, 8 top-level nuevos): `TestAbrirSQLiteDirectorioVacioFalla` · `TestAbrirSQLiteConfiguraPragmasObligatorios` · `TestMigracionesCreanTablasIndicesYUserVersion1` · `TestMigracionesSonIdempotentesAlReabrir` · `TestMigracionesRechazanUserVersionFutura` · `TestAbrirSQLiteArchivoCorruptoSeRespaldaABakYRecreaLimpio` · `TestAbrirSQLiteRutaConEspaciosYCaracteresEspeciales` · `TestConstraintsDeTablasSQLite` (7 subtests: vacíos en `watch_progress`/`favorites`/`http_cache`, `is_watched` fuera de 0/1 y `kind` inválido). `internal/db`: **43 → 51** tests top-level; suite completa: **435 → 443** top-level (**716 → 731** con subtests).

---

### T101 — db repositorios SQLite

Corte interno de `DB` y `Favorites` a SQLite (T101). Las firmas públicas de T22/T41/T42 **no cambian**; desaparece el motor JSON y `favoritos.go` se elimina (su contenido va a `repository_favorites.go`). Archivos: `db.go`, `repository_progress.go` (nuevo), `repository_favorites.go` (nuevo).

- `type DB struct { /* opaco */ }` — ahora posee `*sql.DB` (de `abrirSQLite(dir)`, una única conexión compartida), `now func() time.Time` (reloj inyectable, `time.Now` por defecto) y `cerrado bool` bajo `sync.Mutex`. Ya no hay `dir`, `ruta`, `registros`, `indice`, `cargar`, `escribir`, `respaldar`, `borrar`, `reindexar` ni `mejorQue`.
- `func Open(dir string) (*DB, error)` — delega en `abrirSQLite(dir)` + `migrarEsquema` (T100): `dir == ""` ⇒ `ErrDirectorioVacio`; crea `dir` y `comfort_anime.db` con esquema v1; archivo corrupto ⇒ `.bak` + base limpia sin error. `Close` es idempotente, marca `cerrado` y llama a `cerrarSQLite(sqlDB)`; después `SaveProgress`/`GetProgress`/`DeleteAnime`/`DeleteProvider`/`Clear` devuelven `ErrCerrado` y `LastPerAnime` devuelve `[]models.WatchProgress{}` no nil.
- **Progreso** (mismas firmas que T22/T41):
  - `SaveProgress`: valida `AnimeID`/`EpisodeID`, normaliza (`NaN`/`±Inf` → 0 y recalcula `IsWatched` con `UmbralIsWatched`), sella `UpdatedAt` solo si viene 0, rellena `Provider` con `ProviderName()` si viene vacío y hace `INSERT ... ON CONFLICT(anime_id, episode_id) DO UPDATE` (conserva el `id` de primera inserción).
  - `GetProgress(animeID)`: `WHERE anime_id = ?` si hay filtro; `ORDER BY id ASC`; slice no nil.
  - `LastPerAnime()`: window function `ROW_NUMBER() OVER (PARTITION BY eff_provider, anime_id ORDER BY updated_at DESC, episode_number DESC, episode_id DESC)` con `eff_provider = CASE WHEN provider <> '' THEN provider WHEN instr(episode_id, ':') > 0 THEN substr(episode_id, 1, instr(episode_id, ':') - 1) ELSE '' END`; filtra `rn = 1` y ordena `updated_at DESC, eff_provider ASC, anime_id ASC`.
  - `DeleteAnime`/`DeleteProvider`/`Clear`: usan la misma expresión de proveedor efectivo y devuelven `int(res.RowsAffected())`; cerrado ⇒ `(0, ErrCerrado)`.
  - **Gotcha SQLite (importante para T102+)**: `current_time` es palabra clave (`CURRENT_TIME`) y en un `SELECT` sin comillas devuelve la hora (`"HH:MM:SS"`) en vez de la columna. Todas las consultas de `repository_progress.go` citan `"current_time"` (también en el `INSERT`/`ON CONFLICT`); el esquema de `migrations.go` no se tocó.
  - Helpers puros en `repository_progress.go`: `normalizar`, `esVisto`, `fino` (los mismos de T22); `escanearProgreso` centraliza el `Scan` de las 10 columnas.
- **Favoritos** (mismas firmas que T42 + `Close`):
  - `type Favorites struct { /* opaco */ }` — `sqlDB` compartido, `propietario bool`, `dueno *DB` (solo en solitario), `now func() time.Time` y `sync.Mutex`.
  - `func (d *DB) Favorites() *Favorites` — vista sobre la **misma** `*sql.DB` de `d`, con `propietario = false` y reloj ligado a `d.reloj()`; su `Close()` es no-op.
  - `func OpenFavorites(dir string) (*Favorites, error)` — abre su propio `*DB` (`Open(dir)`, `propietario = true`, `dueno = d`); `dir == ""` ⇒ `ErrDirectorioVacio`; `Close()` cierra ese `*DB` (idempotente) y es no-op si cuelga de `(*DB).Favorites()`. `f.now` sigue siendo inyectable en tests.
  - `Add`: exige `Provider`/`AnimeID` no vacíos (error `"el favorito necesita provider y anime_id"`), transacción corta: si existe `(provider, anime_id)` actualiza `title`/`cover_url` sin tocar `added_at` y devuelve `(false, nil)`; si no existe sella `AddedAt` con `f.reloj().Unix()` cuando viene 0 e inserta, devolviendo `(true, nil)`.
  - `Remove`: `DELETE ... WHERE provider = ? AND anime_id = ?` → `RowsAffected() > 0`; `Has`: `SELECT 1 ... LIMIT 1`; `List`: `ORDER BY added_at DESC, (provider || ':' || anime_id) ASC`, slice no nil.
  - Tabla SQLite `favorites` (`PRIMARY KEY (provider, anime_id)`), consultas 100 % parametrizadas.
- **Tests**: los 51 tests top-level de `internal/db` pasan sin añadir nombres nuevos (los 43 originales + 8 de T100); se adaptaron solo aserciones de archivo físico/JSON: `db_test.go` (`TestArchivoCorruptoSeRespaldadoYEmpiezaVacio`, `TestArchivoVacioYEInexistenteEmpiezanVacios`), `historial_reciente_test.go` (`escribirHistorialViejo` ahora inserta filas con `d.sqlDB.Exec` con `provider = ''`/`updated_at = 0`; subtest de no-op sobre `NombreArchivoDB`), `favoritos_test.go` (cleanup `Close` en `abrirFavoritos`, corrupción sobre `NombreArchivoDB`, persistencia/orden vía reapertura/`List`) y `internal/app/app_e2e_test.go` línea 1078 (`db.NombreArchivoDB`). Suite completa: **443 top-level / 731 con subtests** (sin cambio de recuento).

---

### T102 — db importador JSON a SQLite

Migración automática, única, idempotente y transaccional desde los archivos legados `historial.json` y `favoritos.json` hacia `comfort_anime.db` (T102). Archivos nuevos: `internal/db/importer.go` e `internal/db/importer_test.go`; `db.go` solo invoca el importador.

- **Constantes de paquete (no exportadas):** `claveMetaMigracionJSON = "json_migrated_v1"`, `nombreHistorialLegado = "historial.json"`, `nombreFavoritosLegado = "favoritos.json"` (reutiliza `sufijoRespaldo = ".bak"` de `db.go`).
- `func importarJSONLegado(sqlDB *sql.DB, dir string, ahora time.Time) error` (no exportada): invocada desde `Open(dir)` inmediatamente después de `abrirSQLite(dir)` (que ya ejecuta `migrarEsquema`); si falla, `Open` cierra `sqlDB` y devuelve el error.
  - **Bandera:** `SELECT value FROM app_meta WHERE key = ?` con `json_migrated_v1`; si `value == "true"` sale con `nil` sin tocar ningún JSON ni `.bak` (reimportar nunca).
  - **Arranque limpio:** si ninguno de los dos JSON existe (`os.IsNotExist`), inserta `json_migrated_v1 = 'true'` en `app_meta` con `updated_at = ahora.Unix()` y sale sin crear `.bak`.
  - **Lectura previa:** lee ambos archivos antes de abrir la transacción; un error real de E/S distinto de `os.IsNotExist` devuelve error sin marcar la bandera ni renombrar nada.
  - **Corruptos:** JSON inválido ⇒ ese archivo se renombra a `.bak` con `slog.Warn("archivo JSON legado corrupto respaldado durante migración", ...)` y se continúa con el otro; archivo vacío ⇒ 0 registros pero se respalda igualmente tras el commit.
  - **Saneamiento:** `WatchProgress` con `AnimeID`/`EpisodeID` vacíos se descarta con `slog.Warn`; los válidos pasan por `normalizar` (recalcula `IsWatched`) y conservan `Provider` y `UpdatedAt` tal cual (los legados v1.0/v1.1 mantienen `0`, para que `LastPerAnime` los deje al final). `Favorite` con `Provider`/`AnimeID` vacíos se descarta con `slog.Warn`.
  - **Transacción SQL única:** un `tx, err := sqlDB.Begin()` con sentencias preparadas (`tx.Prepare`, placeholders `?`) inserta `watch_progress` en el orden exacto del slice JSON con `ON CONFLICT(anime_id, episode_id) DO UPDATE` —citando `"current_time"` en columna y `excluded`, gotcha T101— conservando el `id` del primero; inserta `favorites` con `ON CONFLICT(provider, anime_id) DO UPDATE` (el último gana `title`/`cover_url`/`added_at`); y marca `json_migrated_v1 = 'true'` dentro de la misma transacción. Cualquier fallo ⇒ `_ = tx.Rollback()` y error sin renombrar válidos; dentro de la transacción solo se usa `tx` (pool `SetMaxOpenConns(1)`).
  - **Respaldo post-commit:** solo tras `tx.Commit() == nil` se renombra cada JSON válido/vacío a `<archivo>.bak` (sustituyendo un `.bak` previo para Windows). Un fallo de `os.Rename` solo registra `slog.Warn` (no es fatal); nunca se llama a `os.Remove` sobre los JSON originales.
- **Tests** (`internal/db/importer_test.go`, 8 top-level nuevos): `TestMigracionArranqueLimpioSinJSONMarcaBanderaSinBak`, `TestMigracionImportaHistorialYFavoritosYCreaBak`, `TestMigracionSoloHistorialSinFavoritos`, `TestMigracionSoloFavoritosSinHistorial`, `TestMigracionNoSeRepiteSiBanderaActiva`, `TestMigracionRollbackAnteFalloSQLNoRenombraJSON` (usa `abrirSQLite` directo y un trigger `BEFORE INSERT` de prueba), `TestMigracionToleranciaUnJSONCorruptoYOtroValido`, `TestMigracionJSONDuplicadosEInvalidosEditadosAMano`. `internal/db`: **51 → 59** top-level; suite completa: **443 → 451 top-level / 731 → 739 con subtests**.

---

### T103 — db caché persistente L2

Caché persistente L2 en SQLite sobre la tabla `http_cache` (`T103`). Archivos nuevos: `internal/db/repository_cache.go` e `internal/db/cache_sql_test.go`; `db.go` solo añade `Cache()` y la limpieza best-effort en `Open`. Respeta la **Regla General 9**: solo existen métodos tipados para Home y Detalle; no hay API genérica ni se persiste jamás `VideoSource`.

- `type CachedDetail struct` con campos `Detail models.AnimeDetail` (`json:"detail"`) y `Episodes []models.Episode` (`json:"episodes"`) — payload de una ficha de detalle completo.
- `type CacheStore struct { /* opaco */ }` — guarda referencia a `*DB`; comparte su única `*sql.DB`, su estado `cerrado` y su reloj `now` bajo `d.mu` (acceso serializado; dentro de transacciones solo se usa `tx`, y las lecturas con `QueryRow().Scan` cierran la fila antes de cualquier `Exec` para no bloquear el pool de 1 conexión).
- `func (d *DB) Cache() *CacheStore` — vista ligada a la misma conexión de `d` (en `db.go`). `Open(dir)` construye el `*DB` tras `importarJSONLegado` y llama a `d.Cache().PruneExpired()` best-effort: si falla solo `slog.Warn`, sin devolver error.
- **Claves canónicas y `kind`:** Home ⇒ `cache_key = "home:" + provider`, `kind = 'home'`, payload JSON de `[]models.HomeSection`; Detalle ⇒ `cache_key = "detail:" + provider + ":" + animeID`, `kind = 'detail'`, payload JSON de `CachedDetail`. Todas las consultas usan placeholders `?`.
- **Métodos y contrato:**
  - Cerrado (`ErrCerrado`): `GetHome`/`GetDetail` ⇒ `(cero, false, ErrCerrado)`; `SetHome`/`SetDetail`/`DeleteDetail` ⇒ `ErrCerrado`; `PruneExpired` ⇒ `(0, ErrCerrado)`.
  - `SetHome(provider, sections, ttl)`: exige `provider != ""` (error en español); `ttl <= 0` no guarda y devuelve `nil`; serializa y hace upsert `ON CONFLICT(cache_key) DO UPDATE SET payload, expires_at, updated_at` con `expires_at = now().Add(ttl).Unix()` y `updated_at = now().Unix()`.
  - `GetHome(provider)`: `SELECT payload, expires_at FROM http_cache WHERE cache_key = ? AND kind = 'home'`; `sql.ErrNoRows` ⇒ `(nil, false, nil)`; `now().Unix() >= expires_at` ⇒ borra la fila ahí mismo y devuelve `(nil, false, nil)`; JSON inválido ⇒ borra la fila, `slog.Warn` y devuelve `(nil, false, nil)`; si es válida devuelve el slice deserializado (copia independiente en memoria), `true, nil`.
  - `SetDetail(provider, animeID, detail, episodes, ttl)`: exige `provider != ""` y `animeID != ""` (error en español que nombra `provider` y `anime_id`); `ttl <= 0` no guarda y devuelve `nil`; upsert con `kind = 'detail'` igual que `SetHome`.
  - `GetDetail(provider, animeID)`: misma lectura, caducidad (borra y miss), tolerancia a JSON corrupto y copia limpia que `GetHome`; devuelve `CachedDetail`.
  - `DeleteDetail(provider, animeID)`: `DELETE FROM http_cache WHERE cache_key = ?`; `nil` aunque no existiera.
  - `PruneExpired()`: `DELETE FROM http_cache WHERE expires_at <= ?` con `now().Unix()`; devuelve `int(RowsAffected())`.
- **Tests** (`internal/db/cache_sql_test.go`, 8 top-level nuevos): `TestCacheSQLHomeGuardarLeerYCopiaIndependiente`, `TestCacheSQLHomeCaducaConRelojInyectadoYSeAutolimpia`, `TestCacheSQLHomePersisteTrasCerrarYReabrir`, `TestCacheSQLDetailGuardarLeerYDelete`, `TestCacheSQLPruneExpiredLimpiaAlReabrir`, `TestCacheSQLPayloadCorruptoDegradaAMissYBorraFila`, `TestCacheSQLOperacionesTrasCloseDevuelvenErrCerrado`, `TestCacheSQLConcurrenciaLecturaEscritura` (🔒 bajo `-race`). `internal/db`: **59 → 67** top-level; suite completa: **451 → 459 top-level / 739 → 747 con subtests**.

---

### T118c — db descartados SQLite v2 y DeleteEpisode

Porte del almacén de descartados («Continuar viendo») de JSON a SQLite (`comfort_anime.db`, esquema v2) sin cambiar firmas exportadas ni comportamiento, y regeneración de bindings Wails (`frontend/wailsjs/**` sin cambios). Archivos: `internal/db/migrations.go`, `internal/db/descartados.go` (conserva solo tipos `DescartadoRegistro`, `ClaveAnime` y helpers puros `claveDescartado`/`clavesValidas`), `internal/db/repository_descartados.go` (nuevo), `internal/app/nucleo.go` (apertura única `db.Open` → `n.descartados = almacen.Descartados()`). `importer.go` no se tocó (no se migra `continuar_descartados.json`).

- **Esquema v2 (`migrations.go`):** `const EsquemaActual = 2`. `esquemaV2` crea la tabla `continuar_descartados (provider, anime_id, dismissed_at, PRIMARY KEY (provider, anime_id))` con `CHECK (provider <> '')` y `CHECK (anime_id <> '')` más el índice `idx_continuar_descartados_dismissed_at (dismissed_at DESC, provider ASC, anime_id ASC)`. `migrarEsquema` aplica v0→v1→v2 o v1→v2 en transacciones separadas (`aplicarEsquemaV1` y `aplicarEsquemaV2`); `version > 2` devuelve error en español.
- **Repositorio (`repository_descartados.go`):**
  - `func (d *DB) Descartados() *Descartados` — vista sobre la misma `*sql.DB` y reloj `d.reloj()`; su `Close()` es no-op y consulta `d.cerrado` bajo `d.mu` (orden de locks: `Descartados.mu` → `DB.mu`).
  - `func OpenDescartados(dir string) (*Descartados, error)` — `dir == ""` ⇒ `ErrDirectorioVacio`; abre su propio `*DB` y es propietaria (`Close()` cierra la base, idempotente).
  - `Descartar(provider, animeID, dismissedAt) (bool, error)` — valida no vacíos, `0` sella con `reloj().Unix()`, re-descarte actualiza `dismissed_at` y devuelve `(false, nil)` (sin `UPDATE` si el sello no cambia); cerrado ⇒ `(false, ErrCerrado)`.
  - `DescartarClaves(claves, dismissedAt) (int, error)` — deduplica e ignora vacías, lote en una única transacción SQL, devuelve nuevas; cerrado ⇒ `(0, ErrCerrado)`.
  - `Restaurar(provider, animeID) (bool, error)` / `RestaurarClaves(claves) (int, error)` — deduplica e ignora vacías, lote en una única transacción SQL; cerrado ⇒ `ErrCerrado`.
  - `Vaciar() (int, error)` — borra todas las filas y devuelve `RowsAffected()`; cerrado ⇒ `(0, ErrCerrado)`.
  - `DescartadoEn(provider, animeID) (int64, bool)` — cerrado o no encontrada ⇒ `(0, false)`.
  - `Listar() []DescartadoRegistro` — nunca nil, copias, orden `dismissed_at DESC, provider ASC, anime_id ASC`; cerrado ⇒ slice vacío no nil.
- **`DeleteEpisode` (`repository_progress.go`, ya en T118b):** borra solo el episodio indicado usando la expresión `CASE` de proveedor efectivo; tests cubren borrado selectivo, inexistente, `ErrCerrado` y proveedor vacío legado (`TestDeleteEpisodeProveedorVacioDesdeEpisodeID`).
- **Tests nuevos (top-level, +4 sobre la línea base 496 → 500):** `TestMigracionV1AV2ConservaDatos` (`migrations_test.go`, +2 subtests de constraints en `TestConstraintsDeTablasSQLite`), `TestDescartadosCerradoDevuelveErrCerrado` y `TestDBDescartadosComparteConexionYCloseEsNoOp` (`descartados_test.go`), `TestDeleteEpisodeProveedorVacioDesdeEpisodeID` (`db_test.go`). Los tests de lote en `descartados_test.go` ahora validan atomicidad por rollback ante trigger SQLite.
