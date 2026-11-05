# Diseño: «Continuar viendo» (descartable) vs «Historial» (completo, borrado real)

**T103b — Corrección del diseño de Continuar/Historial (solo documentos).** Corrige `docs/investigacion/diseno_historial.md` (T103) según los fallos de revisión y cierra las decisiones de producto con las resoluciones del humano. SOLO documentos: no se modifica código ni tests.
Base: `docs/investigacion/inventario_historial.md` (inventario de solo lectura: se lee, no se repite).
Cada afirmación sobre código lleva `archivo:línea`; lo no verificado se marca **(inferencia)**.
Las decisiones **C** se cierran con valor final; las **P** se resuelven en §8 (Decisiones cerradas de producto).

---

## 0. Contexto y estado actual (evidencia)

- Wails expone **16 métodos de negocio** (`grep -n "^func (a \*App)" app.go` → 19 líneas; las 3 de ciclo de vida `startup` (70), `shutdown` (88), `contexto` (97) no cuentan). **Estado tras T105:** 20 de negocio y 23 líneas (los 4 métodos de §4); `SearchAnime` (110), `GetAnimeDetails` (120), `GetVideoSources` (133), `SaveProgress` (142), `GetProgress` (149), `GetHomeSection` (158), `AddFavorite` (165), `RemoveFavorite` (171), `ListFavorites` (177), `IsFavorite` (183), `GetRecentProgress` (189), `ResumeAnime` (198), `GetNextEpisode` (207), `DeleteProgressAnime` (213), `DeleteProviderProgress` (219), `ClearProgress` (225). De estos, **12** son de historial/progreso/retomar/favoritos (todos menos `SearchAnime`, `GetAnimeDetails`, `GetVideoSources`, `GetHomeSection`). **Nota post-T103b:** `GetRecentProgress` (189) conserva su nombre y pasa a devolver el listado «Continuar» filtrado (C3); no se añade `getHistorialContinuar` (se elimina del plan C8, §4).
- Núcleo: `internal/app/nucleo.go` (`GuardarProgreso` 506, `VerProgreso` 516, `HistorialReciente` 530 → `db.LastPerAnime` `db.go:199` + filtro C2 en `internal/app`, `BorrarHistorialAnime` 543, `BorrarHistorialProveedor` 559, `BorrarHistorialTodo` 573, favoritos 652–693) y `internal/app/retomar.go` (`Retomar` 61 lee `LastPerAnime` directamente; `SiguienteEpisodio` 106; `decidirRetomar` 194).
- DB: `internal/db/db.go` (`Open` 104, `SaveProgress` 141, `GetProgress` 171 —animeID vacío devuelve el historial entero, orden de primera guardada, copia; cerrado → `(nil, ErrCerrado)` (`db.go:175-177`)—, `LastPerAnime` 199 —cerrado → lista vacía sin error, nunca nil; orden por `UpdatedAt` descendente, empate proveedor ascendente y `anime_id` ascendente—, `DeleteAnime` 236 —cerrado → `ErrCerrado`; no existe → `0, nil`—, `DeleteProvider` 245, `Clear` 253, `Close` 261) y `internal/db/favoritos.go` (`OpenFavorites` 44, `Add` 75, `Remove` 107, `Has` 125, `List` 136; **sin `Close`**).
- Modelo: `internal/models/models.go:93-108` `WatchProgress` (`anime_id`, `episode_id`, `current_time`, `total_duration`, `is_watched`, `provider`, `anime_title`, `cover_url`, `episode_number`, `updated_at`; sin `dismissed_at`). `ProviderName()` en `internal/models/v12.go:62`.
- Frontend: `historial.ts` (`historial` store 20, `historialEstado` 21, `cargarHistorial` 28 → `getRecentProgress()`, `proveedorDe` 49, `agruparPorProveedor` 66, `borrarAnime` 147 → borrado real + toast Deshacer vía `deshacerBorrado` 168, `borrarProveedor` 189, `borrarTodo` 208 → sin Deshacer); `stores.ts` (`progressToMap` 94, `openAnime` 162, `progressMap` 41); `ui.ts` (`drawerOpen` 39, `isNarrow` 47, `pestanaHome` 42); `views.ts` (`vista` 29 con 3 vistas: `busqueda`/`detalle`/`reproductor` en `:16`, `navegarA` 49, `claveScroll` 74); `App.svelte` (`cajonAbierto = $drawerOpen && $isNarrow` en 100, `irAHistorial` 139 → `drawerOpen.set(true)`, `inert` en `.area-principal` 170 y `.zona-barra-inferior` 192, `onHistorial={irAHistorial}` 199; `BarraLateral` se monta bajo `{#if $vista !== 'reproductor'}` en 167 —véase §5); `BarraLateral.svelte` (`onOpen` 50, `onCerrarCajon` 57, `id="barra-historial"` 201, `<h2>Continuar viendo</h2>` 207, papelera 263-265, `TarjetaHistorial` 278-281, "Borrar todo" 295-298, `fondo-cajon` 196); `TarjetaHistorial.svelte` (`item` 17, `onOpen` 18, `onBorrar` 24, `use:deslizar` 52, ✕ 99-100, `Delete` 40-43); `FilaContinuar.svelte` (solo si `$isNarrow && $historial.length > 0`, 76-90, sin borrado); `TarjetaContinuar.svelte` (props 25-30, ancho fijo 240 px 97-98).
- `getRecentProgress` solo se consume en `frontend/src/historial.ts:14,31` (vía `api.ts:158`): cambiar su semántica solo afecta a las superficies «Continuar».
- **No existe ya** código de «descartar» (`grep -rni descartar / Descartados / continuar_descartados` solo da la propia tarea T103.md y tasks archivadas ajenas).

**Comandos de verificación usados** (todos contra el repositorio actual, sin red):
- `grep -n "^func (a \*App)" app.go`
- `grep -n "^func (n \*Nucleo)" internal/app/nucleo.go internal/app/retomar.go`
- `grep -n "^func (d \*DB)" internal/db/db.go`
- `grep -n "^func" internal/db/favoritos.go`
- `grep -rn "getRecentProgress" frontend/src`
- `grep -n "^async function" docs/investigacion/ui/verificar_ui.mjs` y `grep -n "\.barra\.cajon" docs/investigacion/ui/verificar_ui.mjs` (§6)

---

## 1. Decisiones C — tabla final

| # | Decisión | Valor final | Evidencia (archivo:línea) |
|---|----------|-------------|---------------------------|
| C1 | Almacén nuevo y separado de descartados de Continuar | **Sí**. Nuevo archivo `continuar_descartados.json`, patrón de `favoritos.go` (indentado, escritura atómica temporal+rename, `.bak` ante corrupción, **sin `Close`**, `dir == ""` → `ErrDirectorioVacio`). Clave `Provider + ":" + AnimeID`. Campos: `provider`, `anime_id`, `dismissed_at` (Unix s). `historial.json` **no cambia de formato**. | Patrón: `internal/db/favoritos.go:44-136` (OpenFavorites/Add/Remove/List sin Close); formato atómico: `db.go:367`/`db.go:352`; `ErrDirectorioVacio` `db.go:62`. |
| C2 | Reaparición de una serie descartada + re-descarte | Solo si `updated_at` **estrictamente mayor** que `dismissed_at` (`>`, no `>=`). Registros con `updated_at == 0` **nunca** reaparecen. `Descartar` sobre una clave existente **actualiza** `dismissed_at` (devuelve `false` = no nuevo, pero con el sello nuevo). | Semántica propuesta; `WatchProgress.UpdatedAt` `models.go:107`. |
| C3 | Dónde vive el filtro de Continuar | En **Go, `internal/app`**, dentro de `HistorialReciente` (`nucleo.go:530`), **NUNCA** en `db.LastPerAnime` (`db.go:199`). `GetRecentProgress` conserva su nombre y ahora devuelve el listado «Continuar» filtrado. `Retomar` lee `LastPerAnime` directamente (`retomar.go:61`) y sigue viendo descartadas. | `retomar.go:61` lee `LastPerAnime` sin pasar por `HistorialReciente`. |
| C4 | `Retomar`/`SiguienteEpisodio`/`ResumeAnime` | **No cambian**: parten del historial, no del almacén de descartados. | `retomar.go:61,106`; `app.go:198,207`. |
| C5 | Borrar por proveedor / borrar todo en barra lateral | Pasan a **descartar en bloque** (con «Deshacer»); el borrado real queda solo en la vista Historial. | `BarraLateral.svelte:263-265` (papelera grupo), `295-298` (borrar todo); `historial.ts:189,208` hoy hacen borrado real —se redirigen a descarte—. |
| C6 | «Deshacer» de un descarte | Eliminar la(s) entrada(s) del **almacén de descartados** (`Restaurar`/`RestaurarClaves`). | Nuevo almacén (C1). |
| C7 | Borrar una serie / proveedor desde Historial | **NO purga** el almacén de descartados (inocuo por C2; el registro restaurado conserva su `updated_at` antiguo, menor que `dismissed_at`). Solo `ClearProgress` («Borrar todo») lo purga. El borrado real **sí tiene Deshacer** (`deshacerBorrado`, re-guarda progreso); el deshacer del descarte es `Restaurar`. | `DeleteProgressAnime` `app.go:213`/`db.go:236`; `ClearProgress` `app.go:225`/`db.Clear` `db.go:253`; `deshacerBorrado` `historial.ts:168`. |
| C8 | Métodos nuevos y total Wails | **Opción A (T105):** añadir **4** métodos Wails (ver §4). Total pasa de **16** a **20**: `GetHistorialCompleto`, `DescartarContinuarClaves`, `RestaurarContinuarClaves`, `BorrarProgresoEpisodio`. El descarte de una serie, de un proveedor o de todo es la MISMA operación por claves: el frontend compone la lista. Se elimina el planteado `getHistorialContinuar`; `GetRecentProgress` conserva nombre y ahora es Continuar filtrado. `DeleteProgressAnime`/`DeleteProviderProgress`/`ClearProgress` se conservan como borrado real, solo para Historial. | Total actual 16 (§0); implementado en T105 (`app.go` 20 de negocio + 3 de ciclo de vida). |
| C9 | Migración | **Sin migración**: almacén de descartados vacío ⇒ Continuar se comporta como hoy. | Nuevo archivo vacío al primer `Open` (patrón `db.go:104`). |

---

## 2. Especificación del almacén de descartados (C1)

Nuevo archivo de producto: **`internal/db/descartados.go`** (mismo paquete `db` que historial/favoritos). No se toca `favoritos.go`; de `db.go` solo se añade `DeleteEpisode` (§4).

### Estructura en disco

- Archivo: `<dir>/continuar_descartados.json`.
- Formato: JSON **indentado** (`MarshalIndent`, 2 espacios), como `favoritos.json` (`favoritos.go:217`), **no** el JSON compacto de `historial.json` (`db.go:37`).
- Escritura atómica: temporal en mismo directorio + `Sync` + `rename`, bajo mutex (patrón `db.go:367`).
- Corrupción: si el JSON es ilegible al cargar, se renombra a `.bak` y se arranca vacío sin error (patrón `db.go:352`/`db.go:367` y `favoritos.go`).
- `dir == ""` → `ErrDirectorioVacio` (`db.go:62`).
- **Sin `Close`** (como `Favorites`, `favoritos.go:44`); cada operación ya persistió. No existe almacén «cerrado» para este tipo.

### Registro

```go
type DescartadoRegistro struct {
    Provider    string `json:"provider"`
    AnimeID     string `json:"anime_id"`
    DismissedAt int64  `json:"dismissed_at"`
}

type ClaveAnime struct {
    Provider string
    AnimeID  string
}
```

Clave única: `Provider + ":" + AnimeID` (misma convención que `Favorite.Key()`, `v12.go:16` y `db.go:74` para el slug compartido).

### API `db` final (T104)

| Firma | Rol |
|-------|-----|
| `func OpenDescartados(dir string) (*Descartados, error)` | Abre/crea; `dir==""` → `ErrDirectorioVacio`. |
| `func (d *Descartados) Descartar(provider, animeID string, dismissedAt int64) (bool, error)` | **Re-descarte:** misma clave → `false` (no es nuevo) pero **actualiza** `dismissed_at` al sello nuevo; clave nueva → `true`. Si `dismissedAt == 0` lo sella con `now().Unix()`. No reescribe si el sello no cambia; valida proveedor y anime no vacíos. |
| `func (d *Descartados) Restaurar(provider, animeID string) (bool, error)` | Elimina la entrada; `false` si no existía (no reescribe si no hubo cambio). |
| `func (d *Descartados) DescartarClaves(claves []ClaveAnime, dismissedAt int64) (int, error)` | Descarta en bloque una lista de claves (`provider`+`anime_id`); devuelve nº de entradas nuevas. **Sustituye** a `DescartarProveedor(provider)`: el almacén **no conoce el historial**; la lista de claves se compone en `internal/app` con `LastPerAnime`. Las claves ya presentes actualizan el sello sin contar como nuevas; claves vacías se ignoran sin error y las duplicadas se deduplican; una sola escritura atómica. |
| `func (d *Descartados) RestaurarClaves(claves []ClaveAnime) (int, error)` | Restaura en bloque (quita entradas) para el «Deshacer» de C5; devuelve nº de entradas quitadas. Claves vacías se ignoran sin error, duplicadas se deduplican, una sola escritura atómica. |
| `func (d *Descartados) Vaciar() (int, error)` | Borra todas las entradas y devuelve cuántas había (lo usará `ClearProgress` en T105); 0 entradas no reescribe. |
| `func (d *Descartados) Listar() []DescartadoRegistro` | Nunca nil; copias; orden `dismissed_at` desc y, con empate, clave asc (proveedor y slug). |
| `func (d *Descartados) DescartadoEn(provider, animeID string) (int64, bool)` | Presencia por clave; devuelve el sello `dismissed_at` (el filtro de T105 lo compara con `updated_at`: un bool no basta). |

### Composición en `internal/app` (el almacén no conoce el historial)

- El núcleo **no compone listas**: expone `DescartarContinuarClaves`/`RestaurarContinuarClaves`, que traducen `models.ContinuarClave` a `db.ClaveAnime` y delegan en `DescartarClaves`/`RestaurarClaves`. Quien conoce el historial es el frontend: arma la lista desde `$historial` (`historial.ts`).
- Descartar un proveedor: claves = los registros de ese proveedor en `$historial` → una sola llamada `DescartarContinuarClaves`.
- «Borrar todo» de la barra lateral (Continuar): se descarta todo lo que muestra Continuar, esto es, todas las claves de `$historial` (que ya viene filtrado por C2) → **un solo lote** con todas las claves. Cada bloque tiene su propio «Deshacer» mediante `RestaurarContinuarClaves`.

### Comportamiento límite

- Duplicados: `Descartar` es idempotente por clave; no hay duplicados.
- Registro antiguo: no aplica (es un almacén nuevo; C9).
- Cada operación persiste en disco al instante (sin `Close`, sin búfer pendiente).

---

## 3. Especificación del filtro de Continuar (C2/C3)

### Algoritmo (vive en `internal/app`, dentro de `HistorialReciente`, `nucleo.go:530`)

`HistorialReciente()` = `LastPerAnime()` (`db.go:199`) filtrado:

```
resultado = []
for r in LastPerAnime():          // un registro por (proveedor, slug)
    sello, descartada = descartados.DescartadoEn(r.ProviderName(), r.AnimeID)
    if !descartada:               // no descartado → sigue en Continuar
        resultado.append(r)
    else if r.UpdatedAt > sello:  // C2: progreso nuevo resucita (estricto)
        resultado.append(r)
    // updated_at == 0 nunca resucita (C2)
return resultado   // nunca nil; copia
```

`DescartadoEn` devuelve el **sello** `dismissed_at` (no un bool): el filtro necesita compararlo con `updated_at` (T104). Con el almacén de descartes nil (núcleo sin directorio de datos o con la apertura fallida), el bucle no consulta nada y el resultado es `LastPerAnime()` tal cual (C9).

`GetRecentProgress` (`app.go:189` → `nucleo.go:530`) devuelve este listado filtrado. Lo consumen `historial.ts:31` (`cargarHistorial`) → `BarraLateral` y `FilaContinuar` (`FilaContinuar.svelte:84` usa `$historial`). Ambas superficies «Continuar» quedan consistentes.

### Composición con `LastPerAnime`

- `LastPerAnime` (`db.go:199`) **no se toca**: sigue devolviendo el último registro por (proveedor, slug), nunca nil, cerrado → vacío sin error. C4: `Retomar` (`retomar.go:61`) lo lee directamente y ve descartadas.
- El filtro se aplica **sobre** el resultado de `LastPerAnime`, en `internal/app`, nunca en `db`.

### Casos límite

| Caso | Resultado en Continuar | Razón |
|------|------------------------|-------|
| Serie descartada, sin progreso nuevo | No aparece | `DescartadoEn` devuelve sello y no hay `updated_at > dismissed_at` |
| Serie descartada, luego se guarda progreso (`updated_at > dismissed_at`) | Reaparece | C2 (`>` estricto) |
| Serie descartada, guardado en el **mismo segundo** que el descarte | No aparece | `>` no `>=` (C2) evita resurrección por mismo segundo |
| `updated_at == 0` (registro antiguo) | Nunca aparece | C2 |
| Serie nunca descartada | Aparece normalmente | `DescartadoEn` devuelve `false` |
| Serie descartada → se vuelve a ver → se descarta otra vez | Reaparece tras ver de nuevo; el segundo descarte devuelve `false` (ya estaba descartada) pero **actualiza** `dismissed_at` al sello nuevo | C2 + re-descarte (C2) |

### C7 vs «Deshacer» de borrado en Historial

- `deshacerBorrado` (`historial.ts:168`) re-guarda cada registro con `SaveProgress` (`updated_at ≠ 0` recupera el orden) y **no toca** el almacén de descartados. Es el deshacer del camino de **borrado real** (`borrarAnime`/`borrarProveedor`), no del descarte; el descarte se deshace con `Restaurar`. El borrado real en Historial **sí tiene Deshacer** (coherente con `borrarTodo` actual sin Deshacer solo para «Borrar todo» completo).
- C7 revisado (cerrado por el planificador): el borrado de serie o proveedor (`DeleteProgressAnime`/`DeleteProviderProgress`, `app.go:213/219` → `db.DeleteAnime` `db.go:236`/`db.DeleteProvider` `db.go:245`) **NO purga** el almacén de descartados —es inocuo por C2 y hace correcto el Deshacer: el registro restaurado conserva su `updated_at` antiguo, menor que `dismissed_at_. Solo `ClearProgress` («Borrar todo», `app.go:225` → `db.Clear` `db.go:253`) purga el almacén de descartados. Así no hay entradas huérfanas tras un «Borrar todo».

Cerrado: **C7 se cierra** con la regla anterior.

---

## 4. Métodos nuevos (C8) y tests de Go que exigiría

### Capa `db` (`internal/db/descartados.go`, nuevo; `db.go` para episodio)

1. `OpenDescartados(dir) (*Descartados, error)` — Tests: dir vacío → `ErrDirectorioVacio`; archivo inexistente → vacío sin error; JSON corrupto → `.bak` + vacío; escritura atómica (rename) y `.bak`.
2. `Descartar(provider, animeID, dismissedAt) (bool, error)` — Tests: idempotencia (misma clave → `false` **con `dismissed_at` actualizado**), `dismissedAt == 0` sella ahora, dos registros distintos, edge case «descartar → ver de nuevo → descartar otra vez» (§3).
3. `Restaurar(provider, animeID) (bool, error)` — Tests: existente → `true` y deja de listarse; inexistente → `false` sin reescribir.
4. `DescartarClaves(claves []ClaveAnime, dismissedAt int64) (int, error)` — Tests: lote mixto (nuevas + existentes), vacías, duplicadas, devuelve conteo de nuevas entradas, una sola escritura atómica.
5. `RestaurarClaves(claves []ClaveAnime) (int, error)` — Tests: restaura en bloque para el Deshacer de C5, lote mixto, vacías, duplicadas, una sola escritura atómica.
6. `Vaciar() (int, error)` / `Listar() []DescartadoRegistro` / `DescartadoEn(provider, animeID string) (int64, bool)` — Tests: nunca nil, orden (`dismissed_at` desc, clave asc), copias, presencia y sello, vaciar con y sin entradas.
7. `DeleteEpisode(provider, animeID, episodeID string) (int, error)` (en `internal/db/db.go`, junto a `DeleteAnime` `db.go:236`) — borra un episodio (clave anime+episodio) del proveedor; usado por `BorrarProgresoEpisodio`. Tests: borra solo ese episodio, no toca otros del mismo anime ni el mismo slug de otro proveedor, 0 sin reescritura, cerrado → `ErrCerrado`.

Tests reales de T104: **15** en `internal/db/descartados_test.go` + **3** de `DeleteEpisode` en `db_test.go` = **18 nuevos**. `internal/db` pasa de 43 a **61** tests de primer nivel. Línea base real al empezar T105: **458 `--- PASS`** (los 455 del recuento de T104 no incluían los 3 de T101b).

### Capa `internal/app` (`nucleo.go` / nuevo archivo)

1. `HistorialReciente()` (modifica `nucleo.go:530`): aplica filtro C2 con `DescartadoEn` — Tests: descarta ocultas, resucita con `updated_at > dismissed_at`, `== 0` no resucita, mismo segundo no resucita, re-descarte actualiza sello, almacén nil y historial cerrado.
2. `DescartarContinuarClaves(claves []models.ContinuarClave) (int, error)` — traduce a `db.ClaveAnime` y delega en `DescartarClaves` con sello 0 (lo pone el reloj del almacén). No valida el proveedor contra el registro (una serie puede venir de un proveedor retirado); db ignora vacías y deduplica. Lista vacía ⇒ `(0, nil)` sin tocar disco. Almacén nil ⇒ `ErrDescartadosNoDisponible`. — Tests: lote mixto, duplicadas, vacías, re-descarte cuenta 0.
3. `RestaurarContinuarClaves(claves []models.ContinuarClave) (int, error)` — delega en `RestaurarClaves` (el «Deshacer»). Mismas reglas. — Tests: restaura solo las claves pedidas sin tocar otras, duplicadas, vacías, inexistentes.
4. `HistorialCompleto() ([]models.WatchProgress, error)` — devuelve **todos** los episodios (delega en `GetProgress("")` → `db.GetProgress("")`, `db.go:171`: historial entero, orden de primera guardada, copia), sin filtrar descartados. Necesario para P1 (vista Historial agrupa por serie desde todos los episodios). Cerrado ⇒ `ErrCerrado`. — Tests: devuelve todo sin filtrar descartadas.
5. `BorrarProgresoEpisodio(provider, animeID, episodeID string) (int, error)` — valida los tres no vacíos y delega en `db.DeleteEpisode` — Tests: borra un episodio, cuenta, vacíos rechazados, cerrado → `ErrCerrado` vía núcleo.
6. `BorrarHistorialTodo()` (modifica el existente): tras `Clear` llama a `Descartados.Vaciar` (C7 revisado). Si `Clear` falla no vacía; si `Vaciar` falla devuelve el nº borrado del historial y el error. Los borrados de serie/proveedor no lo tocan. — Tests: «borrar todo» purga; borrados parciales no.

El almacén de descartes se abre en `Arrancar` junto al historial y los favoritos (mismo directorio, mismo manejo de error: `slog.Warn` y la app sigue). La clave que cruza la capa Wails es `models.ContinuarClave` (`provider` + `anime_id`, sin `omitempty`).

Tests reales de T105: **8** `--- PASS` de primer nivel en `internal/app/continuar_test.go` (más 8 subtests); `internal/app` pasa de **76** a **84** y el total del repositorio de **458** a **466 `--- PASS`**.

### Capa `app.go` (Wails) — 4 nuevos métodos → total 16 → 20

| Método Wails | Firma | Capa | Grupo | Pruebas esperadas |
|--------------|-------|------|-------|-------------------|
| `GetHistorialCompleto` | `() ([]models.WatchProgress, error)` | `app.go` → `internal/app.HistorialCompleto` → `db.GetProgress("")` | Historial completo (vista Historial, sin filtrar) | `app.go`: delegación 1:1; `nucleo`: devuelve todo sin filtrar |
| `DescartarContinuarClaves` | `(claves []models.ContinuarClave) (int, error)` | `app.go` → núcleo → `db.DescartarClaves` | Descarte de una serie, un proveedor o todo (el frontend compone la lista) | Cuenta de claves nuevas |
| `RestaurarContinuarClaves` | `(claves []models.ContinuarClave) (int, error)` | `app.go` → núcleo → `db.RestaurarClaves` | Restaurar / «Deshacer» | Cuenta de entradas quitadas |
| `BorrarProgresoEpisodio` | `(provider, animeID, episodeID string) (int, error)` | `app.go` → núcleo → `db.DeleteEpisode` | Borrar un episodio (Historial, con Deshacer) | Cuenta de registros borrados |

Todos con retorno `(valor, error)`, delegación 1:1 en `app.go` (patrón `app.go:142-227`). Los 4 métodos de borrado real (`DeleteProgressAnime`, `DeleteProviderProgress`, `ClearProgress`, + `GetRecentProgress` que ahora es Continuar) se conservan para Historial. **Estado real tras T105:** `grep -n "^func (a \*App)" app.go` → 23 líneas = **20 de negocio + 3 de ciclo de vida**.

### Recuento de tests Go

- Referencia de partida del diseño: **437 `--- PASS`** (citado en `PROGRESO.md:101`, T102 resumen).
- Recuento real de T104: **18** (`descartados_test.go` 15 + 3 de `DeleteEpisode` en `db_test.go`); línea base al empezar T105: **458** (incluye los 3 de T101b).
- Recuento real de T105: **8** en `internal/app/continuar_test.go`; total del repositorio **466 `--- PASS`**. No se borró ningún test. `go test ./...` sigue pasando sin red (fixtures, `httptest.Server`).

---

## 5. Vista Historial en dos geometrías y qué se elimina con el cajón

### ¿Es Historial una vista propia o un valor de `pestanaHome`?

P1 (resuelto, §8): **Historial es un tercer valor de `pestanaHome`** (`ui.ts:42`): `'descubrir' | 'favoritos' | 'historial'`, dentro de vista `busqueda` (`views.ts:29`). No es una vista nueva en `views.ts`.

- `claveScroll(v)` (`views.ts:74`): añadir caso `historial` (o reusar `busqueda` si comparte scroll).
- `navegarA` (`views.ts:49`): Historial se apila como las demás vistas; «atrás» desde Historial vuelve a la anterior.
- `BarraInferior`: hoy «Historial» hace `drawerOpen.set(true)` (`App.svelte:139`, `irAHistorial`). Con Historial como pestaña real, el botón de la barra inferior navega a la pestaña Historial en lugar de abrir el cajón (`onHistorial={irAHistorial}` `App.svelte:199` se sustituye por navegación de pestaña).
- Escritorio: la barra lateral (`BarraLateral`) **se mantiene** (`App.svelte:167`, `{#if $vista !== 'reproductor'}`).

### Condición de montaje de `BarraLateral` (corrección obligatoria)

**Corrección:** `$vista !== 'reproductor'` (`App.svelte:167`) **no es una condición de ancho**: impide montar la barra solo en la vista reproductor, en cualquier ancho. Es una condición de **vista**, no de `isNarrow` (`ui.ts:47`). En modo estrecho (`isNarrow`, `ui.ts:47`) la navegación es `BarraInferior`; el plan prevé que `BarraLateral` **no se monte en estrecho** (condición de montaje: `$vista !== 'reproductor' && !$isNarrow`; `App.svelte:167` y alrededores) y que el Historial se abra desde la barra inferior como pestaña real. Queda por confirmar el cambio exacto de la condición en T107/T107a (ver §9).

### Qué se elimina con el cajón (al convertir «Historial» en vista real)

- `drawerOpen` (`ui.ts:39`), `cajonAbierto` (`App.svelte:100`), los dos `inert` (`App.svelte:170` en `.area-principal`, `192` en `.zona-barra-inferior`), el velo (`fondo-cajon`, `BarraLateral.svelte:196`), `onCerrarCajon` (`BarraLateral.svelte:57`, `App.svelte:139`), `enfocarHistorialBarra` / `enfocarHistorial` (vía `botonHistorial`, `BarraInferior.svelte:72`), `irAHistorial` (`App.svelte:139`) — se sustituye por navegación a pestaña Historial.
- **Fuga de foco del `<body>`**: con el cajón modal (`cajonAbierto = $drawerOpen && $isNarrow`, `App.svelte:100`) el `<body>` quedaba tabulable (fuga, `PROGRESO.md:140`); era específica del cajón modal en modo estrecho. Al eliminar el cajón, la fuga desaparece. Hay que confirmar que la nueva pestaña Historial en escritorio no reintroduzca trampas de foco (T107a; **inferencia**, no verificada).

### C5 en la barra lateral y fila móvil (P4)

- Barra lateral: borrar grupo/proveedor y «Borrar todo» pasan a **descartar en bloque con Deshacer** (C5); el borrado real queda solo en la vista Historial (§3).
- Fila móvil (P4): descarte con **✕ de 44 px sobre la tarjeta + toast «Deshacer»** (`FilaContinuar.svelte:76-90` se amplía; hoy sin borrado).

### Estados con `EstadoVista`

- `EstadoVista` (`EstadoVista.svelte:11`, variante `vacio|error|cargando`) ya se usa en `BarraLateral.svelte:239-254` (historial vacío/error/cargando) y `GridFavoritos.svelte:36-44`. La vista Historial lo reusa para vacío/error/cargando.
- `FilaContinuar`/`TarjetaContinuar` se mantienen para «Continuar viendo» (fila móvil, sin borrado; `FilaContinuar.svelte:216`).

---

## 6. Impacto en scripts de UI (`verificar_ui.mjs` y `a11y_auditoria.mjs`)

Archivos en `docs/investigacion/ui/` — **NO se tocan** (solo se listan y se atribuyen líneas).

### Modos de `verificar_ui.mjs` (rangos verificados)

Procedimiento reproducible:

1. `grep -n "^async function" docs/investigacion/ui/verificar_ui.mjs` → cada modo comienza en su `async function NAME()` y termina en la línea anterior al siguiente modo.
2. `grep -n "\.barra\.cajon" docs/investigacion/ui/verificar_ui.mjs` → **33 líneas** (el informe T103 decía 45; ese recuento no se contrastó con el script y es incorrecto).
3. Cada línea se asigna a la función (modo) que la contiene.
4. Reconciliación con el inventario: el inventario citaba `shell` en 691 y `favoritos` en 5410; **ambos son incorrectos** — los reales son `shell` 694 y `favoritos` 5790.

Rangos (inicio = `async function`, fin = siguiente inicio − 1):
`shell` 694–953 · `cabecera` 954–1185 · `buscador` 1186–1443 · `filas` 1444–1753 · `continuar` 1754–1999 · `busqueda` 2000–2830 · `cta` 2831–3218 · `episodios` 3219–3589 · `orden` 3590–4084 · `reproductor` 4085–4493 · `siguiente` 4494–4910 · `pantallacompleta` 4911–5789 · `favoritos` 5790–6256 · `estados` 6257–6948 · `rendimiento` 6949–final (~7071). Dispatch al final.

Nota: `filas()` (1444) vive entre `buscador` (1186) y `continuar` (1754); los rangos del informe T103 (que englobaban `buscador` hasta 1753) no se correspondían con el archivo.

### Atribución de las 33 líneas con `.barra.cajon`

| Modo | Líneas | Qué desaparece / cambia / se añade al quitar el cajón |
|------|--------|-------------------------------------------------------|
| `shell` | 785, 789, 862 (3) | «Historial abre el cajón», «Escape cierra el cajón», envoltorio `.barra.cajon .envoltorio`. **Desaparecen** las 3 comprobaciones del cajón. |
| `continuar` | 1941 (1) | `.barra.cajon .grupo .papelera` (comprobaciones E). **Cambia**: la papelera de grupo ahora descarta en bloque (C5), no borra. |
| `cta` | 3039, 3043 (2) | `waitForSelector('.barra.cajon')` / `querySelector('.barra.cajon')`. **Cambia**: objetivo pasa a ser la vista/pestaña Historial, no el cajón. |
| `pantallacompleta` | 5479, 5487, 5758, 5782, 5787 (5) | `querySelector('.barra.cajon')`, `enCajon`, `waitForSelector('.barra.cajon .envoltorio')`, conteo de envoltorios. **Desaparecen/cambian** (objetivo = vista Historial). |
| `favoritos` | 5966, 5980, 5984, 5986, 5989, 5997, 6002, 6007, 6022, 6053, 6061, 6070, 6090, 6253 (14) | Deslizar y borrar (`envoltorio .borrar`) dentro de `.barra.cajon`. **Desaparecen** las 14 comprobaciones de interacción con el cajón. La línea 6253 está dentro del helper `abrirCajonEstado` (definido en 6251–6255, textualmente en el rango de `favoritos`, pero llamado por `estados` en 6556). |
| `estados` | 6557, 6558, 6566, 6574, 6575, 6583, 6605, 6606 (8) | `.barra.cajon .estado-vista`, `.btn`, `.cuerpo`, `.esqueleto` (error/vacío/cargando, 360 px). **Cambian**: objetivo pasa a la vista Historial (no cajón). |

Total contrastado: **33 líneas** (`shell` 3 + `continuar` 1 + `cta` 2 + `pantallacompleta` 5 + `favoritos` 14 + `estados` 8). No se incluyen recuentos que no se hayan contrastado con el script: el informe T103 hablaba de 45 líneas y atribuía 5536 (inexistente), 6032 (`m.cajonAbierto`, sin `.barra.cajon`) y dejó sin asignar rangos; todo eso se corrige aquí.

`abrirCajonEstado`: se define en `verificar_ui.mjs:6251–6255` (entre `favoritos` y `estados`, textualmente dentro del rango de `favoritos`) y es llamado por `estados` en `verificar_ui.mjs:6556`. Al quitar el cajón, este helper deja de tener sentido en ambos modos.

### Otras referencias a grepear (sin recuentos nuevos no contrastados)

- `drawerOpen`: `verificar_ui.mjs` (5538 `cajonAbierto:`, 6032 `m.cajonAbierto`) y `a11y_auditoria.mjs` (`auditarCajonFoco`, 557–598, foco del cajón). **Desaparecen** con el cajón.
- `abrirCajon`: `verificar_ui.mjs:5780–5782` (modo `pantallacompleta`). Desaparece.
- Botón «Historial» de la barra inferior: `BarraInferior.svelte:72` (`bind:this={botonHistorial}`, `onHistorial={irAHistorial}` `App.svelte:199`). Cambia a navegación de pestaña.
- «Cerrar historial»: `BarraLateral.svelte:196` (`fondo-cajon`, `aria-label="Cerrar historial"`). **Desaparece**.
- `fila-continuar` y «Continuar viendo»: `FilaContinuar.svelte:76-90` y `verificar_ui.mjs` modo `continuar`. **Se mantienen** (fila Continuar no se toca en T103b).
- `a11y_auditoria.mjs`: `auditarCajonFoco` (557–598) desaparece; `sembrarHistorial` (116) se mantiene. La fuga de foco del `<body>` (`PROGRESO.md:140`) desaparece al eliminar el cajón modal.

**Regla de calidad:** no inventar recuentos; usar solo las 33 líneas contrastadas con `grep` y los rangos contrastados con `^async function`.

---

## 7. Partición final T104–T107b

T103b diseña; T104–T107b implementan. Partición corregida (incluye TODO el trabajo: almacén db, filtro y métodos en núcleo + `app.go`, bindings, `api.ts` y `historial.ts`, vista Historial con el cajón aún presente, retirada del cajón, cambios de Continuar, actualización de `verificar_ui.mjs` y `a11y_auditoria.mjs`, borrado de `Chip.svelte` y ajuste de `tactiles`).

| Tarea | Alcance | Archivos que toca | Depende de | Comprobación | Riesgo | Bindings / tests Go |
|-------|---------|-------------------|------------|--------------|--------|---------------------|
| **T104** | Almacén de descartados en `db` (C1) + `DeleteEpisode` para borrar un episodio | `internal/db/descartados.go` (+ `descartados_test.go`), `internal/db/db.go` (`DeleteEpisode`) | T103b | `go test ./internal/db/...`, `go vet`, `gofmt -l .` | Bajo (nuevo archivo, patrón `favoritos.go`) | No regenera bindings. +10–14 tests (`descartados_test.go`) + pruebas de `DeleteEpisode` |
| **T105** | Filtro de Continuar en `internal/app` (C2/C3/C4) + métodos núcleo (`DescartarContinuarClaves`, `RestaurarContinuarClaves`, `HistorialCompleto`, `BorrarProgresoEpisodio`), purga de descartes en `BorrarHistorialTodo` y 4 métodos Wails en `app.go` (16 → 20) | `internal/app/nucleo.go`, `internal/app/continuar.go` (+ tests), `internal/models/v12.go` (`ContinuarClave`), `app.go` | T104 | `go test ./internal/app/...`, `go test -race ./internal/app/...`, `go vet`, `gofmt -l .` | Medio (cambia semántica de `HistorialReciente`/`GetRecentProgress`; C4: `Retomar` sin cambios) | No regenera bindings aún. **8** tests nuevos (real) |
| **T106** | Bindings + `api.ts`: 4 métodos nuevos (total 16 → 20; `app.go` ya los tiene desde T105) + consumir en `historial.ts` | `frontend/src/api.ts`, `frontend/src/historial.ts`; regenerar `frontend/wailsjs/**` | T105 | `npm run build`/`check` (frontend), `go build ./...`, `go vet` | Medio (regenerar bindings; `npm run check` falla si falta `wailsjs`, `AGENTS.md`) | Regenera bindings. Sin tests Go nuevos |
| **T107** | Vista Historial real (cajón **aún presente**): pestaña `pestanaHome='historial'`, `EstadoVista`, borrado real con Deshacer (C7), `HistorialCompleto` | `frontend/src/views.ts`, `ui.ts`, `App.svelte`, `BarraLateral.svelte`, vistas nuevas de Historial | T106 | `npm run check`, modos UI `favoritos`/`estados`/`busqueda` | Alto (nueva vista, navegación, `EstadoVista`; no mezclar con retirada del cajón) | — |
| **T107a** | Retirada del cajón + cambios de Continuar: quitar `drawerOpen`/`inert`/velo/`onCerrarCajon`/`irAHistorial`, barra lateral con descarte (C5), fila móvil con ✕ + toast (P4) | `frontend/src/App.svelte`, `ui.ts`, `BarraLateral.svelte`, `BarraInferior.svelte`, `FilaContinuar.svelte`/`TarjetaContinuar.svelte`, `historial.ts` | T107 | `npm run check`, modos UI `shell`/`continuar`/`reproductor`/`estados`/`buscador` (§6) | Medio-alto (`inert`, foco, navegación; tarea independiente de T107 por corrección 8) | — |
| **T107b** | Cierre: actualizar `verificar_ui.mjs` y `a11y_auditoria.mjs` según §6, borrar `Chip.svelte` y ajustar `tactiles` (T108), `PROGRESO.md`, `docs/firmas/`, bitácora | `docs/investigacion/ui/*.mjs`, `frontend/src/Chip.svelte` (y ajuste de `tactiles`), `PROGRESO.md`, `docs/firmas/db.md` | T104–T107a | `git status --short` limpio de código de producto; scripts UI en modo `capturar`/`comparar` | Bajo-medio | — |

**Fusión sugerida**: T104+T105 podrían fusionarse (ambas son backend `internal`, comparten el almacén y el filtro), reduciendo a T104 (db+app), T106 (bindings+frontend api), T107 (vista+quitar cajón), T107b (cierre). Justificación: comparten el almacén de descartados y el filtro de Continuar. Sin embargo, se mantienen separadas porque T105 cambia la semántica de `GetRecentProgress` (riesgo medio) y merece su propio ciclo de tests antes de tocar los bindings (T106).

**T107 y T107a NO se fusionan**: corrección 8 («no mezcles vista nueva y retirada del cajón»); son riesgos altos independientes (`inert`/foco se verifica con modos UI distintos en §6).

**Cuándo se regeneran bindings**: tras T106 (los 4 nuevos métodos Wails; `app.go` ya los expone desde T105). `npm run build`/`check` en frontend fallarán hasta regenerar (`frontend/wailsjs/**` es generado, NO EDITAR, `AGENTS.md`).

**Recuento tests Go**: referencia 437 `--- PASS` (`PROGRESO.md:101`); T104 +18 → **455**; T105 +8 → **466** (real). No se borra ningún test existente. Frontend: **157** tests `.ts` totales (resumen T102).

---

## 8. Decisiones cerradas de producto (P1–P5)

Resoluciones del humano (ya no son abiertas):

| P | Pregunta | Resolución | Dónde queda |
|---|----------|------------|-------------|
| P1 | Estructura de la vista Historial | **Series agrupadas con episodios anidados.** `HistorialCompleto` devuelve todos los episodios (`db.GetProgress("")`); el frontend agrupa por serie. | §4, §5 |
| P2 | «Borrar todo» en Historial; borrar serie/proveedor; Deshacer | **«Borrar todo» con confirmación previa**; borrar serie/proveedor en Historial **conserva su Deshacer actual** (`deshacerBorrado`, re-guarda progreso); los descartes en Continuar tienen Deshacer (`RestaurarContinuarClaves`). | §3, §5 |
| P3 | `Chip.svelte` (huérfana, 0 usos) | Se **borra como código muerto en el cierre** (T107b); `tactiles` deja de esperar `.chip`. | §7 (T107b) |
| P4 | Descarte desde la fila móvil | **Botón ✕ de 44 px sobre la tarjeta + toast «Deshacer»**. | §5, §7 (T107a) |
| P5 | Orden y etiqueta de los 4 destinos de `BarraInferior`; pestaña de escritorio | Orden **sin cambios**: Descubrir, Buscar, Favoritos, Historial; pestaña de escritorio **«Historial»**. | §5, §7 (T107a) |

### Decisiones abiertas (qué realmente sigue abierto)

Ninguna de producto. «Borrar todo» de la barra lateral (Continuar) quedó resuelto en T105: el frontend arma **una sola lista** de claves desde `$historial` y llama a `DescartarContinuarClaves` (un único lote; el «Deshacer» es `RestaurarContinuarClaves` con esas mismas claves).

Todo lo demás de P1–P5 y C1–C9 está cerrado.

---

## 9. Huecos y dudas

1. `HistorialCompleto`: resuelto — devuelve **todos** los episodios (`db.GetProgress("")`, `db.go:171`), no uno por anime. Cierra la nota de §4 del informe T103.
2. `GetProgress("")` con almacén cerrado: cerrado → `(nil, ErrCerrado)` (`db.go:175-177`). Cierra el Hueco 1 del informe T103.
3. `BorrarProgresoEpisodio`: firma exacta `(provider, animeID, episodeID string) (int, error)` en `app.go`; db `DeleteEpisode(provider, animeID, episodeID string) (int, error)` en `internal/db/db.go`. **Implementado:** `DeleteEpisode` en T104 y el método del núcleo + Wails en T105 (valida los tres campos antes de tocar db).
4. Condición de montaje de `BarraLateral` en estrecho: `$vista !== 'reproductor' && !$isNarrow` (`App.svelte:167`) — pendiente de confirmar en T107/T107a (ver §5).
5. Foco del `<body>` desaparece con el cajón; confirmar que la pestaña Historial de escritorio no reintroduzca trampas de foco (T107a). **(inferencia)**

---

## 10. Comprobación prevista (T103b, solo docs)

- `git status --short` debe mostrar solo: `docs/investigacion/diseno_historial.md` (modificado) y `PROGRESO.md` (modificado).
- `git diff --name-only -- "*.go" frontend` vacío (sin tocar código ni tests).
- El documento no contiene caracteres `\u4e00-\u9fff`.
