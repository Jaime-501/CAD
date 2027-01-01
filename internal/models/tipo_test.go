package models

import "testing"

// TestNormalizeType fija el vocabulario único de T101 (series|movie|ova|ona|
// special|unknown), con los valores de los dos sitios, sus variantes con
// tildes/mayúsculas y la tolerancia a texto extra.
func TestNormalizeType(t *testing.T) {
	casos := []struct{ entrada, esperado string }{
		// series
		{"Serie", "series"},
		{"serie", "series"},
		{"Series", "series"},
		{"TV", "series"},
		{"tv serie", "series"},
		{"TV Series", "series"},
		{"TV Anime", "series"},
		{"tv-anime", "series"},
		{"anime", "series"},
		{"Serie TV", "series"},
		// movie
		{"Pelicula", "movie"},
		{"Película", "movie"},
		{"  película  ", "movie"},
		{"movie", "movie"},
		{"Film", "movie"},
		// ova
		{"OVA", "ova"},
		{"ova", "ova"},
		{"Ova 2", "ova"},
		// ona (solo igualdad exacta)
		{"ONA", "ona"},
		{"ona", "ona"},
		{"Onas", "ona"},
		// special
		{"Especial", "special"},
		{"especiales", "special"},
		{"Special", "special"},
		{"TV Special", "special"},
		{"tv-special", "special"},
		// vacío: el listado no informa del tipo
		{"", ""},
		{"   ", ""},
		// presente pero no reconocido
		{"Documental", "unknown"},
		{"Video musical", "unknown"},
	}
	for _, c := range casos {
		if got := NormalizeType(c.entrada); got != c.esperado {
			t.Errorf("NormalizeType(%q) = %q, quería %q", c.entrada, got, c.esperado)
		}
	}
}
