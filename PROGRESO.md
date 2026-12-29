    # PROGRESO — Comfort Anime Desktop (T01–T104 hechas)

> Este archivo es la **memoria entre sesiones**. Cada sesión lo lee al inicio y lo actualiza al final.
> Reglas y layout: `tareas/00_REGLAS.md`. Detalle de cada tarea: `tareas/Txx.md`.
> Firmas reales por paquete: `docs/firmas/<paquete>.md` · Bitácora, desviaciones históricas y pendientes cerrados: `docs/BITACORA.md`.
> **Si una firma de `docs/firmas` no coincide con el código, manda el código (`go doc`).**
> **Archivos históricos**: `docs/PROGRESO_v1.0.md` … `docs/PROGRESO_v1.5.md`, `docs/PROGRESO_v1.5.1.md` (uno por versión) y `docs/PROGRESO_embeds_adds.md` (informe de adds y T60–T63). Aquí solo queda lo vigente. **Estado del producto: v1.5.1 preparada** (T1–T98, rama `chore/higiene-v1.5`, **sin tag ni release**); la última publicada es la **v1.4.0** (tag `v1.4.0`, `main`). **v1.6.0 en curso**: T99–T104 hechas y T105 pendiente (`tareas/v1.6_PLAN.md`). Siguiente trabajo sin ficha: ver "Pendientes activos".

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
| [x] | T99 | Dependencia `modernc.org/sqlite` (Go puro, sin CGO) | — |
| [x] | T100 | Base SQLite en `internal/db`: conexión, PRAGMAs, corrupción y `migrations.go` 🔒 | T99 |
| [x] | T101 | Repositorios SQLite `watch_progress` y `favorites` (corte interno de `DB` y `Favorites`) 🔒 | T100 |
| [x] | T102 | Importador automático transaccional JSON → SQLite (`Zero Data Loss` + `.bak`) 🔒 | T101 |
| [x] | T103 | Caché persistente L2 en SQLite (`repository_cache.go`: Home y Detalle completo) 🔒 | T101 |
| [x] | T104 | Integración en `internal/app/nucleo.go`: conexión única, caché L1+L2 y cierre WAL en `Cerrar` 🔒 | T102, T103 |
| [ ] | T105 | Verificación integral, build Windows `.exe` sin CGO y cierre v1.6.0 (regla T90) | T99–T104 |

## Notas v1.6 (T99–T105)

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

## Pendientes activos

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
