package db

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"miapp/internal/models"
)

// Favorites es el almacén de los animes marcados con la estrella (T42),
// ahora respaldado por la tabla SQLite favorites (T101). Cero valor no es
// válido: usa OpenFavorites o (*DB).Favorites.
type Favorites struct {
	mu          sync.Mutex
	sqlDB       *sql.DB
	dueno       *DB // solo cuando se abrió en solitario con OpenFavorites
	propietario bool
	now         func() time.Time // reloj inyectable; por defecto el de DB/time.Now
}

// Favorites devuelve una vista de favoritos que comparte la MISMA conexión
// *sql.DB de d. El Close de esa vista es un no-op: la conexión pertenece a d.
func (d *DB) Favorites() *Favorites {
	return &Favorites{
		sqlDB: d.sqlDB,
		now:   func() time.Time { return d.reloj() },
	}
}

// OpenFavorites abre el almacén de favoritos del directorio indicado,
// creando el directorio y la base SQLite si hace falta. dir vacío no tiene
// significado especial (P3: este paquete no decide rutas): devuelve
// ErrDirectorioVacio, el mismo error que Open.
//
// La instancia es propietaria de su propia base: Close la cierra (la base es
// la misma comfort_anime.db del directorio, compartida con el historial).
func OpenFavorites(dir string) (*Favorites, error) {
	if dir == "" {
		return nil, ErrDirectorioVacio
	}
	d, err := Open(dir)
	if err != nil {
		return nil, err
	}
	f := d.Favorites()
	f.dueno = d
	f.propietario = true
	return f, nil
}

// Close cierra la base solo si fue abierta por OpenFavorites; cuando la vista
// cuelga de (*DB).Favorites() es un no-op. Idempotente.
func (f *Favorites) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.propietario || f.dueno == nil {
		return nil
	}
	return f.dueno.Close()
}

// reloj devuelve la hora actual según el reloj inyectable de la vista.
func (f *Favorites) reloj() time.Time {
	if f.now != nil {
		return f.now()
	}
	return time.Now()
}

// Add guarda un favorito nuevo (true) o actualiza uno existente (false).
// Nunca es un toggle: los favoritos son idempotentes.
//
// Requiere Provider y AnimeID no vacíos (la clave es Provider + ":" +
// AnimeID). AddedAt == 0 se sella con now().Unix(); un valor distinto de cero
// se conserva (así un "Deshacer" o una importación pueden fijar la fecha). Si
// la clave ya existe se conserva el AddedAt guardado y se actualizan Title y
// CoverURL.
func (f *Favorites) Add(fav models.Favorite) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if fav.Provider == "" || fav.AnimeID == "" {
		return false, errors.New("el favorito necesita provider y anime_id")
	}

	tx, err := f.sqlDB.Begin()
	if err != nil {
		return false, fmt.Errorf("no pude iniciar la transacción de favoritos: %w", err)
	}
	defer tx.Rollback()

	var existe int
	err = tx.QueryRow(
		`SELECT 1 FROM favorites WHERE provider = ? AND anime_id = ? LIMIT 1`,
		fav.Provider, fav.AnimeID,
	).Scan(&existe)
	switch {
	case err == sql.ErrNoRows:
		if fav.AddedAt == 0 {
			fav.AddedAt = f.reloj().Unix()
		}
		if _, err := tx.Exec(
			`INSERT INTO favorites (provider, anime_id, title, cover_url, added_at)
			 VALUES (?, ?, ?, ?, ?)`,
			fav.Provider, fav.AnimeID, fav.Title, fav.CoverURL, fav.AddedAt,
		); err != nil {
			return false, fmt.Errorf("no pude guardar el favorito: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return false, fmt.Errorf("no pude confirmar el favorito: %w", err)
		}
		return true, nil
	case err != nil:
		return false, fmt.Errorf("no pude comprobar el favorito: %w", err)
	default:
		if _, err := tx.Exec(
			`UPDATE favorites SET title = ?, cover_url = ? WHERE provider = ? AND anime_id = ?`,
			fav.Title, fav.CoverURL, fav.Provider, fav.AnimeID,
		); err != nil {
			return false, fmt.Errorf("no pude actualizar el favorito: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return false, fmt.Errorf("no pude confirmar el favorito: %w", err)
		}
		return false, nil
	}
}

// Remove quita el favorito indicado. true si existía, false si no.
func (f *Favorites) Remove(provider, animeID string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	res, err := f.sqlDB.Exec(
		`DELETE FROM favorites WHERE provider = ? AND anime_id = ?`,
		provider, animeID,
	)
	if err != nil {
		return false, fmt.Errorf("no pude borrar el favorito: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("no pude contar los favoritos borrados: %w", err)
	}
	return n > 0, nil
}

// Has dice si el anime está en favoritos (proveedor + slug).
func (f *Favorites) Has(provider, animeID string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	var uno int
	err := f.sqlDB.QueryRow(
		`SELECT 1 FROM favorites WHERE provider = ? AND anime_id = ? LIMIT 1`,
		provider, animeID,
	).Scan(&uno)
	return err == nil
}

// List devuelve todos los favoritos ordenados por AddedAt descendente —lo
// más reciente primero— y, con empate, por Key() ascendente. El resultado
// nunca es nil y sus elementos son copias: mutarlos no toca el almacén.
func (f *Favorites) List() []models.Favorite {
	f.mu.Lock()
	defer f.mu.Unlock()

	salida := make([]models.Favorite, 0)
	rows, err := f.sqlDB.Query(`
		SELECT provider, anime_id, title, cover_url, added_at
		FROM favorites
		ORDER BY added_at DESC, (provider || ':' || anime_id) ASC`)
	if err != nil {
		return salida
	}
	defer rows.Close()

	for rows.Next() {
		var fav models.Favorite
		if err := rows.Scan(&fav.Provider, &fav.AnimeID, &fav.Title, &fav.CoverURL, &fav.AddedAt); err != nil {
			return salida
		}
		salida = append(salida, fav)
	}
	if rows.Err() != nil {
		return salida
	}
	return salida
}
