// Package models define los modelos de dominio compartidos entre el backend,
// los providers del scraper y el frontend. Todos se serializan a JSON con
// etiquetas en minúsculas y snake_case (Wails usa encoding/json).
package models

// Anime es el resultado de una búsqueda o de una sección del Home (lo que ve
// la UI en la cuadrícula). Type se normaliza con NormalizeType
// (series|movie|ova|ona|special|unknown); "" significa que ese listado no
// informa del tipo (T101).
type Anime struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	CoverURL string `json:"cover_url"`
	Provider string `json:"provider"`
	Type     string `json:"type"`
}

// EpisodeKind distingue entre episodio de serie, película y especial.
type EpisodeKind string

const (
	KindEpisode EpisodeKind = "episode"
	KindMovie   EpisodeKind = "movie"
	KindSpecial EpisodeKind = "special"
)

// AnimeDetail son los metadatos completos de una serie o película.
// Type se normaliza con NormalizeType (series|movie|ova|ona|special|unknown)
// y nunca queda vacío: sin dato es "unknown" (T08/T101).
type AnimeDetail struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	Provider      string   `json:"provider"`
	Type          string   `json:"type"`
	Status        string   `json:"status"`
	Genres        []string `json:"genres"`
	Synopsis      string   `json:"synopsis"`
	Cover         string   `json:"cover"`
	TotalEpisodes int      `json:"total_episodes"`
}

// Episode es un episodio, película o especial de una serie.
// Para Kind==KindMovie el Number es 0: el identificador es el propio "movie".
type Episode struct {
	ID        string      `json:"id"`
	Number    int         `json:"number"`
	Title     string      `json:"title"`
	Thumbnail string      `json:"thumbnail"`
	Kind      EpisodeKind `json:"kind"`
}

// ResourceType es el tipo de recurso de vídeo recibido del extractor.
type ResourceType string

const (
	ResourceHLS    ResourceType = "hls"
	ResourceMP4    ResourceType = "mp4"
	ResourceIframe ResourceType = "iframe"
)

// Subtitle es una pista de subtítulos asociada a un VideoSource.
type Subtitle struct {
	URL  string `json:"url"`
	Lang string `json:"lang"`
}

// Idiomas estructurados de una fuente. No es un enum: un proveedor sin
// idioma (JKAnime) o uno cuyo sitio no lo declara deja Language vacío.
const (
	LanguageSub = "SUB"
	LanguageDub = "DUB"
)

// VideoSource es una fuente reproducible. Las URLs son temporales:
// nunca se cachean ni se persisten (regla general 9).
//
// Language es el dato estructurado del idioma (SUB/DUB), la fuente de
// verdad para la interfaz y para cualquier filtro futuro: la etiqueta
// visible la compone el frontend a partir de Server + Language y nadie
// debe parsearla (T33).
type VideoSource struct {
	URL       string            `json:"url"`
	Type      ResourceType      `json:"type"`
	Quality   string            `json:"quality"`
	Server    string            `json:"server"`
	Language  string            `json:"language,omitempty"`
	Headers   map[string]string `json:"headers"`
	Referer   string            `json:"referer"`
	Subtitles []Subtitle        `json:"subtitles,omitempty"`
}

// WatchProgress es el progreso de visualización de un episodio (T22).
type WatchProgress struct {
	AnimeID       string  `json:"anime_id"`
	EpisodeID     string  `json:"episode_id"`
	CurrentTime   float64 `json:"current_time"`
	TotalDuration float64 `json:"total_duration"`
	IsWatched     bool    `json:"is_watched"`
	// Campos de T40: permiten pintar la barra lateral y resolver "retomar"
	// sin pedir el detalle de cada anime; un registro antiguo de
	// historial.json los trae en cero y sigue cargando igual. Sin omitempty,
	// por convención del proyecto.
	Provider      string `json:"provider"`
	AnimeTitle    string `json:"anime_title"`
	CoverURL      string `json:"cover_url"`
	EpisodeNumber int    `json:"episode_number"`
	UpdatedAt     int64  `json:"updated_at"`
}

// EpisodeBatch es un lote de episodios emitido por streaming (T09/T20).
// Done marca el lote final, con o sin Err.
type EpisodeBatch struct {
	AnimeID  string    `json:"anime_id"`
	Batch    int       `json:"batch"`
	Episodes []Episode `json:"episodes"`
	Done     bool      `json:"done"`
	Err      string    `json:"err"`
}
