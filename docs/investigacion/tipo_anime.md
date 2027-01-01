# Informe T100 — `Type`: qué expone cada sitio en búsqueda, Home y detalle

Spike de solo lectura (sin cambios de código ni de frontend). Cada cifra lleva el comando que la reproduce; se ejecutó sobre los fixtures reales de `testdata/`. Todo lo que no se pudo verificar contra un fixture se marca como "no verificado" y no se infirió.

## Metodología

- Se inspeccionó con `grep`/`Select-String` acotado sobre los fixtures crudos (no se pegaron archivos completos).
- AnimeAV1 entrega `__data.json` en formato devalue (nodos indexados): algunos objetos de categoría se definen una vez y los ítems los referencian por índice, por lo que no siempre es posible contar ocurrencias por valor con `grep` simple.
- No se capturó ningún fixture nuevo (todos existían) y no se usó `curl.exe`.

---

## 1. JKAnime

### 1.1 Búsqueda — `internal/scraper/jkanime/testdata/search.html` (10 ítems)

**¿Hay tipo en el listado?** SÍ.
**Clave / selector:** `<li class="anime">` dentro de cada tarjeta de resultado.
**Valores distintos y recuento (todos los ítems del fixture):**

| Valor del sitio | Recuento |
|---|---:|
| Serie | 5 |
| Pelicula | 4 |
| Especial | 1 |

Total: 10 (coincide con `grep -c '<li class="anime">' search.html` → 10).

**Comando que lo reproduce:**
```
grep -oE '<li class="anime">(Serie|Pelicula|Especial)</li>' internal/scraper/jkanime/testdata/search.html | sort | uniq -c
```

**Fragmento citado:**
```
<li class="anime">Serie</li>
<li class="anime">Pelicula</li>
<li class="anime">Especial</li>
```

### 1.2 Home emisión — `internal/scraper/jkanime/testdata/home_directorio_emision.html` (JSON `var animes`, 30 ítems)

**¿Hay tipo en el listado?** SÍ.
**Claves:** `"tipo"` y `"type"` dentro de cada objeto de `var animes`.
**Valores distintos y recuento:**

| Clave | Valor | Recuento |
|---|---|---:|
| tipo | Serie | 29 |
| tipo | ONA | 1 |
| type | TV | 29 |
| type | ONA | 1 |

Total: 30 ítems.

**Comandos que lo reproducen:**
```
grep -oE '"tipo":"(Serie|ONA)"' internal/scraper/jkanime/testdata/home_directorio_emision.html | sort | uniq -c
grep -oE '"type":"(TV|ONA)"' internal/scraper/jkanime/testdata/home_directorio_emision.html | sort | uniq -c
```

**Fragmento citado:**
```
"slug":"kanojo-no-tomodachi","type":"ONA","status":"currently",...,"tipo":"ONA",...
"slug":"ao-no-hako-season-2","type":"TV","status":"currently",...,"tipo":"Serie",...
```

### 1.3 Home recientes — `internal/scraper/jkanime/testdata/home_portada.html` (`.custom_thumb_home`, 32 ítems)

**¿Hay tipo en el listado?** SÍ.
**Selector:** `<p class="badge X"> Y </p>` dentro de `.custom_thumb_home > .card-info`.
**Valores distintos y recuento:**

| Clase del badge | Valor pintado | Recuento |
|---|---|---:|
| TV | Serie | 11 |
| ONA | ONA | 5 |
| OVA | OVA | 7 |
| Movie | Pelicula | 9 |

Total: 32 (11+5+7+9).

**Comando que lo reproduce:**
```
grep -oE '<p class="badge (TV|ONA|Movie|OVA)"> (Serie|ONA|Pelicula|OVA) </p>' internal/scraper/jkanime/testdata/home_portada.html | sort | uniq -c
```

**Fragmento citado:**
```
<p class="badge TV"> Serie </p>
<p class="badge ONA"> ONA </p>
<p class="badge OVA"> OVA </p>
<p class="badge Movie"> Pelicula </p>
```

### 1.4 Detalle — `internal/scraper/jkanime/testdata/detail.html` y `detail_movie.html`

**¿Hay tipo?** SÍ, solo en detalle (no aplica a listado).
**Selector:** `<li rel="tipo"><span>Tipo:</span> X</li>`.
**Valores:** `Serie` en `detail.html`, `Pelicula` en `detail_movie.html` (dos apariciones cada uno: ficha principal y bloque relacionado).

**Comando que lo reproduce:**
```
grep -oE '<li rel="tipo"><span>Tipo:</span> (Serie|Pelicula)</li>' internal/scraper/jkanime/testdata/detail.html internal/scraper/jkanime/testdata/detail_movie.html | sort | uniq -c
```

**Fragmento citado:**
```
<li rel="tipo"><span>Tipo:</span> Serie</li>
<li rel="tipo"><span>Tipo:</span> Pelicula</li>
```

---

## 2. AnimeAV1

AnimeAV1 es SvelteKit SSR; la vía principal es `<ruta>/__data.json` en formato devalue (PageData + Unflatten). Los objetos de categoría suelen definirse una vez en la tabla de nodos y los ítems los referencian por índice, por lo que **los recuentos por valor en listados no se pudieron obtener con `grep` simple** (se marcan "no verificado" cuando corresponde).

### 2.1 Búsqueda — `internal/scraper/animeav1/testdata/search.html` (11 resultados)

**¿Hay tipo en el listado?** SÍ en crudo (pero `resultadosAnime` no lo mapea a `models.Anime`; véase §4).
**Clave cruda:** `results[].category` → índice de `categoriesIdsMap`.
**`categoriesIdsMap`:** `{"1":a,"2":b,"3":d,"4":c,"5":{id:5,name:"ONA",slug:"ona",malId:"ONA"}}` donde:
- `a` = TV Anime (`slug:"tv-anime"`, `malId:"TV"`)
- `b` = Película (`slug:"pelicula"`, `malId:"Movie"`)
- `c` = Especial (`slug:"especial"`, `malId:"TV Special"`)
- `d` = OVA (`slug:"ova"`, `malId:"OVA"`)
- `5` = ONA (`slug:"ona"`, `malId:"ONA"`)

**`results[].category` y recuento (índices de devalue):**

| Índice (categoría) | Recuento |
|---|---:|
| a → TV Anime | 5 |
| b → Película | 4 |
| c → Especial | 1 |
| d → OVA | 1 |
| (ninguno) → ONA | 0 |

Total: 11 (5+4+1+1).

**Comando que lo reproduce:**
```
grep -oE 'category:[a-d]' internal/scraper/animeav1/testdata/search.html | sort | uniq -c
```

**Fragmento citado (línea 92 del fixture):**
```
categoriesIdsMap:{"1":a,"2":b,"3":d,"4":c,"5":{id:5,name:"ONA",slug:"ona",malId:"ONA"}},...
...id:"195",title:"Bleach",...,categoryId:1,slug:"bleach",category:a,...   (TV Anime)
...id:"908",title:"Bleach Movie 4: Jigoku-hen",...,categoryId:2,slug:"bleach-movie-4-jigoku-hen",category:b,...   (Película)
...id:"2835",title:"Bokutachi wa Benkyou ga Dekinai...",...,categoryId:3,slug:"...",category:d,...   (OVA)
...id:"2829",title:"Taiho Shichau zo...",...,categoryId:4,slug:"...",category:c,...   (Especial)
```

### 2.2 Home emisión — `internal/scraper/animeav1/testdata/home_catalogo_emision_data.json` (`results`, total 111, 21 visibles en la página)

**¿Hay tipo en el listado?** SÍ en crudo (pero `resultadosAnime` no lo mapea a `models.Anime`; véase §4).
**Clave cruda:** `categoryId`/`category` por resultado.
**Objetos de categoría definidos en el fixture (los 5):** TV Anime (`id:6`), Película (`id:114`), OVA (`id:119`), Especial (`id:123`), ONA (`id:41`).
**Valores distintos observados:** TV Anime, Película, OVA, Especial, ONA (todos los 5 están presentes en el fixture).

**Recuento por valor:** NO VERIFICADO. El fixture es devalue de una sola línea: los objetos de categoría se definen una vez y los ítems los referencian por índice numérico. `grep -oE ',[0-9]+,"[a-z0-9-]+",{'` solo capturó 3 firmas válidas (categoryId 1, 5 y un 0 sospechoso fuera del mapa `1..5`), insuficiente para contar por ítem.

**Comando que confirma la presencia de las 5 categorías:**
```
grep -oE '\{"id":[0-9]+,"name":[0-9]+,"slug":[0-9]+,"malId":[0-9]+\}' internal/scraper/animeav1/testdata/home_catalogo_emision_data.json | sort | uniq -c
```
Resultado: 5 objetos distintos (TV Anime, Película, OVA, Especial, ONA), cada uno ≥1 vez.

**Fragmento citado:**
```
...,"categoryId":6,...,"category":8},"4479","Battle Spirits [Re]: Zekkai no Kuu",...,1,"battle-spirits-re-zekkai-no-kuu",{"id":6,"name":9,"slug":10,"malId":11},"TV Anime","tv-anime","TV",...
```

### 2.3 Home recientes — `internal/scraper/animeav1/testdata/home_portada_data.json` (`latestMedia`, tope 20)

**¿Hay tipo en el listado?** SÍ en crudo (pero `itemsHome` no lo mapea a `models.Anime`; véase §4).
**Clave cruda:** `category` por ítem (forma `{"category":3,"genres":6,"id":25,"slug":26,...}`).
**Valores distintos observados:** TV Anime (`1,"TV Anime"`), ONA (`5,"ONA"`). Algunos ítems (p. ej. Frieren) refs. categoría por índice sin nombre en línea.

**Recuento por valor:** NO VERIFICADO (mismo motivo de devalue que Home emisión).

**Comando que reproduce los nombres en línea:**
```
grep -oE ',[0-9]+,"(TV Anime|ONA|Película|OVA|Especial)"' internal/scraper/animeav1/testdata/home_portada_data.json | sort | uniq -c
```
Resultado: `1,"TV Anime"` ×1, `5,"ONA"` ×1 (solo los que llevan nombre en línea; hay más ítems con índice sin nombre resuelto en este corte de grep).

**Fragmento citado (forma del ítem de latestMedia):**
```
latestMedia":367,...,[2,30],{"category":3,"genres":6,"id":25,"slug":26,"startDate":27,"status":4,"synopsis":28,"title":29},...1,"TV Anime",...   (One Piece, TV Anime)
...{"category":31,...},...3560,"sousou-no-frieren-2nd-season","2026-01-16",...   (Frieren, categoría por índice 31 sin nombre en línea en este corte)
```

### 2.4 Detalle — `internal/scraper/animeav1/testdata/detail_*.json` (9 archivos)

**¿Hay tipo?** SÍ, solo en detalle (no aplica a listado).
**Clave:** `media.category.slug` (código: `internal/scraper/animeav1/detail.go:114-115` lee `categoria["slug"]` y `detail.go:132` asigna `Type: tipo`).
**Valores distintos y recuento (todos los fixtures de detalle):**

| slug del sitio | Nombre pintado | Archivos | Recuento |
|---|---|---|---:|
| tv-anime | TV Anime | detail_data, one-piece, battle-spirits-re-zekkai-no-kuu, gintama-season-1 | 4 |
| pelicula | Película | detail_movie, girls-band-cry-movie | 2 |
| ova | OVA | ajin-ova, one-piece-film-strong-world-episode-0 | 2 |
| especial | Especial | boku-no-hero-academia-more | 1 |

Total: 9 archivos de detalle.

**Comando que lo reproduce:**
```
for f in internal/scraper/animeav1/testdata/detail_*.json; do grep -oE '"(TV Anime|Película|OVA|Especial|ONa|ONA)"' "$f"; done | sort | uniq -c
```
*(Nota: el nombre real viaja como valor de cadena asociado al objeto `category`; el slug es el campo que el scraper usa como `Type`.)*

**Fragmento citado (detail_data.json):**
```
"categoryId":3,"category":40   (categoria es índice de devalue; resuelve a slug "tv-anime")
```

---

## 3. Vocabulario de equivalencias (valor del sitio → valor propuesto de `models`)

`models` usa hoy `series|movie|ova|special|unknown` (`models.AnimeDetail.Type`, `internal/models/models.go:29`).

| Sitio | Valor del sitio | Propuesto `models` | Nota |
|---|---|---|---|
| JKAnime | Serie | series | `normalizarTipo` lo resuelve (detail.go:224) |
| JKAnime | Pelicula | movie | `normalizarTipo` (detail.go:226; sin tilde) |
| JKAnime | Especial | special | `normalizarTipo` (detail.go:230) |
| JKAnime | ONA | **unknown (hueco)** | `normalizarTipo` no tiene caso "ona" → cae a `unknown` (detail.go:246) |
| JKAnime | OVA | ova | solo vía contains (detail.go:239); no aparece en búsqueda/home recientes de los fixtures |
| AnimeAV1 | tv-anime | series | slug crudo, sin normalizar (detail.go:115) |
| AnimeAV1 | pelicula | movie | slug crudo, sin normalizar |
| AnimeAV1 | ova | ova | slug crudo |
| AnimeAV1 | especial | special | slug crudo |
| AnimeAV1 | ona | **desconocido/hueco** | slug "ona" no tiene caso en `kindEpisodio` ni normalización a `models` |
| AnimeAV1 | (malId) TV Special | special | `malId:"TV Special"` acompaña a Especial |

**Huecos identificados:** ONA no existe como valor propio de `models` (ni en `normalizarTipo` de JKAnime ni en AnimeAV1); "Película" con tilde (AnimeAV1) vs "Pelicula" sin tilde (JKAnime); "TV Special" como `malId` de Especial en AnimeAV1.

---

## 4. Estado actual del código (solo lectura, para dimensionar el cambio)

- `models.Anime` **no tiene campo `Type`** (`internal/models/models.go:7-11`: solo `Title`, `CoverURL`, `Provider`). El campo `Type` existe solo en `models.AnimeDetail` (`models.go:29`, json `"type"`).
- `models.Anime{}` se construye sin `Type` en 6 sitios:
  - `internal/scraper/animeav1/animeav1.go:102` (vacío) y `:153` (búsqueda, `resultadosAnime`)
  - `internal/scraper/animeav1/home.go:182` (`itemsHome`, usado por Home emisión y recientes)
  - `internal/scraper/jkanime/home.go:192` y `:228` (Home)
  - `internal/scraper/jkanime/search.go:86` (búsqueda)
- `AnimeDetail.Type` se rellena hoy así:
  - JKAnime: `normalizarTipo(textoSinEtiqueta(campos["tipo"]))` → `detail.go:99` (normaliza a `series|movie|ova|special|unknown`).
  - AnimeAV1: slug crudo `categoria["slug"]` → `detail.go:114-115`, asignado en `detail.go:132` (`Type: tipo`).
- Frontend: `frontend/src/etiquetas.ts` traduce `AnimeDetail.type` (`etiquetaTipo`) y `frontend/src/VistaDetalle.svelte:186` lo pinta (`$currentDetail?.type`). No hay `.type` en ítems de listado (el modelo `Anime` no lo tiene).
- Tests que tocan `Type`: `internal/scraper/jkanime/detail_test.go`, `internal/scraper/jkanime/detail_integration_test.go`, `internal/scraper/animeav1/detail_test.go`, `internal/scraper/animeav1/animeav1_integration_test.go`, `internal/app/app_e2e_integration_test.go`, entre otros.

---

## 5. Conclusiones (tabla por fuente y lista)

| Proveedor | Origen | ¿Tipo en el listado? | Clave / selector | Conclusión |
|---|---|---|---|---|
| JKAnime | Búsqueda | SÍ | `<li class="anime">` | (a) disponible en el listado: Serie / Pelicula / Especial |
| JKAnime | Home emisión | SÍ | `var animes` → `"tipo"` / `"type"` | (a) disponible: Serie / ONA (y TV / ONA) |
| JKAnime | Home recientes | SÍ | `.custom_thumb_home` → `<p class="badge">` | (a) disponible: Serie / ONA / OVA / Pelicula |
| JKAnime | Detalle | — | `<li rel="tipo">` | solo en detalle: Serie / Pelicula |
| AnimeAV1 | Búsqueda | SÍ (crudo) | `results[].category` → `categoriesIdsMap` | (a) disponible en crudo: TV Anime / Película / Especial / OVA (sin ONA) |
| AnimeAV1 | Home emisión | SÍ (crudo) | `categoryId` / `category` por resultado | (a) disponible en crudo: los 5 (TV Anime, Película, OVA, Especial, ONA) |
| AnimeAV1 | Home recientes | SÍ (crudo) | `latestMedia[].category` | (a) disponible en crudo: TV Anime / ONA (al menos) |
| AnimeAV1 | Detalle | — | `media.category.slug` | solo en detalle: tv-anime / pelicula / ova / especial |

**Resumen:** ninguna fuente está en el caso (c) "ausente" ni en el (b) "solo en detalle" para el dato crudo — todos exponen el tipo en el listado en bruto. Sin embargo, **ningún listado lo materializa en `models.Anime`** (el modelo de dominio de listado no tiene `Type`), por lo que en la práctica el Home y la búsqueda no entregan tipo al frontend; solo el detalle (`AnimeDetail.Type`) lo tiene hoy.

**Alternativas (sin decidir, coste aproximado):**
- Dejar vacío el `Type` en los listados (coste cero ahora, pero sin tipo en Home/búsqueda).
- Añadir `Type` a `models.Anime` y parsearlo en cada scraper de listado (coste: tocar `models`, 6 sitios de construcción, 4 selectores/claves distintos, regenerar bindings TS de `frontend/wailsjs`).

---

## 6. Decisiones abiertas

1. ¿Añadir `Type` a `models.Anime` (hoy solo en `AnimeDetail`)? Implica regenerar `frontend/wailsjs` y respetar etiquetas JSON snake_case.
2. ¿Normalizar los valores de AnimeAV1 (slug `tv-anime`→series, `pelicula`→movie, etc.) o dejar el slug crudo como `Type`?
3. ¿Qué hacer con ONA? `normalizarTipo` de JKAnime la deja en `unknown`; AnimeAV1 usa slug `ona`. ¿Se añade `ona` como valor propio de `models` (series|movie|ova|ona|special|unknown)?
4. ¿Rellenar `Type` en Home y búsqueda de ambos proveedores (parsear `<li class="anime">`, `<p class="badge">`, `var animes` `"tipo"`/`"type"`, `results[].category`, `categoryId`/`category`, `latestMedia[].category`) o dejar vacío en esos listados?
5. Vocabulario final propuesto: `series|movie|ova|ona|special|unknown` (T100 contempla `ona`; hoy no existe en `models` ni en `normalizarTipo`).

---

## 7. Desviaciones

- Ningún archivo de producto tocado (`*.go`, `frontend/**`, fixtures, scripts `.mjs` intactos).
- No se capturó ningún fixture nuevo: todos los requeridos por T100 existían en `testdata/`.
- No se usó `curl.exe` (no fue necesario).
- `git status --porcelain` vacío antes de iniciar; tras este informe solo aparecerán `docs/investigacion/tipo_anime.md` y `PROGRESO.md`.
