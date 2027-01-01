package models

import "strings"

// NormalizeType traduce el tipo de obra que publica cada sitio al
// vocabulario único de models: series|movie|ova|ona|special|unknown.
//
// Es tolerante con mayúsculas, espacios y tildes ("Película" = "Pelicula") y
// conserva la tolerancia a variantes con texto extra que ya tenía el scraper
// de JKAnime ("Serie TV", "Ova 2"). Una cadena vacía o en blanco devuelve ""
// (el listado no informa del tipo); en cambio, un valor presente que no se
// reconoce devuelve "unknown". "ona" solo se acepta por igualdad exacta
// ("ona"/"onas"): no se busca como subcadena porque aparece dentro de muchas
// palabras.
func NormalizeType(raw string) string {
	t := minusculasSinAcentos(raw)
	switch t {
	case "":
		return ""
	case "serie", "series", "tv", "tv serie", "tv series", "tv anime", "tv-anime", "anime":
		return "series"
	case "pelicula", "movie", "film":
		return "movie"
	case "ova":
		return "ova"
	case "ona", "onas":
		return "ona"
	case "especial", "especiales", "special", "tv special", "tv-special":
		return "special"
	}
	// Tolerancia a variantes con texto extra ("Serie TV", "Película OVA").
	switch {
	case strings.Contains(t, "pelicula") || strings.Contains(t, "movie") || strings.Contains(t, "film"):
		return "movie"
	case strings.Contains(t, "ova"):
		return "ova"
	case strings.Contains(t, "especial") || strings.Contains(t, "special"):
		return "special"
	case strings.Contains(t, "serie"):
		return "series"
	}
	return "unknown"
}

// minusculasSinAcentos baja a minúsculas y quita las tildes y la ñ para
// comparar el tipo del sitio sin depender de la forma exacta en que el autor
// lo escriba ("Película" = "Pelicula").
func minusculasSinAcentos(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	return acentosReemplazados.Replace(s)
}

// acentosReemplazados cubre las vocales tildadas y la ñ del español.
var acentosReemplazados = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
)
