# Changelog

## 1.8.0

Integración de la serie **Historial y tipo de anime** sobre la base SQLite + temas + ventana `Frameless` de `v1.7.0`. El esquema SQLite sube a **`user_version = 2`** (tabla `continuar_descartados`) y `app.go` pasa de 16 a **20 métodos Wails**.

### Añadido

- **Vista «Historial»**: tercera pestaña en Home (`VistaHistorial.svelte`, `TarjetaSerieHistorial.svelte`) con listado completo agrupado por serie y borrado individual por episodio (`GetHistorialCompleto`, `BorrarProgresoEpisodio`).
- **Insignia de tipo de anime**: `models.Anime.Type` + `models.NormalizeType` (`series|movie|ova|ona|special|unknown`) rellenados sin peticiones extra en JKAnime y AnimeAV1 y mostrados en `TarjetaAnime` mediante `<Insignia>`.
- **Descartar en «Continuar viendo» con «Deshacer»**: descartar un anime de la fila lo oculta sin borrar el historial real, con opción de restaurar (`DescartarContinuarClaves`, `RestaurarContinuarClaves`).
- **Tabla `continuar_descartados` en SQLite (esquema v2)**: migración transaccional `v1 → v2` (y `v0 → v1 → v2`) en `internal/db/migrations.go` y repositorio `internal/db/repository_descartados.go` compartiendo la conexión única de `Nucleo`.

### Cambiado

- **«Continuar viendo» ya no borra el historial**: la acción de descarte solo oculta la serie en la fila; el historial completo se conserva y vuelve a aparecer si hay progreso nuevo (`updated_at > dismissed_at`).
- **Cajón lateral retirado en móvil (`< 900 px`)**: la barra inferior navega directamente a la pestaña «Historial»; `BarraLateral` queda solo para escritorio (`>= 900 px`).

### Corregido

- **Badge `Special` de JKAnime**: `esClaseDeTipo` ahora reconoce `special` en la portada de recientes.
- **Carga del Historial móvil**: estando ya en Home, cambiar a la pestaña «Historial» dispara `cargarHistorialCompleto()` de forma reactiva sin quedarse en «Cargando historial…».
- **Filtros `Todos / SUB / DUB` táctiles**: en `SelectorFuente.svelte` los chips de filtro de idioma pasan a alto mínimo `--tap` (`44 px`).

## 1.7.0

Salto UX/UI de escritorio, **ventana `Frameless` personalizada** en Windows 11/10 y **motor de 6 temas visuales** persistentes. Sin cambios en el núcleo Go, en SQLite ni en los 16 métodos de Wails (el único `.go` modificado respecto a la v1.6.0 es `main.go` con opciones declarativas de ventana).

### Añadido

- **Ventana `Frameless` minimalista en Windows 11/10** (T106–T107): barra de título propia (`BarraTitulo.svelte`, `--wails-draggable`) con subtítulo contextual, botón *Siempre encima* (pin), minimizar, maximizar/restaurar y cerrar; conserva las esquinas redondeadas nativas, sombra Aero y Aero Snap (`DisableFramelessWindowDecorations: false`). Se oculta automáticamente en pantalla completa.
- **Motor de 6 temas visuales persistentes** (T108–T109): `Esmeralda` (base), `Cyberpunk` (HUD táctico), `Cute Pastel` (claro), `Cinnamoroll` (claro), `Pixel Art 16-bit` y `Sólido` (mate con selector de color libre y contraste WCAG automático de texto sobre el acento). Incluyen popover `SelectorTema.svelte` en la barra de título (escritorio) y acceso en modo estrecho (`< 900 px`), además de sincronización con el marco claro/oscuro de la ventana nativa.
- **Navegación rápida de episodios por rangos** (T113): chips `1 – 50`… (`Chip.svelte`) y campo `Ir a ep…` para saltar directamente a un episodio sin alterar las alturas intrínsecas de `TarjetaEpisodio.svelte`.
- **Reproductor Pro** (T114–T115): chips de filtro de idioma `Todos / SUB / DUB` en `SelectorFuente.svelte`, doble clic en `<video>` sincronizado con el `.marco` a pantalla completa y tira compacta `FilaSiguientes.svelte` («A continuación en…») para cambiar de episodio sin salir del reproductor.
- **Verificación UI y accesibilidad por tema** (T116): `verificar_ui.mjs` pasa de 20 a **21 modos** (añadido `temas`; `pantallacompleta` suma el caso `M` para `dblclick` en `<video>` → `.marco`); `verificar_ui.mjs` y `a11y_auditoria.mjs` aceptan `CHROME_PATH` opcional (Chrome del sistema con `playwright-core`) y `a11y_auditoria.mjs` acepta `A11Y_THEME`.

### Mejorado

- **Ficha Hero de detalle** (T112): backdrop ambiental con contraste AA, esqueleto de carga sin CLS y acciones `Continuar / Empezar + Reiniciar` en escritorio (manteniendo `BarraAccion` fija en `< 900 px`).
- **Buscador, Home y rail lateral contraído** (T110–T111): campo de búsqueda unificado con lupa, botón limpiar `✕` y atajos `Ctrl+K` / `/`; píldora `▶` en hover de `TarjetaAnime`; CTAs accionables en estados vacíos; y rail colapsado útil de `60 px` con mini-fichas interactivas.
- **Higiene semántica y Design System** (T110): eliminación de `<main>` anidado, `alt=""` en `TarjetaAnime`, `--fav` dorado en `BotonFavorito` e iconos unificados con `<Icono>`.

### Corregido

- **Indicador `"0 episodios"` en JKAnime** (T112): la ficha de detalle ya no muestra `"0 episodios"` durante la carga inicial cuando la primera tanda aún no ha llegado.
- **Contraste AA en temas (T116)**: ajustes en `frontend/src/style.css` para `--brand-400`/`--brand-600` en `cute` (`#be185d`/`#9d174d`) y `cinnamoroll` (`#0369a1`/`#075985`), `--text-3` en `pixelart` (`#b0bed4`), y texto claro (`#f8fafc`) en `.marco .cargando-overlay` para los temas claros `cute` y `cinnamoroll`.

## 1.6.0

Migración de la persistencia local de archivos JSON a **SQLite embebido** en Go puro (sin CGO), con migración automática segura desde `historial.json`/`favoritos.json` y caché persistente de metadatos. Sin cambios en la interfaz ni en los 16 métodos de Wails.

### Añadido

- **Persistencia local en SQLite** (`comfort_anime.db`, `modernc.org/sqlite` v1.59.0, 100 % Go puro sin CGO, T99–T101): una única conexión compartida en modo **WAL** (`synchronous = NORMAL`, `foreign_keys = ON`, `busy_timeout = 5000`, `_txlock=immediate`), esquema `user_version = 1` con respaldo automático `.bak` ante corrupción.
- **Migración automática transaccional (`Zero Data Loss`)** (T102): en el primer arranque tras actualizar, importa `historial.json` y `favoritos.json` dentro de una única transacción SQL y los renombra a `.json.bak` solo tras el `COMMIT` correcto; ante JSON corrupto respalda con aviso para no bloquear el arranque.
- **Caché persistente L2 en SQLite** (`http_cache`, T103–T104): conserva secciones del Home y fichas de detalle **completas** (`Complete == true`, TTL de 10 min) entre reinicios. Las fuentes de vídeo (`VideoSource`) **nunca** se cachean ni se persisten (Regla General 9).

### Cambiado

- El almacenamiento de historial y favoritos pasa de `historial.json`/`favoritos.json` a las tablas `watch_progress` y `favorites` dentro de `%AppData%\miapp\comfort_anime.db`, con vaciado limpio del WAL (`PRAGMA wal_checkpoint(TRUNCATE)`) al cerrar la app.

## 1.5.1

Versión de mantenimiento: corrige la restauración del scroll del detalle en móvil y deja
al día la verificación visual. Sin cambios en Go ni en los bindings.

### Corregido

- **Scroll del detalle en móvil** (T97/T97b): al volver a un detalle desde un episodio, la
  lista quedaba **52 px más abajo** de donde estaba porque el botón «Ver más» de la sinopsis
  aparecía un frame después de restaurar la posición. Ahora la sinopsis se mide de forma
  síncrona al montar el detalle, así que el botón ya existe cuando se restaura el scroll
  (desviación 0 px a 360 px; a 1280 px no hay botón y la geometría no cambia).

## 1.5.0

Pantalla completa real del dispositivo desde el reproductor.

### Añadido

- **Botón «Pantalla completa» sobre el marco del reproductor** (T91–T93): lleva todo el
  marco (vídeo o iframe, el chip «Siguiente ▸» y los avisos) a pantalla completa y, a la
  vez, pone la **ventana** de la app en pantalla completa real del dispositivo. Es un botón
  propio, de 44×44, con `aria-pressed` y etiqueta que alterna entre «Pantalla completa» y
  «Salir de pantalla completa»; se oculta bajo el aviso de carga y respeta
  `prefers-reduced-motion`.
- **El chip «Siguiente ▸» sigue visible y operativo en pantalla completa**, tanto con HLS/MP4
  como con un iframe (clic y tecla **N** sin salir).
- **Salida por el mismo botón o con Esc**; «Atrás», cambiar de episodio o cerrar el
  reproductor restauran la ventana (el sincronizador es idempotente y tiene en cuenta los
  eventos que llegan tarde).

### Cambiado

- **El control nativo de pantalla completa del vídeo se oculta**
  (`controlsList="nofullscreen"` + pseudoelemento `::-webkit-media-controls-fullscreen-button`)
  y lo sustituye el botón propio, que abarca todo el marco.

> **Límite conocido:** en las fuentes **iframe**, el botón interno del reproductor embebido
> sigue pidiendo pantalla completa **solo de su iframe** (sin el chip «Siguiente ▸»). El
> botón propio y la ventana nativa funcionan igual.

## 1.4.0

Rediseño y enfoque móvil de la interfaz. La app ahora se adapta a ventanas
estrechas (móvil y tableta) con una navegación inferior, y **el escritorio
conserva su geometría**: las tarjetas, la rejilla de episodios, la barra lateral
y la cabecera se mantienen igual por encima de 900 px de ancho.

### Añadido

- **Barra de navegación inferior en modo estrecho** (T73): en ventanas de menos de 900 px desaparece la hamburguesa y aparece una barra fija con cuatro destinos (Descubrir, Buscar, Favoritos e Historial) que reutiliza el cajón de historial. La barra marca el destino activo con `aria-current` y un indicador superior, y respeta el área segura del dispositivo.
- **Cabecera compacta de detalle y reproductor** (T74): un único componente con «Atrás», título de una línea con elipsis y la estrella de favoritos; en móvil la cabecera del detalle queda fija al bajar.
- **Fila «Continuar viendo» en el inicio móvil** (T77): las últimas series vistas, con portada, progreso y acceso directo al episodio pendiente.
- **Ficha de detalle con sinopsis plegable** (T79): portada enmarcada, metadatos en insignias, géneros en una línea con desplazamiento y un botón «Ver más» para leer la sinopsis completa en pantallas estrechas.
- **Barra de acción fija «Continuar / Reiniciar»** (T80): en móvil, los accesos al episodio se quedan pegados encima de la barra inferior, siempre al alcance del pulgar.
- **Orden de episodios ascendente/descendente** (T82): un botón invierte la presentación de la rejilla de episodios sin alterar la carga ni el progreso.
- **Sistema de tokens y primitivas de interfaz** (T70, T71, T72): paleta esmeralda, escala tipográfica, tipografías locales **Inter** (texto) y **Outfit** (títulos) por subconjunto latino, espacio en múltiplos de 4, objetivos táctiles de 44 px, conjunto de iconos y componentes base (botón, chip, insignia, esqueleto y estado vacío/error/cargando).
- **Estados unificados** (T86): inicio, detalle, reproductor y cajón comparten los mismos estados de carga, error y vacío, con aviso de reintento.
- **Accesibilidad AA** (T88): una sola cabecera de nivel 1 por vista sin saltos de jerarquía, nombres accesibles en todos los controles, contraste verificado en texto normal, con foco y en hover, anillo de foco visible y `aria-busy` en los estados de carga.
- **Trampa de foco del cajón** (T89): con el historial abierto en móvil, el contenido de fondo y la barra inferior quedan inertes, así que el teclado no sale del cajón.

### Cambiado

- **Paleta esmeralda** en toda la app: se retira la paleta gris anterior y los colores, radios y sombras pasan a los tokens del nuevo sistema.
- **Tipografías locales Inter y Outfit** (subconjunto latino, sin peticiones a Google Fonts) en lugar de Nunito.
- **Rejilla de resultados de búsqueda** (T78): dos columnas en móvil, tres en tableta y rejilla automática en escritorio, con contador de resultados y esqueletos sin salto de layout.
- **Tarjeta de episodio** (T81): miniatura 16:9, insignia de estado, franja de progreso y altura constante por rango de columnas.
- **Chip «Siguiente ▸» del reproductor** (T84): pasa a objetivo táctil de 44 px y se recoloca para no tapar el vídeo.

### Corregido

- **Fondo dividido** (T71): la franja azul que aparecía al final de la página desaparece; el fondo es uniforme en toda la ventana.
- **Cajón opaco** (T73b): el historial ya no deja traslucir el contenido ni el pie «Borrar todo».
- **Idioma de la página** (T89): `<html lang="es">` (antes declaraba inglés).
- **Foco del cajón** (T89): el teclado ya no puede salir del cajón abierto hacia la barra inferior o el contenido de fondo.

## 1.3.0

### Añadido

- **Revelado animado de las tarjetas de episodio** (T65): al entrar en el viewport, cada tarjeta aparece con una animación breve de opacidad y desplazamiento, escalonada por columna de la fila; respeta `prefers-reduced-motion: reduce` (sin animación) y no se repite al volver del reproductor. La lógica de retardos vive en `ventana.ts` y la acción de revelado en `revelar.ts`.

### Corregido

- **Scroll del detalle separado por proveedor + slug** (T66): la clave de scroll del detalle y del reproductor incluye ahora el proveedor, así que «bleach» en JKAnime y en AnimeAV1 ya no comparten posición de desplazamiento.
- **Restauración del scroll del detalle al recargar la lista** (T67): al volver a un detalle cuyos episodios se recargan por lotes, la posición guardada se restaura en cuanto la lista alcanza la altura necesaria (y se cancela si el usuario hace un gesto), en vez de quedarse arriba.
- **Altura reservada de las tarjetas de episodio** (T65): `contain-intrinsic-size` pasa de `auto 210px` a `auto 170px` (la altura real medida), eliminando el salto de scroll al entrar tarjetas fuera de pantalla.

## 1.2.1

### Añadido

- **Botón "Siguiente ▸" discreto durante la reproducción** (T57): en el reproductor, cuando el siguiente episodio está listo el botón queda translúcido y desenfocado hasta que se le pasa el ratón o recibe el foco con el teclado; nunca es discreto al llegar al 90 % del episodio (resaltado) y respeta `prefers-reduced-motion`. (La mejora no figuraba en el CHANGELOG: la 1.2.0 no tenía entrada.)

### Corregido

- **Carátula del historial al retomar** (T58): al retomar un anime desde la barra lateral mientras el detalle aún cargaba (o con otro anime abierto), la tarjeta del historial ya no perdía la portada: título y portada se toman en cascada (detalle actual del mismo anime → registro en memoria → vacío).
- **Contador de favoritos al arrancar** (T58): "★ Favoritos (N)" muestra el recuento real desde el arranque de la app, sin esperar a abrir la pestaña (con un único reintento si el backend aún no respondía).

## 1.2.0

### Añadido

- **Nombre visible "CAD · Comfort Anime Desktop"** en la ventana (el ejecutable sigue siendo `miapp.exe`).
- **Inicio "Descubrir"** por proveedor (JKAnime y AnimeAV1): filas de "En emisión" y de novedades con carrusel, botón "Actualizar" y "Reintentar" si un proveedor falla.
- **Barra lateral "Continuar viendo"** con el historial agrupado por proveedor, ordenado por recencia, con barra de progreso. Un clic retoma el episodio donde lo dejaste (o abre el siguiente si ya lo viste).
- **Borrado del historial**: ✕ por anime, deslizar, borrar por proveedor y borrar todo, con aviso "Deshacer".
- **Favoritos**: estrella en el detalle y pestaña "★ Favoritos" con cuadrícula (se guardan en `favoritos.json`).
- **Botón "Siguiente ▸"** en el reproductor (también con la tecla N), resaltado al llegar al 90 %.

### Cambiado

- El historial guarda ahora proveedor, título, portada, número de episodio y fecha (`updated_at`). Los `historial.json` anteriores siguen cargando.

## 1.1.0

### Añadido

- **AnimeAV1 como segundo proveedor completo** (búsqueda, detalle, episodios y fuentes de vídeo), junto a JKAnime. El sitio SvelteKit se lee por `__data.json` y los episodios llegan por lotes de 50.
- **Búsqueda combinada**: JKAnime y AnimeAV1 se consultan en paralelo; los resultados de JKAnime van primero y un proveedor caído no deja sin respuesta.
- **Selector de idioma SUB/DUB** en las fuentes de vídeo de AnimeAV1 (`language` en las fuentes, etiquetas del selector `Servidor · Idioma · Calidad`).
- **Reproducción HLS de AnimeAV1** vía proxy local: el manifiesto se deriva sin peticiones extra y el proxy inyecta la cabecera `Sec-Fetch-Site: same-origin` que los segmentos exigen.
- E2E de AnimeAV1 (offline y con red) que demuestran el flujo completo: búsqueda combinada → detalle por lotes → fuentes → manifiesto y segmento por el proxy.

### Corregido

- **Aislamiento del progreso por proveedor**: como `bleach` existe en los dos proveedores, la ficha, los episodios y el progreso (`Continuar`) se filtran por el prefijo del episodio (`<proveedor>:`); abrir el mismo slug en JKAnime y en AnimeAV1 ya no reutiliza la ficha ni el progreso del otro (bug encontrado y corregido en T34).

### Eliminado

- **AnimeFLV retirado**: proveedor de solo búsqueda eliminado del registro, del código y de la documentación. El sentinel genérico `scraper.ErrNoDetails` se conserva para futuros proveedores.
