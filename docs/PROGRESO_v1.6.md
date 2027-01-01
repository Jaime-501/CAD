# PROGRESO v1.6.0 — Migración de persistencia JSON a SQLite (T99–T105)

> Historial de la serie **v1.6.0** (`tareas/v1.6_PLAN.md`). Aquí quedan las notas largas de
> **T99–T104** (texto literal movido desde `PROGRESO.md` en T105) y el cierre de la versión.
> `PROGRESO.md` conserva **una línea por tarea** y los pendientes vigentes.
>
> **Estado**: v1.6.0 **preparada** (`productVersion` 1.6.0), **sin tag ni release**; el tag y
> la release los hace el humano tras la prueba manual con el `.exe` release sobre `%AppData%\miapp`.
>
> **Contratos preservados**: `app.go`, `main.go`, `frontend/src/**` y `frontend/wailsjs/**`
> **intactos** (`git diff f625a04~1 -- app.go main.go frontend/src frontend/wailsjs` vacío).
> `Dockerfile` sí cambió en T99 con autorización explícita (CLI de Wails fijada a `v2.16.0`
> por compatibilidad con Go 1.25).

## Notas de ejecución (texto literal de PROGRESO.md)

### T99 — Dependencia modernc.org/sqlite

- **Resultado:** `go get modernc.org/sqlite@v1.59.0` + `go mod tidy`; `modernc.org/sqlite v1.59.0` queda como `require` directo (sin `// indirect`) y no aparece `github.com/mattn/go-sqlite3`. Comprobaciones en verde: `gofmt -l .` sin salida; `CGO_ENABLED=0 go test -count=1 ./internal/db/...` → `ok`; `go list -m all | grep -i sqlite` → solo `modernc.org/sqlite v1.59.0`; `go vet ./...`; `go vet -tags integration ./...`; `go build ./...`; `go test -race -count=1 ./...` → todo `ok`, **435 `--- PASS` de primer nivel (716 incluyendo subtests)** antes → **435 (716)** después.
- **Archivos tocados:** `go.mod`, `go.sum`, `internal/db/driver_sqlite.go` (nuevo, solo `import _ "modernc.org/sqlite"`), `PROGRESO.md`, `Dockerfile` (autorizado explícitamente por el usuario en la sesión).
- **Desviaciones:** (1) Se fijó `modernc.org/sqlite@v1.59.0` en lugar de `@latest` (`v1.64.0`) porque `v1.60.0+` exige Go ≥ 1.26 y la imagen base es `golang:1.25-bookworm`; `v1.59.0` es la última versión con `go 1.25.0`. (2) En `Dockerfile` se fijó la CLI de Wails a `v2.16.0` (misma que `go.mod`) porque `@latest` resolvió a `v2.17.7`, que exige Go ≥ 1.26 y rompía `docker compose build`; sin este cambio no se puede construir la imagen (antes se usó una imagen local temporal equivalente). (3) Los `.go` del worktree tenían CRLF (fantasma T36); se normalizaron a LF sin cambio de contenido (`git diff` de esos archivos vacío). (4) `frontend/dist` (gitignored) no existía y se generó con `npm ci && npm run build` dentro del contenedor para que `go vet`/`go build`/`go test` puedan resolver `//go:embed`; no se tocó ningún archivo versionado de `frontend/`.
- **Pendientes:** listo para **T100** (driver `"sqlite"` registrado y dependencia directa consolidada en `go.mod`/`go.sum`).

### T100 — Base SQLite (conexión, PRAGMAs, corrupción y migrations)

- **Resultado:** `gofmt -l .` sin salida; `go vet ./...` y `go vet -tags integration ./...` en verde; `go build ./...` en verde; `go test -race -count=1 ./...` → todos los paquetes `ok`; `CGO_ENABLED=0 go test -count=1 ./internal/db/...` → `ok`; `internal/app/portabilidad_test.go` en verde dentro de `./...`. Recuento real: **443 `--- PASS` de primer nivel (731 con subtests)** antes 435 (716) → **+8 tests nuevos** (`migrations_test.go`, 7 subtests del de constraints). `internal/db`: 43 → 51 tests.
- **Archivos tocados:** `internal/db/sqlite.go` (nuevo), `internal/db/migrations.go` (nuevo), `internal/db/migrations_test.go` (nuevo), `docs/firmas/db.md`, `PROGRESO.md`. `internal/db/driver_sqlite.go` se mantuvo intacto; `db.go` y `favoritos.go` no se tocaron.
- **Desviaciones:** ninguna de contrato. Detalle de implementación: antes de renombrar `comfort_anime.db` a `.bak` se elimina un `.bak` previo (en Windows `os.Rename` falla si el destino existe) y los sidecars `-wal`/`-shm` se renombran a `.bak` (o se limpian si el rename falla) después de cerrar la conexión; la versión futura (`user_version > EsquemaActual`) se devuelve como error en español sin tratarse como corrupción.
- **Pendientes:** listo para **T101** (repositorios SQLite de `watch_progress` y `favorites`); `abrirSQLite`, `cerrarSQLite` y `migrarEsquema` quedan disponibles en el paquete `db` y el esquema v1 ya se crea al abrir.

### T101 — Repositorios SQLite `watch_progress` y `favorites`

- **Resultado:** `gofmt -l .` sin salida; `go vet ./...` y `go vet -tags integration ./...` en verde; `go build ./...` en verde; `go test -race -count=1 ./...` con todos los paquetes `ok`; `CGO_ENABLED=0 go test -count=1 ./internal/db/...` → `ok`. Recuento real: **443 `--- PASS` de primer nivel (731 con subtests)** antes → **443 (731)** después (sin tests nuevos; los 51 de `internal/db` son los 43 originales + 8 de T100, todos verdes con `-race`). `internal/app/app_e2e_test.go` también en verde.
- **Archivos tocados:** `internal/db/db.go`, `internal/db/repository_progress.go` (nuevo), `internal/db/repository_favorites.go` (nuevo), `internal/db/favoritos.go` (eliminado: su contenido pasó a `repository_favorites.go`), `internal/db/db_test.go`, `internal/db/historial_reciente_test.go`, `internal/db/favoritos_test.go`, `internal/app/app_e2e_test.go` (solo línea 1078 → `db.NombreArchivoDB`), `docs/firmas/db.md`, `PROGRESO.md`.
- **Desviaciones / ajustes de tests:** (1) **Gotcha SQLite para T102+:** `current_time` es palabra clave (`CURRENT_TIME`); un `SELECT current_time` devuelve la hora como texto. Todas las consultas nuevas citan `"current_time"` (también en `INSERT`/`ON CONFLICT` del repositorio y en el helper de test); no se tocó el esquema de `migrations.go`. (2) `TestArchivoVacioYEInexistenteEmpiezanVacios` («no existe») y `TestFavoritosInicialVacio`: `Open`/`OpenFavorites` ahora sí inicializan `comfort_anime.db` con el esquema v1 al abrir, así que ya no queda el directorio vacío; las aserciones comprueban base creada, 0 registros y ausencia de `.bak`. (3) `TestDeleteAnimeInexistenteDevuelveCeroSinError`: el subtest «sin registros no crea el archivo» conserva el nombre pero ahora comprueba que el no-op no crea `.bak` ni registros (la base ya existe tras `Open`); el subtest «con registros» compara bytes de `comfort_anime.db`. (4) `TestAddNuevoDevuelveTrueYPersiste` ya no exige JSON indentado (verifica reabriendo), `TestFavoritosEscrituraAtomicaNoDejaTemporales` verifica el orden de `List` (`AddedAt` desc: anime-3, anime-1) y `TestFavoritosYHistorialConviveEnMismoDirectorio` comprueba las tablas `watch_progress` y `favorites` dentro de `comfort_anime.db`. (5) `favoritos_test.go`: `abrirFavoritos` y las aperturas directas del test de corrupción registran `Close` para liberar WAL en Windows. (6) Mismo comportamiento de contrato T22/T41/T42 (solo cambia el motor a SQLite; `favoritos.go` desaparece sin código JSON muerto).
- **Pendientes:** listo para **T102** (importador transaccional JSON → SQLite; recordar citar `"current_time"` al insertar) y **T103** (caché L2); `DB.Favorites()` comparte ya la misma `*sql.DB` de `DB` para T104, mientras `OpenFavorites` mantiene su propia conexión para compatibilidad y tests. `DB.Close()` vacía WAL y cierra; `Favorites.Close()` solo cierra en instancias de `OpenFavorites` (no-op sobre `DB.Favorites()`).

### T102 — Importador automático transaccional JSON → SQLite

- **Resultado:** `gofmt -l .` sin salida; `go vet ./...` y `go vet -tags integration ./...` en verde; `go build ./...` en verde; `go test -race -count=1 ./...` con todos los paquetes `ok`; `CGO_ENABLED=0 go test -count=1 ./internal/db/...` → `ok`. Recuento real: **443 `--- PASS` de primer nivel (731 con subtests)** antes → **451 (739)** después (**+8 tests nuevos** en `internal/db/importer_test.go`); `internal/db`: 51 → 59 tests.
- **Archivos tocados:** `internal/db/importer.go` (nuevo), `internal/db/importer_test.go` (nuevo), `internal/db/db.go` (solo `Open`: llama a `importarJSONLegado(sqlDB, dir, time.Now())` tras `abrirSQLite` y cierra `sqlDB` si falla), `docs/firmas/db.md`, `PROGRESO.md`.
- **Desviaciones:** ninguna de contrato. Detalle de implementación: los JSON corruptos se respaldan a `.bak` con `slog.Warn` tras leer/parsear ambos archivos y antes de la transacción (la lectura de ambos archivos ocurre primero, así un error real de E/S no renombra nada); los `.bak` de archivos válidos/vacíos se crean solo tras `tx.Commit()`; `"current_time"` va citado en columna y `excluded` del `INSERT` de `watch_progress` (gotcha T101); el rollback se prueba con `abrirSQLite` directo y un trigger `BEFORE INSERT` temporal.
- **Pendientes:** listo para **T103** (caché L2 `repository_cache.go`); el importador ya se ejecuta automáticamente en cada `Open(dir)` y es idempotente mediante `app_meta['json_migrated_v1']`.

### T103 — Caché persistente L2 en SQLite

- **Resultado:** `gofmt -l .` sin salida; `go vet ./...` y `go vet -tags integration ./...` en verde; `go build ./...` en verde; `go test -race -count=1 ./...` con todos los paquetes `ok`; `CGO_ENABLED=0 go test -count=1 ./internal/db/...` → `ok`. Recuento real: **451 `--- PASS` de primer nivel (739 con subtests)** antes → **459 (747)** después (**+8 tests nuevos** en `internal/db/cache_sql_test.go`); `internal/db`: 59 → 67 tests.
- **Archivos tocados:** `internal/db/repository_cache.go` (nuevo), `internal/db/cache_sql_test.go` (nuevo), `internal/db/db.go` (solo `Cache()` y `PruneExpired()` best-effort al final de `Open`; se respetó `importarJSONLegado` y su cierre de `sqlDB`), `docs/firmas/db.md`, `PROGRESO.md`.
- **Desviaciones:** ninguna de contrato. Detalle de implementación: `CacheStore` comparte `d.mu`, `sqlDB`, `cerrado` y el reloj de `*DB`; todas las operaciones bloquean `d.mu` (serializa también el test de concurrencia `-race`); `leerPayload` usa `QueryRow().Scan` (cierra la fila) antes de cualquier `DELETE`, evitando bloquear el pool de una conexión; la limpieza de entradas caducadas/corruptas en lectura es best-effort con `slog.Warn` si el `DELETE` fallara; en `TestCacheSQLPruneExpiredLimpiaAlReabrir` se siembran fechas relativas a `time.Now()` real porque `Open` ejecuta `PruneExpired` con el reloj real.
- **Pendientes:** listo para **T104** (integración en `internal/app/nucleo.go`: conexión única, caché L1+L2 y cierre WAL en `Cerrar`); `DB.Cache()` expone `GetHome/SetHome/GetDetail/SetDetail/DeleteDetail/PruneExpired` con reloj inyectable y sin persistir jamás `VideoSource` (Regla 9).

### T104 — Integración SQLite y caché L2 en el núcleo

- **Resultado:** `gofmt -l .` sin salida; `go vet ./...` y `go vet -tags integration ./...` en verde; `go build ./...` en verde; `go test -race -count=1 ./...` con todos los paquetes `ok`; `CGO_ENABLED=0 go test -count=1 ./internal/db/...` → `ok`; `go list -deps ./internal/app | grep wailsapp` vacío (`P2`); `TestNucleoPortableSinWailsNiRutasDeUsuario` → PASS (`P2`/`P3`); `git diff app.go main.go frontend/` vacío. Recuento real: **459 `--- PASS` de primer nivel (747 con subtests)** antes → **465 (755)** después (**+6 tests nuevos** y +2 subtests en `internal/app/nucleo_sqlite_test.go`).
- **Archivos tocados:** `internal/app/nucleo.go`, `internal/app/nucleo_sqlite_test.go` (nuevo), `docs/firmas/app.md`, `PROGRESO.md`. `internal/app/app_e2e_test.go` no necesitó cambios (ambos E2E offline siguen clavados en verde).
- **Desviaciones:** ninguna de contrato. Detalle de implementación: `lote(ctx, st, proveedor, id)` recibe ahora `proveedor` (único call site en `nucleo.go`) para persistir/borrar con la clave canónica `(proveedor, id)`; `cacheSQLAbierta()` suelta `n.mu` antes de cualquier llamada a SQLite; `Home` y `Detalle` ignoran `db.ErrCerrado` al leer/escribir L2 y degradan silenciosamente a memoria/red.
- **Pendientes:** listo para **T105** (verificación integral, build Windows `.exe` sin CGO y cierre v1.6.0 según regla T90).

## Cierre (T105)

- **Auditoría previa:** `git diff f625a04~1 -- app.go main.go frontend/src frontend/wailsjs` vacío; `mattn/go-sqlite3` ausente en código y `go.mod`; cero `fmt.Sprintf` fuera de `*_test.go` en `internal/db/`.
- **Compuerta completa:** `gofmt -l .` sin salida; `go vet ./...` y `go vet -tags integration ./...` ok; `CGO_ENABLED=0 go build ./...` ok; `CGO_ENABLED=0 go test -count=1 ./...` todos los paquetes `ok`; `go test -race -count=1 -v ./...` todos los paquetes `ok` (**465 `--- PASS` de primer nivel / 755 con subtests**); `frontend`: `svelte-check` 0 errores / 0 advertencias, `vite build` ok.
- **Build Windows:** `wails build -platform windows/amd64` (Wails CLI v2.16.0) → `build/bin/miapp.exe` generado (**17 565 184 bytes / 16,75 MB**).
- **Versión y docs:** `wails.json` → `productVersion: "1.6.0"`; entrada `1.6.0` en `CHANGELOG.md`; `AGENTS.md`, `tareas/00_REGLAS.md` y `docs/DESARROLLO.md` actualizados; fichas `T99–T105` movidas a `tareas/archivo/` (regla T90).
- **Sin tag ni release**: los hace el humano tras la prueba manual del `.exe` sobre `%AppData%\miapp`.
