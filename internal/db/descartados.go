package db

// DescartadoRegistro es una entrada del almacén de descartados: el anime
// (proveedor + slug) que la persona quitó de «Continuar viendo» y cuándo lo
// hizo (Unix en segundos). El filtro de «Continuar viendo» compara
// dismissed_at con el updated_at del historial para decidir si la serie
// reaparece.
type DescartadoRegistro struct {
	Provider    string `json:"provider"`
	AnimeID     string `json:"anime_id"`
	DismissedAt int64  `json:"dismissed_at"`
}

// ClaveAnime identifica una serie para las operaciones en bloque del almacén
// de descartados. Es un tipo de db, no de models: el almacén no conoce
// «Continuar viendo», solo claves.
type ClaveAnime struct {
	Provider string
	AnimeID  string
}

// claveDescartado es la clave única del almacén: Provider + ":" + AnimeID,
// la misma convención que Favorite.Key (el slug se comparte entre
// proveedores).
func claveDescartado(provider, animeID string) string {
	return provider + ":" + animeID
}

// clavesValidas deduplica la entrada de las operaciones en bloque e ignora
// las claves con provider o anime_id vacíos (sin error: son lotes de la UI,
// en los que una entrada incompleta no invalida el resto). Conserva el orden
// de primera aparición.
func clavesValidas(claves []ClaveAnime) []ClaveAnime {
	vistas := make(map[string]struct{}, len(claves))
	salida := make([]ClaveAnime, 0, len(claves))
	for _, c := range claves {
		if c.Provider == "" || c.AnimeID == "" {
			continue
		}
		k := claveDescartado(c.Provider, c.AnimeID)
		if _, ok := vistas[k]; ok {
			continue
		}
		vistas[k] = struct{}{}
		salida = append(salida, c)
	}
	return salida
}
