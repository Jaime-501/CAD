# Diagnóstico de integración `feature/tipo-historial` ↔ `origin/main` (T118a)

> **Alcance:** análisis de solo lectura para acoplar `origin/main` (v1.6.0 SQLite + v1.7.0 preparada: ventana `Frameless`, 6 temas, rediseño Home/Detalle/Reproductor) sobre la rama local `feature/tipo-historial` (serie local T99–T108: `models.Anime.Type`, separación «Continuar viendo» / «Historial», retirada del cajón) sin perder trabajo.
>
> Cada dato incluye el comando o `archivo:línea` que lo respalda; lo no verificado empíricamente se marca como *(inferencia)*.

---

## 1. Divergencia

Comandos ejecutados:

```bash
git rev-parse --abbrev-ref HEAD
git merge-base feature/tipo-historial origin/main
git rev-list --left-right --count feature/tipo-historial...origin/main
git log --oneline --no-decorate 6f0818f..origin/main
git show-ref --tags -d | tail -n 10
```

- **Rama activa:** `feature/tipo-historial`
- **Merge-base:** `6f0818f2f3e02a5ed8ccf318427f7b83f689ae5e` (etiqueta `v1.5.1`)
- **Commits desde el merge-base:**
  - `feature/tipo-historial` (izquierda): **24 commits**
  - `origin/main` (derecha): **20 commits**
- **Estado de etiquetas (tags):**
  - `v1.6.0` **sí está etiquetada** y apunta a `a7648ebf97a6984ba977c7278371c86d611010f5` (`chore(release): cerrar T105 y preparar v1.6.0`).
  - `v1.7.0` **NO está etiquetada** (`git tag -l` termina en `v1.6.0`), aunque `origin/main:wails.json` ya declara `"productVersion": "1.7.0"` y `origin/main:CHANGELOG.md` incluye la sección `## 1.7.0`.

### Lista de los 20 commits de `origin/main` (del más reciente al más antiguo)

| # | Hash | Mensaje |
|---:|---|---|
| 1 | `0426f5d` | `chore(release): cerrar T117 y preparar v1.7.0` |
| 2 | `c0e6ccf` | `test(ui): verificacion UI y auditoria AA en los 6 temas (T116)` |
| 3 | `bf8d5e0` | `feat(ui): tira compacta FilaSiguientes en reproductor (T115)` |
| 4 | `e7813a1` | `feat(ui): filtro SUB/DUB, dblclick en video y overlay pulido en reproductor (T114)` |
| 5 | `72d3e17` | `feat(ui): navegacion rapida por rangos de episodios y mejora visual de TarjetaEpisodio (T113)` |
| 6 | `9b41f15` | `feat(ui): VistaDetalle cinematografica con backdrop AA, esqueleto y CTA desktop (T112)` |
| 7 | `729113a` | `feat(ui): buscador y Home desktop Pro con campo unificado, Ctrl+K y CTAs (T111)` |
| 8 | `d1abc50` | `feat(ui): higiene semantica, Design System unificado y rail colapsado 60px (T110)` |
| 9 | `6e646fe` | `feat(temas): agregar motor de 6 temas y popover SelectorTema (T108, T109)` |
| 10 | `89954d6` | `feat(ventana): agregar BarraTitulo frameless y ajuste sticky (T107)` |
| 11 | `5019af3` | `feat(ventana): configurar ventana frameless, envoltorios en api.ts y modulo ventana_nativa (T106)` |
| 12 | `3596bcd` | `docs(plan): agregar plan v1.7.0 y tareas atomicas T106-T117` |
| 13 | `a7648eb` | `chore(release): cerrar T105 y preparar v1.6.0` *(tag `v1.6.0`)* |
| 14 | `89a3778` | `feat(app): integrar SQLite unico y cache L2 en el nucleo (T104)` |
| 15 | `a829b66` | `feat(db): cache persistente L2 en SQLite (T103)` |
| 16 | `444cd7e` | `feat(db): importador transaccional JSON a SQLite (T102)` |
| 17 | `a4a049d` | `feat(db): repositorios SQLite de watch_progress y favorites (T101)` |
| 18 | `12a679f` | `feat(db): base SQLite con PRAGMAs, corrupcion y migraciones (T100)` |
| 19 | `f625a04` | `chore(deps): anadir modernc.org/sqlite puro sin CGO (T99)` |
| 20 | `c1ec3de` | `docs(tareas): plan v1.6.0 y fichas T99-T105 para migración JSON a SQLite` |

---

## 2. Simulación sin efectos (`git merge-tree`)

Comando ejecutado (no modifica índice ni worktree):

```bash
git merge-tree --write-tree --name-only feature/tipo-historial origin/main
```

Resultado: **30 archivos en conflicto** (`CONFLICT (content)` o `CONFLICT (add/add)`).

### Tabla de archivos en conflicto agrupados

| Grupo | Archivo | Tipo de conflicto | Motivo resumido |
|---|---|---|---|
| **Go (2)** | `internal/db/db.go` | `content` | `main` sustituye JSON por SQLite (`Open`, `Close`, `Cache`); local añade `DeleteEpisode` sobre JSON. |
| | `internal/app/nucleo.go` | `content` | `main` añade `cacheSQL` y abre una conexión única `db.Open` → `Favorites()`/`Cache()`; local añade `descartados`, `ErrDescartadosNoDisponible`, filtro en `HistorialReciente` y purga en `BorrarHistorialTodo`. |
| **Frontend (7)** | `frontend/src/App.svelte` | `content` | `main` integra `BarraTitulo`, `inicializarTema`, `--titlebar-offset` y conserva el cajón; local retira el cajón (`drawerOpen`/`cajonAbierto`/`inert`) y monta `BarraLateral` solo en escritorio. |
| | `frontend/src/BarraLateral.svelte` | `content` | `main` añade rail colapsado `60 px`, `--titlebar-offset`, `<Icono>` y conserva cajón/borrado real; local retira el cajón y cambia acciones a `descartarContinuar`. |
| | `frontend/src/GridFavoritos.svelte` | `content` | `main` añade botón CTA «Explorar novedades» en estado vacío (T111); local añade `type: ''` al literal `models.Anime` (T102). |
| | `frontend/src/TarjetaAnime.svelte` | `content` | `main` envuelve portada en `.portada` con `alt=""` y píldora `.play-hover` abajo-derecha (T110/T111); local añade `<Insignia>` `.tipo` arriba-derecha (T102). |
| | `frontend/src/TarjetaHistorial.svelte` | `content` | `main` migra tokens/icono `<Icono nombre="cerrar">` y mantiene `:global(.cajon)`; local cambia `aria-label` a «Quitar de Continuar viendo» y elimina `:global(.cajon)`. |
| | `frontend/src/VistaInicio.svelte` | `content` | `main` actualiza estilos/iconos (`--fav`, `<Icono nombre="refrescar">`, `--ring`) con 2 pestañas; local añade 3.ª pestaña `#pestana-historial` / `#panel-historial` (`VistaHistorial`). |
| | `frontend/src/api.ts` | `content` | `main` añade 7 envoltorios de ventana nativa (T106); local añade 4 métodos de historial/descartes (T106). |
| **Bindings (0)** | *(ningún conflicto git)* | — | `origin/main` no tocó `app.go` ni `frontend/wailsjs/**`. Sin embargo, tras integrar hay que **verificar/regenerar** `wailsjs` (T118c) por higiene de compilación y coherencia con Go 1.25 / Wails v2.16.0. |
| **Scripts UI (2)** | `docs/investigacion/ui/verificar_ui.mjs` | `content` | `main` añade `CHROME_PATH`, modo `temas`, caso `M` en `pantallacompleta` y selectores T110–T116 (y cambió saltos de línea a CRLF); local añade modo `historial` y adapta `shell`/`continuar`/`cta`/`favoritos`/`estados` al cajón retirado (T107b). |
| | `docs/investigacion/ui/a11y_auditoria.mjs` | `content` | `main` añade `A11Y_THEME`, `CHROME_PATH`, `bodyBg` dinámico y anillos multi-tema (conserva cajón); local sustituye cajón por `abrirHistorial`/`auditarHistorialFoco` y `probarToast` en fila móvil/lateral. |
| **Docs y config (7)** | `AGENTS.md` | `content` | Divergencia de estado (v1.7.0 vs v1.6.0 local), 16 vs 20 métodos, SQLite vs JSON, cajón vs Historial. |
| | `CHANGELOG.md` | `content` | `main` tiene `1.6.0` (SQLite) y `1.7.0` (Frameless/temas); local tiene `1.6.0` (Tipo/Historial). |
| | `PROGRESO.md` | `content` | Numeración divergente T99–T117 vs T99–T108. |
| | `docs/DESARROLLO.md` | `content` | Comandos y arquitectura de ambas ramas. |
| | `docs/PROGRESO_v1.6.md` | `add/add` | Dos historiales distintos con el mismo nombre (SQLite en `main` vs Tipo/Historial en local). |
| | `docs/firmas/app.md` | `content` | Firmas de caché L2 en `main` vs 4 métodos de Continuar/Historial en local. |
| | `docs/firmas/db.md` | `content` | API SQLite de `main` vs `Descartados`/`DeleteEpisode` JSON en local. |
| | `wails.json` | `content` | `"productVersion": "1.7.0"` (`main`) vs `"1.6.0"` (local). |
| **Tareas (12)** | `tareas/00_REGLAS.md` | `content` | Layout de `internal/db/` y `frontend/src/` en ambas ramas. |
| | `tareas/archivo/T99.md` … `T108.md` (10 archivos) | `add/add` | Colisión exacta de numeración: en `main` son SQLite + Frameless/temas; en local son `tactiles`, `Type` e Historial. |

### Conflictos semánticos / silenciosos (NO reportados por `git merge-tree`, rotura real)

Detectados comparando `git diff --name-status 6f0818f..origin/main` frente a `git diff --name-status 6f0818f..feature/tipo-historial`:

1. **`frontend/src/Chip.svelte` (CRÍTICO):** borrado en `feature/tipo-historial` (T108, código muerto) y **no modificado** en `origin/main`, pero **importado y usado** en `origin/main:frontend/src/VistaDetalle.svelte:31,512` (T113: chips de rangos de episodios `1 – 50`). Un `git merge` estándar lo dejaría borrado y rompería `npm run check`/`build`. **Hay que restaurarlo.**
2. **`internal/db/db_test.go`:** `git merge-tree` lo auto-mergea sin conflicto textual, pero los 3 tests añadidos en local para `DeleteEpisode` conviven con los cambios SQLite de `main` (hay que revisar compilación y añadir `DeleteEpisode` en `repository_progress.go`).
3. **`internal/db/descartados.go` y `descartados_test.go`:** no chocan con ningún archivo de `main`, pero quedarían como persistencia JSON aislada junto a `comfort_anime.db` (SQLite) hasta portarlos a tabla SQLite.
4. **`docs/investigacion/ui/verif_t107/*.json` (4 archivos):** artefactos de verificación commiteados en `feature/tipo-historial` (5 659 líneas); valorar retirarlos al cerrar la integración.

---

## 3. Persistencia en `origin/main` vs rama local y diseño SQLite para `descartados`

### 3.1 API real de `internal/db` en `origin/main`

Verificado en `origin/main:internal/db/{sqlite.go,migrations.go,db.go,repository_progress.go,repository_favorites.go,repository_cache.go,importer.go}`:

- **Motor y conexión (`sqlite.go`):** `modernc.org/sqlite` v1.59.0 (Go puro, sin CGO), archivo `NombreArchivoDB = "comfort_anime.db"` (`sqlite.go:15`).
  - DSN (`sqlite.go:80-88`): `_pragma=journal_mode(WAL)`, `_pragma=synchronous(NORMAL)`, `_pragma=foreign_keys(1)`, `_pragma=busy_timeout(5000)`, `_txlock=immediate`.
  - Pool serializado: `SetMaxOpenConns(1)`, `SetMaxIdleConns(1)` (`sqlite.go:73-74`).
  - Salud y corrupción: `PRAGMA quick_check(1)` (`sqlite.go:93`); ante `SQLITE_NOTADB`/`SQLITE_CORRUPT`, cierra, mueve `comfort_anime.db` + `-wal`/`-shm` a `.bak` con `slog.Warn` y recrea base limpia sin error (`sqlite.go:46-64`).
  - Cierre (`sqlite.go:142-148`): `PRAGMA wal_checkpoint(TRUNCATE)` best-effort + `sqlDB.Close()`.
- **Esquema y migraciones (`migrations.go`):**
  - Constante `EsquemaActual = 1` (`migrations.go:9`).
  - Tablas v1 (`migrations.go:13-54`): `app_meta`, `watch_progress` (nota: columna `"current_time"` siempre citada por ser palabra reservada SQLite), `favorites`, `http_cache` + 4 índices.
  - `migrarEsquema(sqlDB)` (`migrations.go:60-72`): lee `PRAGMA user_version`; falla en español si `version > EsquemaActual`; si `version < 1`, llama a `aplicarEsquemaV1(sqlDB)` en una única transacción que termina con `PRAGMA user_version = 1;`.
- **Ciclo de vida y repositorios:**
  - `Open(dir string) (*DB, error)` (`db.go:60-76`): llama `abrirSQLite(dir)` → `importarJSONLegado(sqlDB, dir, time.Now())` → `d.Cache().PruneExpired()` best-effort. `dir == ""` ⇒ `ErrDirectorioVacio`.
  - `(*DB).Close() error` (`db.go:95-103`): idempotente, fija `d.cerrado = true` y llama `cerrarSQLite(d.sqlDB)`.
  - Progreso (`repository_progress.go`): `SaveProgress`, `GetProgress`, `LastPerAnime` (SQL con `ROW_NUMBER() OVER (PARTITION BY eff_provider, anime_id ORDER BY updated_at DESC, episode_number DESC, episode_id DESC)`), `DeleteAnime`, `DeleteProvider`, `Clear`. **No tiene `DeleteEpisode`.**
  - Favoritos (`repository_favorites.go`): `(*DB).Favorites() *Favorites` comparte `*sql.DB` y `d.reloj()` (`Close()` es no-op); `OpenFavorites(dir)` abre su propia `*DB` y sí la cierra en `Close()`. Métodos: `Add`, `Remove`, `Has`, `List`.
  - Caché L2 (`repository_cache.go`): `(*DB).Cache() *CacheStore` sobre la misma conexión.
- **Apertura en `internal/app/nucleo.go` (`origin/main:internal/app/nucleo.go:255-275`):**
  - `Arrancar` hace una **única llamada** a `db.Open(n.rutaHistorial)` y asigna `n.historial = almacen`, `n.favoritos = almacen.Favorites()`, `n.cacheSQL = almacen.Cache()`.
  - `Cerrar` (`nucleo.go:283-299`) solo necesita llamar a `h.Close()`, lo que vacía el WAL y cierra la conexión compartida.
- **Patrón de tests (`migrations_test.go`, `db_test.go`, `favoritos_test.go`):**
  - `t.TempDir()`, helper `abrirSQLitePrueba(t, dir)` con `t.Cleanup(cerrarSQLite)`, reloj inyectable `now func() time.Time` en `DB`/`Favorites`, comprobación de PRAGMAs, corrupción `.bak`, concurrencia con `-race` y `CGO_ENABLED=0`.

### 3.2 Comparación con la rama local (`internal/db/descartados.go` y `DeleteEpisode`)

| Aspecto | Rama local (T104) | `origin/main` (T100–T104) |
|---|---|---|
| Almacén de descartados | `continuar_descartados.json` independiente, escritura atómica + `.bak`, sin `Close()`, contador interno `escrituras` para tests (`descartados.go:44-57`) | No existe |
| `DB.DeleteEpisode` | En `internal/db/db.go:248-252`, compara `AnimeID`, `EpisodeID` y `ProviderName()` | No existe |
| Apertura en `Nucleo.Arrancar` | 3 aperturas separadas (`db.Open`, `db.OpenFavorites`, `db.OpenDescartados`) | 1 sola apertura (`db.Open`) + vistas compartidas (`Favorites()`, `Cache()`) |

### 3.3 Diseño propuesto para portar `Descartados` y `DeleteEpisode` a SQLite

1. **Tabla y migración `user_version 1 → 2` (`internal/db/migrations.go`):**
   - Subir `const EsquemaActual = 2`.
   - Definir `esquemaV2`:
     ```sql
     CREATE TABLE IF NOT EXISTS continuar_descartados (
         provider     TEXT    NOT NULL CHECK (provider <> ''),
         anime_id     TEXT    NOT NULL CHECK (anime_id <> ''),
         dismissed_at INTEGER NOT NULL DEFAULT 0,
         PRIMARY KEY (provider, anime_id)
     );
     CREATE INDEX IF NOT EXISTS idx_continuar_descartados_dismissed_at
         ON continuar_descartados (dismissed_at DESC, provider ASC, anime_id ASC);
     ```
   - En `migrarEsquema(sqlDB)`:
     - Si `version < 1`: `aplicarEsquemaV1(sqlDB)` (`user_version = 1`).
     - Si `version < 2`: `aplicarEsquemaV2(sqlDB)` en una única transacción que ejecuta `esquemaV2` y fija `PRAGMA user_version = 2;`.
   - Así una instalación nueva (v0) aplica v1 → v2, y una instalación existente de v1.6.0/v1.7.0 (v1) migra limpiamente a v2 sin pérdida de datos.

2. **Repositorio `internal/db/repository_descartados.go` (sustituye la persistencia JSON de `descartados.go` manteniendo exactamente las mismas firmas exportadas):**
   - Tipos intactos: `DescartadoRegistro`, `ClaveAnime`, `Descartados`.
   - Constructores siguiendo el patrón exacto de `Favorites` (`repository_favorites.go:25-60`):
     - `(*DB).Descartados() *Descartados`: vista sobre la misma `*sql.DB` y reloj `d.reloj()`, con `Close()` no-op. En `Nucleo.Arrancar` se asigna `n.descartados = almacen.Descartados()` sin abrir una segunda conexión.
     - `OpenDescartados(dir string) (*Descartados, error)`: `dir == ""` ⇒ `ErrDirectorioVacio`; llama `Open(dir)`, devuelve vista propietaria (`dueno`, `propietario: true`) con `Close()` que cierra `d.Close()` (para compatibilidad con los tests existentes de T104 y usos aislados).
   - Semántica idéntica método a método:
     - **`Descartar(provider, animeID string, dismissedAt int64) (bool, error)`**: valida `provider == "" || animeID == ""`; si `dismissedAt == 0` sella con `d.reloj().Unix()`. Dentro de una transacción `Begin()`/`Commit()`: comprueba si existe `(provider, anime_id)`:
       - Si no existe: `INSERT INTO continuar_descartados (provider, anime_id, dismissed_at) VALUES (?, ?, ?)` → devuelve `(true, nil)`.
       - Si existe: si `actual == dismissedAt` no hace `UPDATE` y devuelve `(false, nil)`; si difiere, `UPDATE continuar_descartados SET dismissed_at = ? WHERE provider = ? AND anime_id = ?` → devuelve `(false, nil)`.
     - **`DescartarClaves(claves []ClaveAnime, dismissedAt int64) (int, error)`**: filtra/deduplica con `clavesValidas(claves)`; si vacío ⇒ `(0, nil)` sin abrir transacción; si `dismissedAt == 0` sella con `d.reloj().Unix()`. Ejecuta todo el lote dentro de **una única transacción SQL**, contando cuántas claves fueron `INSERT` (nuevas) y actualizando `dismissed_at` de las existentes cuando cambia.
     - **`Restaurar(provider, animeID string) (bool, error)`**: delega en `RestaurarClaves([]ClaveAnime{{Provider: provider, AnimeID: animeID}})`.
     - **`RestaurarClaves(claves []ClaveAnime) (int, error)`**: filtra/deduplica con `clavesValidas`; si vacío ⇒ `(0, nil)`. Ejecuta `DELETE FROM continuar_descartados WHERE provider = ? AND anime_id = ?` en **una única transacción** sumando `RowsAffected()`.
     - **`Vaciar() (int, error)`**: `DELETE FROM continuar_descartados` y devuelve `int(RowsAffected())`.
     - **`DescartadoEn(provider, animeID string) (int64, bool)`**: `SELECT dismissed_at FROM continuar_descartados WHERE provider = ? AND anime_id = ? LIMIT 1`; `sql.ErrNoRows` o error ⇒ `(0, false)`.
     - **`Listar() []DescartadoRegistro`**: `SELECT provider, anime_id, dismissed_at FROM continuar_descartados ORDER BY dismissed_at DESC, provider ASC, anime_id ASC`; devuelve slice no-nil (`make(..., 0)`).
   - **Adaptación menor en `descartados_test.go`**: el contador interno `escrituras` (usado para probar "1 escritura atómica por lote" en JSON) puede mantenerse contando transacciones confirmadas (`tx.Commit()`) o sustituirse por aserciones de atomicidad/estado en SQLite; además los tests que usen `OpenDescartados(dir)` deben llamar `t.Cleanup(func() { _ = d.Close() })` para no dejar locks abiertos en Windows sobre `t.TempDir()`.

3. **`DeleteEpisode` en `internal/db/repository_progress.go`:**
   - Añadir `func (d *DB) DeleteEpisode(provider, animeID, episodeID string) (int, error)` con el mismo `CASE` de proveedor efectivo que `DeleteAnime`/`DeleteProvider` (`repository_progress.go:180-191`):
     ```sql
     DELETE FROM watch_progress
     WHERE anime_id = ?
       AND episode_id = ?
       AND (CASE
                WHEN provider <> '' THEN provider
                WHEN instr(episode_id, ':') > 0 THEN substr(episode_id, 1, instr(episode_id, ':') - 1)
                ELSE ''
            END) = ?
     ```
   - Respeta `d.cerrado` ⇒ `(0, ErrCerrado)`, devuelve `int(RowsAffected())` (0 si no existe, sin error).

4. **¿Debe `importer.go` (migración JSON → SQLite) contemplar `continuar_descartados.json`?**
   - **Recomendación: NO.** `feature/tipo-historial` nunca se publicó ni se etiquetó, por lo que `continuar_descartados.json` **no existe en instalaciones reales** (usuarios de v1.4.0 o v1.6.0). Además, en usuarios que ya actualizaron a v1.6.0, `app_meta['json_migrated_v1']` ya vale `'true'` y `importarJSONLegado` sale inmediatamente (`importer.go:39-42`), así que añadirlo ahí no correría salvo creando una segunda clave `app_meta`. Queda registrado en §9 como decisión abierta menor por si el autor quiere conservar datos de desarrollo propios.

---

## 4. Go / Wails (`app.go`, `internal/app`, `internal/models`, `internal/scraper`)

Verificado con `grep -n "^func (a \*App)" app.go` y `git show origin/main:app.go | grep -n "^func (a \*App)"`:

- **Métodos en `app.go`:**
  - `feature/tipo-historial`: **20 métodos de negocio** (23 `func (a *App)` contando `startup`, `shutdown`, `contexto`).
  - `origin/main`: **16 métodos de negocio** (19 `func (a *App)`).
- **Colisiones de nombres o firmas:** **ninguna (0).** Los 4 métodos nuevos de nuestra rama no existen en `origin/main`:
  - `GetHistorialCompleto() ([]models.WatchProgress, error)` (`app.go:198`)
  - `DescartarContinuarClaves(claves []models.ContinuarClave) (int, error)` (`app.go:206`)
  - `RestaurarContinuarClaves(claves []models.ContinuarClave) (int, error)` (`app.go:212`)
  - `BorrarProgresoEpisodio(provider, animeID, episodeID string) (int, error)` (`app.go:237`)
- **Cambios en `HistorialReciente` / `LastPerAnime` / `Retomar`:**
  - `Nucleo.HistorialReciente` (`origin/main:internal/app/nucleo.go:555-561`): **sin cambios** en `main` (devuelve `h.LastPerAnime(), nil`). Al integrar, conserva el filtro de nuestra rama `filtrarContinuar(h.LastPerAnime(), n.descartadosAbierto())`.
  - `DB.LastPerAnime` (`origin/main:internal/db/repository_progress.go:130-169`): reescrito en SQL con `ROW_NUMBER()` sobre `eff_provider`, preservando el contrato exacto (orden `updated_at DESC, eff_provider ASC, anime_id ASC`, nunca `nil`, cerrado ⇒ vacío).
  - `Nucleo.Retomar` y `Nucleo.SiguienteEpisodio` (`internal/app/retomar.go`): **0 líneas cambiadas** en `origin/main`; siguen leyendo `LastPerAnime()` directamente (C4 intacta).
  - `Nucleo.BorrarHistorialTodo` (`origin/main:internal/app/nucleo.go:598-604`): sin cambios en `main`; al integrar conserva la purga de descartes (`d.Vaciar()`) tras `h.Clear()`.
- **Interacción de `models.Anime.Type` (T101) con la caché L2 (`http_cache`, T103/T104):**
  - `origin/main` no tocó `internal/models/` ni `internal/scraper/`, así que `Type`, `NormalizeType` y los parsers de JKAnime/AnimeAV1 se fusionan limpios.
  - Si una base existente tiene filas en `http_cache` de v1.6.0/v1.7.0 (JSON sin clave `"type"`), `encoding/json` las deserializa con `Type: ""` sin error hasta que caduquen (TTL 10 min). *(Verificado por contrato de `encoding/json` y `repository_cache.go`.)*

---

## 5. Frontend: mapa de cambios, convivencia y temas

### 5.1 Componentes tocados por ambos lados o con interacción semántica

| Archivo | Qué aporta `origin/main` (v1.7.0) | Qué aporta `feature/tipo-historial` (T99–T108) | Riesgo | Resolución recomendada |
|---|---|---|---|---|
| `App.svelte` | `BarraTitulo`, `inicializarTema()`, `--titlebar-offset`, `enPantallaCompleta`, conserva cajón (`drawerOpen`/`cajonAbierto`/`inert`) | Retira cajón (`drawerOpen`, `cajonAbierto`, `inert`, `enfocarHistorialBarra`), monta `BarraLateral` solo en escritorio (`!$isNarrow`), `irAHistorial()` fija `pestanaHome='historial'` y llama `cargarHistorialCompleto()` | **Alto** | Tomar estructura de `BarraTitulo` + `inicializarTema` + `--titlebar-offset` de `main` y mantener la retirada del cajón + `irAHistorial()` de local. |
| `BarraLateral.svelte` | Rail colapsado de `60 px` (`.rail`, `.rail-item` con portadas de `$historial.slice(0, 8)`), `top: var(--titlebar-offset, 0px)`, `<Icono>`, contador total, conserva cajón y borrado real | Retira modo cajón (`cajon`, `fondo-cajon`, `onCerrarCajon`), solo escritorio; ✕ / papelera / «Quitar todo» pasan a `descartarContinuar` (sin confirmación de 6 s) | **Alto** | Mantener rail `60 px`, `--titlebar-offset`, `<Icono>` y estilos de `main`, sobre el comportamiento solo-escritorio + descarte de Continuar de local. |
| `VistaInicio.svelte` | `<Icono nombre="refrescar">`, `--fav` en estrella, `--ring` en foco, 2 pestañas (`descubrir`/`favoritos`) | 3.ª pestaña `#pestana-historial` / `#panel-historial` (`VistaHistorial`), navegación por teclado de 3 pestañas, carga reactiva de historial | **Medio** | Fusionar los tokens/iconos de `main` con la 3.ª pestaña `#pestana-historial` / `#panel-historial` de local. |
| `TarjetaAnime.svelte` | Envoltorio `.portada` (`alt=""`, zoom hover) + píldora `.play-hover` (abajo-derecha) | `<Insignia tono="neutro">` `.tipo` (arriba-derecha) con `etiquetaTipoTarjeta(anime.type ?? '')` | **Bajo** | Combinar ambos: `.etiqueta` (arriba-izq), `.tipo` (arriba-der) y `.play-hover` (abajo-der) no se solapan. |
| `TarjetaHistorial.svelte` | `<Icono nombre="cerrar">`, tokens `--surface-card`/`--border-width`/`--ring`, mantiene `:global(.cajon)` | `aria-label="Quitar de Continuar viendo …"`, elimina `:global(.cajon)` | **Bajo** | Tomar tokens/`<Icono>` de `main` + `aria-label` y retirada de `:global(.cajon)` de local. |
| `GridFavoritos.svelte` | Botón CTA «Explorar novedades» en estado vacío (`pestanaHome.set('descubrir')`) | Campo `type: ''` obligatorio en `aAnime()` (`models.Anime.type`) | **Bajo** | Conservar ambos (1 línea + CTA). |
| `api.ts` | 7 envoltorios de ventana nativa (`ventanaMinimizar`, `ventanaAlternarMaximizar`, `esVentanaMaximizada`, `ventanaSiempreEncima`, `ventanaCerrar`, `ventanaTemaNativo`, `ventanaColorFondo`) | 4 métodos Wails (`getHistorialCompleto`, `descartarContinuarClaves`, `restaurarContinuarClaves`, `borrarProgresoEpisodio`) | **Bajo** | Unión limpia de ambos bloques; mantener P4 (`grep -rn wailsjs frontend/src` = solo `api.ts`). |
| `Chip.svelte` *(silencioso)* | **Usado** en `VistaDetalle.svelte:31,512` (T113, chips de rangos de episodios) | **Eliminado** en T108 como código muerto | **Crítico** | **Restaurar `Chip.svelte`** desde `origin/main` (o merge-base). |
| `BarraInferior.svelte` *(solo local)* | Intacto en `main` | Elimina `enfocarHistorial`/`botonHistorial`, 4 destinos incluyendo `historial` | **Bajo** | Conservar versión local; usa 100 % tokens CSS (ver §5.3). |
| `FilaContinuar.svelte` / `TarjetaContinuar.svelte` *(solo local)* | Intactos en `main` | Botón ✕ de 44×44 siempre visible que llama a `descartarContinuar` | **Bajo** | Conservar versión local; verificar contraste del ✕ en los 6 temas. |
| `ui.ts` *(solo local)* | Intacto en `main` | `pestanaHome` incluye `'historial'`; `drawerOpen` eliminado | **Bajo** | Conservar versión local. |
| `historial.ts` *(solo local)* | Intacto en `main` | `descartarContinuar`, `historialCompleto`, `agruparPorSerie`, `borrarEpisodio`, `seleccionDeEpisodio`, limpieza de `borrarProveedor` | **Bajo** | Conservar versión local. |
| `style.css` *(solo main)* | Motor de 6 temas (`[data-theme=...]`), `--titlebar-h`, `--surface-titlebar`, `--fav`, fixes AA T116 | Intacto en local | **Bajo** | Conservar versión de `main`; auditar contraste de `VistaHistorial`/`TarjetaSerieHistorial` en los 6 temas. |
| `VistaHistorial.svelte` / `TarjetaSerieHistorial.svelte` *(solo local)* | No existen en `main` | Vista completa de historial agrupado por serie | **Bajo** | Conservar; usan tokens semánticos (`--surface-card`, `--border`, `--text-1`, `--text-3`, `--ring`, `--tap`). Revisar `.confirmar-si` (`--danger` + `--on-brand`) en temas claros/oscuros. |

### 5.2 Convivencia de la vista Historial con Home "desktop Pro" y el rail de 60 px

- **Home "desktop Pro" (`>= 900 px`):** `VistaBusqueda.svelte` (T111) pinta el campo de búsqueda unificado (`Ctrl+K`/`/`, lupa interna, 44–48 px) arriba y debajo renderiza `VistaInicio.svelte`. Las 3 pestañas de `VistaInicio` (`Descubrir`, `★ Favoritos (N)`, `Historial`) conviven sin conflicto de espacio ni de teclado bajo ese buscador.
- **Rail colapsado de 60 px (`BarraLateral.svelte`, T110):** en escritorio, `BarraLateral` muestra `$historial` tanto expandida (300 px) como contraída (60 px, hasta 8 mini-fichas `.rail-item`). Al integrar, `$historial` es el listado de **«Continuar viendo» filtrado** (descartable), mientras que el historial completo vive en la pestaña `#panel-historial`. La separación semántica se mantiene íntegra:
  - Barra lateral (300 px / 60 px) y fila móvil = «Continuar viendo» (retomar rápido y descartar).
  - Pestaña «Historial» (escritorio) / destino «Historial» en `BarraInferior` (móvil) = historial completo con borrado real por episodio/serie/todo.
- **Ajuste sticky de `BarraTitulo`:** `BarraLateral.svelte` mantiene `top: var(--titlebar-offset, 0px)` y `height: calc(100vh - var(--titlebar-offset, 0px))` de T107.

### 5.3 Compatibilidad de `BarraInferior` y cajón retirado con los 6 temas

- **`BarraInferior.svelte`:** sus estilos (`BarraInferior.svelte:76-120`) usan exclusivamente tokens de `style.css` (`--surface-panel`, `--border`, `--sh-card`, `--text-3`, `--brand-400`, `--bar-h`, `--sab`, `--tap`), sin colores fijos. Hereda automáticamente los 6 temas (`esmeralda`, `cyberpunk`, `cute`, `cinnamoroll`, `pixelart`, `solido`).
- **`SelectorTema` en modo estrecho (`< 900 px`):** en `origin/main`, `SelectorTema` vive dentro de `BarraTitulo.svelte:72` (visible siempre que haya puente Wails y no esté en fullscreen, también en `< 900 px`) y como respaldo en `VistaBusqueda.svelte:137` cuando `!puente`. **No depende del cajón retirado**, así que retirar el cajón no rompe el acceso al selector de temas.

---

## 6. Scripts de UI (`verificar_ui.mjs` y `a11y_auditoria.mjs`)

### 6.1 Recuento real de modos (verificado con `grep -n "modo === "`)

- **`feature/tipo-historial` (`verificar_ui.mjs:7733-8315`):** **21 modos** = `capturar` (por defecto) + **20 ramas** (`comparar`, `pixel`, `tactiles`, `shell`, `cabecera`, `buscador`, `filas`, `continuar`, `busqueda`, `ficha`, `cta`, `episodios`, `orden`, `reproductor`, `siguiente`, `pantallacompleta`, `estados`, `favoritos`, `historial`, `rendimiento`).
- **`origin/main` (`verificar_ui.mjs:7280-7844`):** **21 modos** = `capturar` (por defecto) + **20 ramas** (las mismas 19 base + `temas`; sin `historial`).
- **Tras integrar ambos:** **22 modos** (`capturar` + 21 ramas: incluye tanto `historial` como `temas`).

### 6.2 Qué cambió `origin/main` en los scripts (T116)

Verificado con `git diff -w 6f0818f..origin/main -- docs/investigacion/ui/`:

- **`verificar_ui.mjs`:**
  1. `LAUNCH_OPTS` (`process.env.CHROME_PATH`) en todas las llamadas a `chromium.launch(...)`.
  2. `cabecera`: añade `titlebarH` (`.barra-titulo`) a `MEDIR_CABECERA` y tolera `tbH + 2` en la posición sticky.
  3. `buscador`: actualiza aserciones al campo unificado T111 (`lupa dentro del campo`, `sin ✕ sin texto`, altura `44–48 px` en escritorio en lugar de `38 px`).
  4. `cta`: cambia `main.contenedor` → `.contenedor` (T110 retiró el `<main>` anidado) y `.ficha .continuar` → `.ficha .acciones-ficha` + `.btn` (T112).
  5. `orden`: cambia `.continuar` → `.acciones-ficha .btn` (T112).
  6. `pantallacompleta`: añade espera a `aria-pressed === 'false'` y **caso `M`** (`dblclick` sobre `.marco video.video` → `.marco` en fullscreen, T114).
  7. Nuevo modo **`temas`** (T116): valida los 6 temas (incluyendo `solido` oscuro `#6366f1` y claro `#facc15`), persistencia en `localStorage`, contraste AA del acento y fondo oscuro de `.marco`.
- **`a11y_auditoria.mjs`:**
  1. Variables `A11Y_THEME` y `CHROME_PATH`.
  2. `fondoDe()` usa `getComputedStyle(document.body).backgroundColor` como base en lugar del `#090d16` fijo (necesario para temas claros `cute` y `cinnamoroll`).
  3. `recorrerFoco()` amplía la detección del anillo de foco a las paletas de los 6 temas.
  4. Conserva el flujo antiguo del cajón (`abrirCajon`, `cerrarCajon`, `auditarCajonFoco`, `.barra.cajon`).

### 6.3 Qué selectores de nuestra rama romperá el rediseño de `origin/main`

| Script / Modo | Selector o expectativa local | Qué cambia en `origin/main` | Acción al integrar |
|---|---|---|---|
| `verificar_ui.mjs` · `cta` | `main.contenedor` (`:2828`), `.ficha .continuar` (`:2829,2949,2953`) | T110 quitó `<main>` anidado (`.contenedor`); T112 sustituyó `.continuar` por `.acciones-ficha .btn` | Tomar los selectores de `main` + conservar paso F sin cajón de T107b. |
| `verificar_ui.mjs` · `orden` | `.continuar` (`:3574`) | T112 usa `.acciones-ficha .btn` | Tomar cambio de `main`. |
| `verificar_ui.mjs` · `buscador` | `sin lupa`, alturas `38 px` en escritorio | T111 lupa dentro del campo y `44–48 px` | Tomar cambio de `main` + conservar locator `#panel-favoritos > h2` de T107b. |
| `verificar_ui.mjs` · `cabecera` | `abs(y - satPx) <= 2` | T107 añade `.barra-titulo` (`titlebarH = 36 px`) | Tomar `titlebarH` de `main`. |
| `verificar_ui.mjs` · `reproductor` | `main.contenedor` (`:4078`) | T110 quitó `<main>` anidado *(verificar en ejecución; también está así en `main`)* | Cambiar a `.contenedor` si devuelve `null`. |
| `verificar_ui.mjs` · `tactiles` | T108 quitó medición de `.chip` | T113 volvió a renderizar `.chip` en `VistaDetalle` (rangos de episodios) | Volver a medir `.chip` en detalle dentro de `tactiles` (ahora sí habrá >0). |
| `verificar_ui.mjs` · `historial` *(nuevo)* | `#pestana-historial`, `#panel-historial`, `.buscador input`, `.barra-inferior .destino`, `#barra-historial` | **Ninguno roto por `main`.** Solo falta pasar `LAUNCH_OPTS` a `chromium.launch()` (`:6908`). | Añadir `LAUNCH_OPTS` y ejecutar en los 6 temas (al menos en `esmeralda` + 1 claro). |
| `a11y_auditoria.mjs` | `abrirHistorial`, `auditarHistorialFoco`, `probarToast` en fila/lateral | `main` dejó `.barra.cajon`, pero añadió `A11Y_THEME`, `CHROME_PATH`, `bodyBg` y foco multi-tema | Fusionar: base multi-tema/`CHROME_PATH` de `main` + flujo sin cajón/Historial de local. |

---

## 7. Numeración, fichas y versión objetivo

- **Colisión documental exacta:**
  - `origin/main` ya publicó y etiquetó **`v1.6.0`** (`T99–T105` SQLite) y preparó **`v1.7.0`** (`T106–T117` Frameless/6 temas/UI desktop). Sus fichas `tareas/archivo/T99.md` … `T117.md` y sus historiales `docs/PROGRESO_v1.6.md` / `docs/PROGRESO_v1.7.md` constituyen la línea oficial de `main`.
  - `feature/tipo-historial` creó `tareas/archivo/T99.md` … `T108.md` (más `T101b`, `T103a`, `T103b`, `T107a`, `T107b`) y su propio `docs/PROGRESO_v1.6.md`.
- **Propuesta para evitar colisión sin perder historial:**
  1. **Respetar `T99–T117` de `origin/main`** en `tareas/archivo/`, `docs/PROGRESO_v1.6.md` y `docs/PROGRESO_v1.7.md`.
  2. **Renombrar las fichas de la rama local** bajo el prefijo **`L`** en `tareas/archivo/` (`L99.md`, `L100.md`, `L101.md`, `L101b.md`, `L102.md`, `L103a.md`, `L103.md`, `L103b.md`, `L104.md`, `L105.md`, `L106.md`, `L107.md`, `L107a.md`, `L107b.md`, `L108.md`), dejando trazabilidad completa de la serie local.
  3. **Mover el contenido de nuestro `docs/PROGRESO_v1.6.md`** (resúmenes T99–T108 locales) a `docs/PROGRESO_v1.8.md` bajo una sección «Serie local previa a la integración (`L99–L108`)», seguida de las tareas de integración **`T118a–T118f`**.
  4. **Versión objetivo: `v1.8.0`** (`"productVersion": "1.8.0"` en `wails.json` y nueva sección `## 1.8.0` en `CHANGELOG.md` sobre `1.7.0` y `1.6.0` de `main`), ya que `v1.6.0` ya existe como tag (`a7648eb`) y `v1.7.0` ya está preparada en `origin/main` (aunque sin tag).

---

## 8. Orden recomendado de integración y partición en tareas

**Estrategia de ramas:** crear una rama nueva `integracion/v1.8.0` desde `feature/tipo-historial` (dejando `feature/tipo-historial` intacta como respaldo) y ejecutar `git merge origin/main`.

| Tarea | Alcance | Riesgo | ¿Regenera bindings? | Validación / Compuerta |
|---|---|---|---|---|
| **T118a** *(hecha)* | Diagnóstico de solo lectura (`docs/investigacion/integracion_main.md`) | Ninguno | No | `git status --short` (solo informe + `PROGRESO.md`). |
| **T118b** | Crear `integracion/v1.8.0` desde `feature/tipo-historial`, `git merge origin/main` y resolver capa Go (`internal/db/`: `migrations.go` v1→v2, `repository_descartados.go`, `DeleteEpisode` en `repository_progress.go`, tests; `internal/app/nucleo.go` con conexión única `db.Open` + `Descartados()` + `Cache()`). Resolver en este paso el merge git dejando resueltos los conflictos mínimos o por fase según convenga (ver nota abajo). | **Alto** (migración de almacenamiento JSON→SQLite de `Descartados` + concurrencia) | No | `gofmt -l .` vacío, `go vet ./...`, `go vet -tags integration ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go build ./...`. |
| **T118c** | Regenerar `frontend/wailsjs/**` (`wails generate module` / `wails dev`) y fusionar `frontend/src/api.ts` (20 métodos Go + 7 envoltorios ventana nativa). | **Bajo** | **Sí** | `grep -rn wailsjs frontend/src` = solo `api.ts`; `npm run check` en `api.ts`. |
| **T118d** | Resolver frontend: restaurar `Chip.svelte`; fusionar `App.svelte`, `BarraLateral.svelte` (rail 60 px + solo escritorio + descarte), `VistaInicio.svelte` (3 pestañas), `TarjetaAnime.svelte` (`Type` + `.play-hover`), `TarjetaHistorial.svelte`, `GridFavoritos.svelte`; auditar `VistaHistorial`/`TarjetaSerieHistorial`/`FilaContinuar` en los 6 temas. | **Alto** (convivencia UI: Frameless, 6 temas, rail 60 px, retirada de cajón, 3 pestañas) | No | `npm run check` (0/0), todos los tests `.ts` (`etiquetas`, `historial`, `pantallacompleta`, `temas`, `ventana`, `ventana_nativa`, `views`), `npm run build` + `go build ./...`. |
| **T118e** | Fusionar `docs/investigacion/ui/verificar_ui.mjs` (22 modos: `historial` + `temas` + T107b + T110–T116 + `tactiles` con `.chip`) y `a11y_auditoria.mjs` (`A11Y_THEME` + sin cajón + vista Historial). Retirar `verif_t107/*.json` si se acuerda. Ejecutar verificación UI + auditoría AA en los 6 temas contra `:34115`. | **Medio** (selectores y sensibilidad a datos) | No | `node --check` en ambos `.mjs`; modos `shell`, `cabecera`, `buscador`, `continuar`, `cta`, `orden`, `tactiles`, `favoritos`, `estados`, `historial`, `temas`, `pantallacompleta` (incl. `M`) y `a11y_auditoria` en los 6 temas. |
| **T118f** | Higiene documental y cierre `v1.8.0`: renombrar fichas locales a `L99–L108`, fusionar `AGENTS.md`, `PROGRESO.md`, `CHANGELOG.md`, `docs/DESARROLLO.md`, `docs/PROGRESO_v1.6.md`/`v1.8.md`, `docs/firmas/{app,db}.md`, `tareas/00_REGLAS.md`, `wails.json` (`1.8.0`). Build release Windows `miapp.exe` sin CGO. | **Bajo** | No | Puerta completa Go (`gofmt`, `go vet`, `go test -race -count=1 ./...`) + `npm run check` + `wails build -platform windows/amd64`. |

> **Nota práctica sobre el commit del merge:** en git un `git merge origin/main` requiere resolver todos los conflictos antes de hacer el commit de merge. Hay dos formas operativas de ejecutar T118b–T118f:
> - **Opción A (merge único + commits de refinamiento):** resolver el merge mecánico en T118b–T118d sobre el árbol de trabajo (sin commitear a medias un merge roto) y commitear el merge cuando Go + bindings + frontend compilen (`go test -race ./...` + `npm run check`), dejando T118e (scripts UI) y T118f (docs/cierre) como commits posteriores limpios.
> - **Opción B (un commit por fase tomando `ours`/`theirs` provisional en capas aún no abordadas):** posible, pero deja commits intermedios con scripts/docs desfasados. Se recomienda la **Opción A** (o dejar en T118b `ours`/`theirs` solo en docs/scripts hasta T118e/T118f, con Go+frontend siempre verdes).

---

## 9. Decisiones abiertas y huecos/dudas

### Decisiones abiertas

1. **¿Publicar/etiquetar `v1.7.0` antes o saltar directo a `v1.8.0`?** `origin/main` tiene `1.7.0` en `wails.json` pero sin tag. Si no se va a publicar `v1.7.0` por separado, ¿se mantiene `## 1.7.0` en `CHANGELOG.md` como hito interno y se etiqueta el resultado integrado como `v1.8.0`, o se consolida todo en `v1.7.0`? *(Propuesta recomendada: conservar `1.7.0` en `CHANGELOG.md` y publicar el resultado integrado como `v1.8.0`.)*
2. **Migración de `continuar_descartados.json` en `importer.go`:** se recomienda **NO** migrarlo porque nunca salió en ninguna release pública. Confirmar si el autor tiene un `continuar_descartados.json` con datos reales en su máquina local que quiera migrar automáticamente o si acepta empezar vacío en SQLite.
3. **Renombrado de fichas locales en colisión (`T99–T108`):** confirmar convención preferida entre `L99.md`–`L108.md` (prefijo `L`) vs subcarpeta `tareas/archivo/serie_historial/`.
4. **Artefactos `docs/investigacion/ui/verif_t107/*.json` (4 archivos, 5 659 líneas):** confirmar si se borran en T118e/T118f para no engordar el repositorio.
5. **Estrategia de commits durante el merge (Opción A vs Opción B en §8):** confirmar si se prefiere un único commit de merge verde (T118b+c+d resueltos) seguido de T118e y T118f, o commits separados por tarea.

### Huecos y dudas (marcados para verificar en ejecución)

- **Contraste AA de `VistaHistorial.svelte` y `TarjetaSerieHistorial.svelte` en los 6 temas:** no se ha ejecutado `a11y_auditoria.mjs` sobre estos componentes en los temas `cyberpunk`, `cute`, `cinnamoroll`, `pixelart` y `solido` *(inferencia de compatibilidad basada en el uso de tokens CSS; especial atención a `.confirmar-si` con `--danger` + `--on-brand` y al botón ✕ de `TarjetaContinuar.svelte`)*.
- **`main.contenedor` en `verificar_ui.mjs:4078` (modo `reproductor`):** aparece todavía como `main.contenedor` tanto en local como en `origin/main`, aunque T110 retiró el `<main>` anidado; verificar en T118e si `reproductor` devuelve `contenedor: null`.
- **Cobertura de `.chip` en `tactiles`:** tras restaurar `Chip.svelte` (usado por `VistaDetalle` en T113), verificar en T118e cuántos `.chip` mide `tactiles` en 360/768/1280 y que todos cumplen `>= 40 px` / `44 px` según criterio del script.
- **Limpieza CRLF post-merge:** `origin/main` introdujo CRLF en varios archivos (`verificar_ui.mjs`, `a11y_auditoria.mjs`, `api.ts`, `GridFavoritos.svelte`, `TarjetaAnime.svelte`, `TarjetaHistorial.svelte`). Vigilar el «fantasma CRLF» (T36) en los `.go` tras `git merge origin/main` antes de correr `gofmt -l .`.
