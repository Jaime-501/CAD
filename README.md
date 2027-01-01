# Comfort Anime Desktop

Aplicación de escritorio para Windows (la ventana se titula **CAD · Comfort Anime Desktop**) que te permite **buscar anime, explorar novedades, ver la lista de episodios y reproducirlos** en una interfaz cuidada y personalizable, con tu progreso y tus favoritos guardados en tu equipo.

![Inicio](docs/img/Inicio.png)

## Capturas

### Búsqueda

![Búsqueda](docs/img/Busqueda.png)

### Detalles y episodios

![Detalles](docs/img/Detalles.png)

### Historial

![Historial](docs/img/v1.5/historial/historial_1280.png)

### Reproductor

![Reproductor](docs/img/Reproduccion.png)

### Temas visuales

Elige entre **6 temas persistentes** desde el selector de la barra de título (**Esmeralda**, **Cyberpunk**, **Cute Pastel**, **Cinnamoroll**, **Pixel Art** y **Sólido** con color libre).

| Esmeralda | Cyberpunk | Cute Pastel |
|---|---|---|
| ![Tema Esmeralda](docs/img/v1.7/temas/home_esmeralda_1280.png) | ![Tema Cyberpunk](docs/img/v1.7/temas/home_cyberpunk_1280.png) | ![Tema Cute Pastel](docs/img/v1.7/temas/home_cute_1280.png) |

| Cinnamoroll | Pixel Art | Sólido |
|---|---|---|
| ![Tema Cinnamoroll](docs/img/v1.7/temas/home_cinnamoroll_1280.png) | ![Tema Pixel Art](docs/img/v1.7/temas/home_pixelart_1280.png) | ![Tema Sólido](docs/img/v1.7/temas/home_solido_oscuro_1280.png) |

### Vista en ventana estrecha (`< 900 px`)

<img src="docs/img/v1.5/historial/historial_360.png" alt="Vista móvil con barra de navegación inferior" width="280" />

## Qué puedes hacer

- **Buscar rápido:** escribe el nombre de una serie para buscar a la vez en **JKAnime** y **AnimeAV1** (los resultados de JKAnime aparecen primero). Campo unificado con lupa, botón limpiar `✕` y atajos **`Ctrl+K`** / **`/`**.
- **Descubrir novedades:** filas por proveedor (**En emisión** y **recientes** de JKAnime y AnimeAV1) con **insignias de tipo** (`Serie`, `Película`, `OVA`, `ONA`, `Especial`) en cada tarjeta y botón **Actualizar**. Si un proveedor falla, el otro sigue visible y puedes pulsar **Reintentar**.
- **Ver el detalle y navegar episodios:** ficha *Hero* con portada, fondo ambiental y sinopsis plegable en pantallas estrechas. La lista de episodios carga de forma progresiva, permite invertir el orden (ascendente/descendente) y, en series largas, incluye **chips de rangos** (`1 – 50`…) y el campo **Ir a ep…**.
- **Reproducir en la app:** selector de servidor/calidad, **filtro de idioma (`Todos / SUB / DUB`)**, subtítulos cuando la fuente los incluye y tira compacta **«A continuación en…»** para cambiar de episodio sin salir del reproductor.
- **Saltar al siguiente episodio:** botón **Siguiente ▸** (o la tecla **N**), atenuado mientras reproduces y resaltado al llegar al 90 % del episodio. No aparece en películas ni en el último episodio.
- **Ver en pantalla completa:** botón propio (44 × 44 px) o **doble clic sobre el vídeo**. Todo el marco (incluyendo el chip **Siguiente ▸**) y la ventana pasan a ocupar el monitor; pulsa el mismo botón o **Esc** para salir.
- **Retomar desde «Continuar viendo»:** en escritorio (`≥ 900 px`), la barra lateral izquierda (contraíble a un rail de `60 px`) agrupa tus series activas por proveedor y retoma con un clic. Quitar una tarjeta (botón `✕` o gesto de deslizar) **solo la oculta de esa fila** sin borrar tu historial real, con aviso **Deshacer** durante 5 segundos; volverá a aparecer si reproduces un episodio nuevo.
- **Gestionar tu «Historial» completo:** tercera pestaña del inicio con todas las series y episodios vistos agrupados por serie. Permite abrir cualquier episodio directamente, borrar episodios individuales o series enteras (con **Deshacer**) o **borrar todo el historial** con confirmación.
- **Marcar favoritos:** pulsa la estrella en la vista de detalle y encuéntralos en la pestaña **★ Favoritos** del inicio.
- **Personalizar la ventana y el tema:** barra de título `Frameless` minimalista (arrastrable, botón *Siempre encima*, minimizar/maximizar/cerrar, esquinas redondeadas nativas y Aero Snap en Windows 11/10) y **6 temas visuales** persistentes (`Esmeralda`, `Cyberpunk`, `Cute Pastel`, `Cinnamoroll`, `Pixel Art` y `Sólido` con selector de color libre).
- **Usarla en una ventana estrecha (`< 900 px`):** la barra lateral se sustituye por una **barra de navegación inferior** (**Descubrir**, **Buscar**, **Favoritos**, **Historial**) que lleva directamente a cada sección. Cabecera compacta fija, sinopsis plegable con **Ver más**, barra de acción fija (**Continuar** / **Reiniciar**) y objetivos táctiles de al menos 44 px.

## Instalación

1. Ve a la sección [**Releases**](../../releases) de este repositorio y descarga el archivo `.zip` de la última versión.
2. Descomprímelo en la carpeta que quieras.
3. Ejecuta `miapp.exe`. No necesita instalador.

**Requisitos:** Windows 11 (usa el componente WebView2, que ya viene incluido). En Windows 10 puede que tengas que instalar [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/) por tu cuenta.

> **Aviso de Windows (SmartScreen):** como el ejecutable no está firmado digitalmente, Windows puede mostrar "Windows protegió su PC". Pulsa **Más información → Ejecutar de todas formas**. Si quieres verificar que el archivo es el original, compara su suma SHA256 con la que aparece en las notas de la release (`Get-FileHash archivo.zip` en PowerShell).

## Cómo se usa

1. Al abrir la app verás el inicio con novedades; haz clic en una serie o pulsa **`Ctrl+K`** / **`/`** para buscar por nombre.
2. Haz clic en una serie para ver sus episodios y, si quieres, márcala con la estrella de favoritos.
3. Haz clic en un episodio para reproducirlo; si un servidor no carga, filtra por **`SUB/DUB`** o elige otro servidor.
4. El progreso se guarda automáticamente cada pocos segundos. Para retomar, usa la barra lateral **«Continuar viendo»** (o la pestaña **Historial** para ver todos tus episodios).
5. Para ocultar una serie de **«Continuar viendo»** pulsa `✕` o desliza la tarjeta; tienes 5 segundos para **Deshacer**. Para borrar episodios concretos o todo tu historial, ve a la pestaña **Historial**.

## Tus datos

La app solo guarda tu historial de visualización, tus descartes de «Continuar viendo», tus favoritos y una caché temporal de carátulas/fichas en tu propio equipo:

- `%AppData%\miapp\comfort_anime.db` — base de datos **SQLite** local en modo WAL (`watch_progress`, `favorites`, `continuar_descartados` y caché persistente de Home/detalle; los enlaces de vídeo nunca se guardan). Si vienes de una versión anterior con `historial.json`/`favoritos.json`, se migran automáticamente y se conservan como `.bak`.
- `%AppData%\miapp.exe\` — carpeta del motor de la interfaz (WebView2). Se crea sola; puedes ignorarla.

No hay cuentas ni registro, y la app no envía tus datos a ningún servidor propio.

## Problemas frecuentes

| Problema | Qué hacer |
|---|---|
| **No aparecen resultados** | Prueba con otro nombre o espera un momento: los sitios de origen pueden estar caídos o haber cambiado. |
| **El episodio no carga** | Elige otro servidor en el selector (o prueba otro idioma `SUB/DUB`). Si ninguno funciona, vuelve a intentarlo más tarde. |
| **Un servidor aparece como "iframe"** | Es un reproductor externo incrustado: funciona, pero **no guarda tu progreso**. |
| **Quité una serie de «Continuar viendo» por error** | Tienes 5 segundos para pulsar **Deshacer**; además, tu historial real sigue intacto en la pestaña **Historial**. |
| **"Continuar" no abre el último que vi** | Desde el detalle elige el episodio de mayor número con progreso. Para retomar el último que viste, usa **«Continuar viendo»** o la pestaña **Historial**. |
| **El botón Siguiente ▸ se ve atenuado** | Es intencional mientras reproduces para no distraer; pasa el ratón o pausa y se aclara. |
| **El inicio no muestra un proveedor** | Pulsa **Reintentar** o **Actualizar**; el sitio puede estar caído. |
| **Mi historial de una versión anterior** | Se conserva y se migra automáticamente a SQLite al primer arranque. |

## Limitaciones conocidas

- Solo para **Windows**.
- Hay dos fuentes de contenido: **JKAnime** y **AnimeAV1**, que se buscan a la vez (los resultados de JKAnime van primero). Si uno de los sitios cae, sigue funcionando el otro.
- Algunos servidores de vídeo son **iframes sin resolver**: se ven, pero no guardan tu progreso.
- En las fuentes **iframe**, el botón de pantalla completa del reproductor embebido solo amplía ese iframe (sin el chip **Siguiente ▸**). Para la pantalla completa de la app, usa el **botón propio** del reproductor o doble clic sobre el vídeo.
- Si un sitio cambia su estructura, la búsqueda o la reproducción pueden dejar de funcionar hasta que se actualice la app.

## Aviso legal

Este es un proyecto **personal y educativo**. La aplicación **no aloja, almacena ni distribuye ningún contenido audiovisual**: solo consulta sitios web de terceros y muestra lo que esos sitios ofrecen. Eres responsable de usarla conforme a las leyes de tu país y a los términos de los sitios que consultes. Los nombres y las marcas pertenecen a sus respectivos dueños, y este proyecto no está afiliado a ninguno de ellos.

## Para desarrolladores

Compilar desde el código, estructura del proyecto, tests y cómo publicar versiones: consulta [`docs/DESARROLLO.md`](docs/DESARROLLO.md).
