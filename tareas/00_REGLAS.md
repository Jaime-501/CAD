# Reglas comunes del proyecto

Se aplican a TODAS las tareas. Léelas antes de empezar.

## Layout de paquetes (obligatorio)

```text
main.go                   entrada Wails; incrusta frontend/dist (//go:embed)
app.go                    capa Wails: traduce llamadas ↔ núcleo           (T37)
internal/
  app/                    núcleo: orquestación testeable, sin Wails       (T37)
    nucleo.go             registro, proxy, caché, historial, favoritos, Home
    retomar.go            "Retomar" y "Siguiente ▸"                       (T46)
    portabilidad_test.go  guardia P2/P3 con go/parser
    nucleo_sqlite_test.go tests de integración SQLite + caché L2          (T104)
    app_e2e_test.go       E2E offline (flujo completo / AnimeAV1)
    *_integration_test.go  E2E y smoke con red real (tag integration)
  logx/                   # slog + redacción de secretos                  (T01)
    logx.go
  httpx/                  # cliente HTTP, errores, reintentos             (T02)
    httpx.go  errors.go  retry.go
  models/                 # modelos de dominio                            (T03, T05)
    models.go  ids.go  v12.go
  scraper/                # SOLO interfaz Provider y registro             (T04)
    provider.go  registry.go
    embeds/               # resolutores neutros de embeds de terceros     (T60)
      embeds.go  mp4upload.go
      testdata/           # HTML crudo sanitizado de los embeds
    animeav1/             # todo lo de AnimeAV1 (paquete animeav1)
      animeav1.go  detail.go  devalue.go  episodes.go  home.go  sources.go
      testdata/           # fixtures __data.json y HTML crudos
    jkanime/              # todo lo de JKAnime (paquete jkanime)
      jkanime.go  search.go  detail.go  episodes.go  episode_page.go
      exceptions.go  home.go
      testdata/           # fixtures HTML/JSON crudos
      extractors/         # paquete extractors
        extractor.go  jkplayer.go  jkphp.go  servers.go
        mediafire.go  normalize.go  selector.go
        testdata/         # fixtures HTML de servidores
  stream/                 # proxy local de streaming                      (T19)
    stream.go  manifiesto.go  reenvio.go  sesiones.go  red.go
    testdata/             # manifiestos .m3u8 de prueba
  cache/                  # caché en memoria con TTL                      (T21)
    cache.go
  db/                     # persistencia SQLite comfort_anime.db (WAL, sin CGO) (T99–T103, T118c)
    driver_sqlite.go      registro del driver modernc.org/sqlite          (T99)
    sqlite.go             apertura, DSN, PRAGMAs y respaldo .db.bak       (T100)
    migrations.go         PRAGMA user_version = 2 y DDL transaccional     (T100, T118c)
    db.go                 DB compartida, Close (WAL) y sub-repositorios   (T101–T103, T118c)
    repository_progress.go  repositorio watch_progress                    (T101, T118b)
    repository_favorites.go repositorio favorites                         (T101)
    descartados.go        tipos y helpers puros de continuar_descartados  (T118c)
    repository_descartados.go repositorio continuar_descartados (v2)      (T118c)
    importer.go           migración transaccional JSON → SQLite (.bak)    (T102)
    repository_cache.go   caché persistente L2 http_cache (Home/Detalle)  (T103)
docs/
  firmas/                 # firmas reales por paquete (httpx.md, models.md, ...)
  investigacion/          # notas de investigación (animeav1.md, home.md)
  img/                    # capturas para la documentación
  BITACORA.md             # historial; NO se lee por defecto
  DESARROLLO.md           # guía de desarrollo
  PROGRESO_v1.0.md … PROGRESO_v1.5.md  PROGRESO_v1.5.1.md  PROGRESO_v1.6.md  PROGRESO_v1.7.md  PROGRESO_embeds_adds.md  # historiales
tareas/
  archivo/                # fichas cerradas (T01–T118e)
frontend/
  index.html              # documento HTML (meta referrer no-referrer, lang="es")
  src/
    api.ts                # ÚNICO punto de acceso al backend (P4)
    stores.ts  main.ts  views.ts  ui.ts  style.css
    favoritos.ts  historial.ts  home.ts  retomar.ts  toasts.ts
    etiquetas.ts  deslizar.ts  ventana.ts  revelar.ts  vite-env.d.ts (+ *.test.ts)
    pantallacompleta.ts  pantallacompleta.test.ts   # T91: ventana ↔ Fullscreen API
    ventana_nativa.ts    ventana_nativa.test.ts     # T106: estado ventana Frameless
    temas_puro.ts        temas.ts  temas.test.ts    # T108: motor de 6 temas + color libre
    App.svelte  Vista*.svelte  Tarjeta*.svelte  Boton*.svelte
    BarraLateral.svelte  FilaAnimes.svelte  GridFavoritos.svelte
    SelectorFuente.svelte  Toast.svelte
    # nuevos en la serie v1.4.0 (T69–T89):
    BarraInferior.svelte  CabeceraVista.svelte  BarraAccion.svelte
    FilaContinuar.svelte  TarjetaContinuar.svelte
    Icono.svelte  Btn.svelte  Chip.svelte  Insignia.svelte
    Esqueleto.svelte  EstadoVista.svelte
    # nuevos en la serie v1.7.0 (T106–T117):
    BarraTitulo.svelte  SelectorTema.svelte  FilaSiguientes.svelte
    assets/               # logo (las fuentes locales vienen de npm)
  wailsjs/                # bindings generados por Wails — NO EDITAR
```

Regla de dependencias entre paquetes (sentido único, prohibido el ciclo):

```text
models  ←  httpx  ←  extractors          ←  scraper/jkanime  ←  internal/app  ←  app.go
                  ←  scraper (interfaz)  ←  scraper/jkanime
                  ←  embeds              ←  scraper/jkanime
                                         ←  scraper/animeav1
logx ← (todos)
```

- `extractors` no importa `jkanime`; recibe `httpx.HTTPDoer` por parámetro.
- `jkanime` importa `extractors`; `animeav1` **no** importa `jkanime` (ni `extractors`).
- `embeds` es un paquete **neutro**: solo importa `models`, `httpx` y `logx` (nunca `jkanime`, `extractors` ni `animeav1`), de modo que ambos proveedores puedan consumirlo por igual (T60).
- `models` no importa a nadie del proyecto.
- `internal/app` (el núcleo) importa scraper, `scraper/jkanime`, `scraper/animeav1`, `extractors`, cache, db, httpx, models y stream; **no** importa `github.com/wailsapp/*` (P2). `app.go` es la única capa que habla con Wails.

---

## Reglas de portabilidad (T37, aplican a todas las tareas futuras)

1. **P1.** La lógica nueva va en `internal/**`, nunca en `package main`.
2. **P2.** `internal/**` no importa `github.com/wailsapp/*`.
3. **P3.** `os.UserConfigDir`/`os.UserHomeDir` solo se llaman en `app.go` (único punto); el núcleo recibe el directorio de datos por parámetro.
4. **P4.** El frontend habla con el backend solo a través de `frontend/src/api.ts` (ningún otro archivo importa `wailsjs`).
5. **P5.** El vídeo se entrega siempre como `VideoSource` (con `Headers`/`Referer`); el frontend no asume que exista el proxy.
6. **P6.** UI nueva sin depender de hover ni de anchos fijos.
7. **P7.** Funciones solo de escritorio (ventana, bandeja, diálogos) viven en `main.go`/`app.go`.

P2 y P3 tienen guardia ejecutable: `internal/app/portabilidad_test.go` recorre `internal/**` con `go/parser` y falla si aparece un import de `github.com/wailsapp/` o una llamada a `os.UserConfigDir`/`os.UserHomeDir`.

---

## Reglas generales

1. No depender de una única regex para obtener vídeo.
2. Separar extracción de servidores de resolución del recurso final.
3. Mantener cookies, User-Agent y sesión durante todo el flujo.
4. Inyección de dependencias (`httpx.HTTPDoer` + `httptest.Server`) para aislar los tests de la red.
5. El frontend nunca se bloquea esperando peticiones largas (`runtime.EventsEmit`).
6. No tocar `frontend/wailsjs/**` salvo en las tareas de regeneración de bindings (T23, T47).
7. **Regla de escape:** si necesitas modificar un archivo fuera de la lista "Puedes tocar", DETENTE y repórtalo (archivo, motivo, cambio propuesto). No improvises.
8. **Puerta de calidad global** (se cumple en cada tarea que toque Go): `gofmt -l .` sin salida, `go vet ./...`, `go test ./...`. En tareas con concurrencia (marcadas con 🔒) añade `go test -race ./...`.
9. Los enlaces de vídeo son temporales: **nunca** se cachean ni se persisten.
10. Nunca se registran en logs cookies, tokens CSRF ni cabeceras `Authorization`/`Set-Cookie`.

---

## Documentación y estado

- `PROGRESO.md` es lo único que se lee siempre: estado de tareas, pendientes activos y desviaciones que afectan a tareas futuras.
- Las **firmas reales** viven en `docs/firmas/<paquete>.md`. Lee solo las de los paquetes de los que depende tu tarea. Donde un archivo de tarea diga "firmas registradas en PROGRESO.md", entiende `docs/firmas/`.
- Si una firma anotada no coincide con el código, **manda el código** (`go doc ./internal/<paquete>`).
- `docs/BITACORA.md` no se lee por defecto; solo se consulta si necesitas el historial de una decisión.
- Actualiza `PROGRESO.md` y `docs/firmas/` en cada hito: al terminar fixtures, implementación y tests.
- Al cerrar la tarea, mueve a `docs/BITACORA.md` lo que ya no afecte a tareas futuras.

## Fixtures y pruebas

11. **Nunca inventes HTML ni selectores.** Los parsers se escriben contra fixtures reales en `testdata/`. Si no existe un fixture real, detente y repórtalo. Si debes usar HTML artificial (por ejemplo, un caso que el sitio no ofrece), indícalo en las desviaciones de `PROGRESO.md`.
12. Los fixtures son la respuesta **cruda** del servidor, no el DOM renderizado. Se sanean cookies, tokens CSRF y parámetros firmados de URLs. No se descargan vídeos.
13. Los tests normales nunca usan la red: usan `httptest.Server` con fixtures. Los smoke tests con red van en un archivo aparte `*_integration_test.go` con `//go:build integration` (permitido aunque no figure en "Puedes tocar").
14. Lee solo tu tarea, sus dependencias y las firmas de esos paquetes. Consulta tareas posteriores solo para definir una firma que ellas consumirán; no adelantes su implementación.
15. Si sale de tu alcance un cambio mínimo y necesario (por ejemplo, registrar un extractor), repórtalo en lugar de editarlo en silencio, salvo que el prompt lo autorice.

## Regla de higiene al cerrar una serie (T90)
Al cerrar una serie se mueven las notas largas a `docs/PROGRESO_vX.Y.md`,
se deja una línea por tarea en `PROGRESO.md`, no se conservan bloques
de comprobación y las fichas cerradas van a `tareas/archivo/`.
