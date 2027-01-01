package db

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"miapp/internal/models"
)

// CachedDetail es el payload que persiste la caché L2 para una ficha de
// detalle completa (T103): el detalle y la lista íntegra de episodios.
// Nunca almacena VideoSource (Regla General 9).
type CachedDetail struct {
	Detail   models.AnimeDetail `json:"detail"`
	Episodes []models.Episode   `json:"episodes"`
}

// CacheStore es la caché persistente L2 en SQLite sobre la tabla http_cache
// (T103). Comparte la MISMA conexión *sql.DB, el estado cerrado y el reloj de
// DB. Solo ofrece métodos tipados para Home y Detalle: no existe un método
// genérico que permita persistir tipos arbitrarios ni fuentes de vídeo
// (Regla General 9).
type CacheStore struct {
	d *DB
}

// claveCacheHome arma la clave canónica del Home de un proveedor.
func claveCacheHome(provider string) string {
	return "home:" + provider
}

// claveCacheDetail arma la clave canónica de la ficha de detalle.
func claveCacheDetail(provider, animeID string) string {
	return "detail:" + provider + ":" + animeID
}

// SetHome guarda las secciones del Home del proveedor con un TTL. Un TTL
// <= 0 no guarda nada y devuelve nil. provider vacío es un error en español.
// El upsert actualiza payload, expires_at y updated_at.
func (c *CacheStore) SetHome(provider string, sections []models.HomeSection, ttl time.Duration) error {
	d := c.d
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cerrado {
		return ErrCerrado
	}
	if provider == "" {
		return errors.New("la caché del home necesita provider no vacío")
	}
	if ttl <= 0 {
		return nil
	}

	payload, err := json.Marshal(sections)
	if err != nil {
		return fmt.Errorf("no pude serializar el home para la caché: %w", err)
	}
	ahora := d.reloj()
	if _, err := d.sqlDB.Exec(`
		INSERT INTO http_cache (cache_key, kind, provider, payload, expires_at, updated_at)
		VALUES (?, 'home', ?, ?, ?, ?)
		ON CONFLICT(cache_key) DO UPDATE SET
			payload    = excluded.payload,
			expires_at = excluded.expires_at,
			updated_at = excluded.updated_at;`,
		claveCacheHome(provider), provider, string(payload),
		ahora.Add(ttl).Unix(), ahora.Unix(),
	); err != nil {
		return fmt.Errorf("no pude guardar el home en la caché: %w", err)
	}
	return nil
}

// GetHome devuelve las secciones del Home si existen y no están caducadas.
// Una entrada caducada se borra en la propia lectura. Un JSON corrupto
// degrada a miss: se borra la fila, se avisa con slog.Warn y se devuelve
// (nil, false, nil).
func (c *CacheStore) GetHome(provider string) ([]models.HomeSection, bool, error) {
	d := c.d
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cerrado {
		return nil, false, ErrCerrado
	}
	clave := claveCacheHome(provider)
	payload, ok, err := c.leerPayload(clave, "home")
	if err != nil || !ok {
		return nil, false, err
	}

	var sections []models.HomeSection
	if err := json.Unmarshal([]byte(payload), &sections); err != nil {
		slog.Warn("payload JSON corrupto en la caché SQLite; se descarta",
			"clave", clave, "kind", "home", "err", err)
		c.borrarFila(clave)
		return nil, false, nil
	}
	return sections, true, nil
}

// SetDetail guarda la ficha de detalle completa (detalle + episodios) con un
// TTL. Exige provider y animeID no vacíos; un TTL <= 0 no guarda nada y
// devuelve nil.
func (c *CacheStore) SetDetail(provider, animeID string, detail models.AnimeDetail, episodes []models.Episode, ttl time.Duration) error {
	d := c.d
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cerrado {
		return ErrCerrado
	}
	if provider == "" || animeID == "" {
		return errors.New("el detalle en caché necesita provider y anime_id")
	}
	if ttl <= 0 {
		return nil
	}

	payload, err := json.Marshal(CachedDetail{Detail: detail, Episodes: episodes})
	if err != nil {
		return fmt.Errorf("no pude serializar el detalle para la caché: %w", err)
	}
	ahora := d.reloj()
	if _, err := d.sqlDB.Exec(`
		INSERT INTO http_cache (cache_key, kind, provider, payload, expires_at, updated_at)
		VALUES (?, 'detail', ?, ?, ?, ?)
		ON CONFLICT(cache_key) DO UPDATE SET
			payload    = excluded.payload,
			expires_at = excluded.expires_at,
			updated_at = excluded.updated_at;`,
		claveCacheDetail(provider, animeID), provider, string(payload),
		ahora.Add(ttl).Unix(), ahora.Unix(),
	); err != nil {
		return fmt.Errorf("no pude guardar el detalle en la caché: %w", err)
	}
	return nil
}

// GetDetail devuelve la ficha de detalle completa si existe y no ha caducado.
// Misma caducidad en lectura y tolerancia a JSON corrupto que GetHome.
func (c *CacheStore) GetDetail(provider, animeID string) (CachedDetail, bool, error) {
	d := c.d
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cerrado {
		return CachedDetail{}, false, ErrCerrado
	}
	clave := claveCacheDetail(provider, animeID)
	payload, ok, err := c.leerPayload(clave, "detail")
	if err != nil || !ok {
		return CachedDetail{}, false, err
	}

	var detalle CachedDetail
	if err := json.Unmarshal([]byte(payload), &detalle); err != nil {
		slog.Warn("payload JSON corrupto en la caché SQLite; se descarta",
			"clave", clave, "kind", "detail", "err", err)
		c.borrarFila(clave)
		return CachedDetail{}, false, nil
	}
	return detalle, true, nil
}

// DeleteDetail borra la ficha de detalle de la caché; nil aunque no existiera.
func (c *CacheStore) DeleteDetail(provider, animeID string) error {
	d := c.d
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cerrado {
		return ErrCerrado
	}
	if _, err := d.sqlDB.Exec(
		`DELETE FROM http_cache WHERE cache_key = ?`,
		claveCacheDetail(provider, animeID),
	); err != nil {
		return fmt.Errorf("no pude borrar el detalle de la caché: %w", err)
	}
	return nil
}

// PruneExpired borra todas las entradas de http_cache cuyo expires_at sea
// menor o igual que el instante actual del reloj inyectado y devuelve cuántas
// filas eliminó.
func (c *CacheStore) PruneExpired() (int, error) {
	d := c.d
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cerrado {
		return 0, ErrCerrado
	}
	res, err := d.sqlDB.Exec(
		`DELETE FROM http_cache WHERE expires_at <= ?`,
		d.reloj().Unix(),
	)
	if err != nil {
		return 0, fmt.Errorf("no pude purgar la caché SQLite caducada: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("no pude contar la caché SQLite purgada: %w", err)
	}
	return int(n), nil
}

// leerPayload lee payload y expires_at de una entrada. Debe llamarse con d.mu
// tomado. Si no existe devuelve ("", false, nil). Si está caducada
// (now >= expires_at) borra la fila ahí mismo y devuelve ("", false, nil).
// El *sql.Rows de QueryRow se cierra en Scan antes de cualquier Exec, así que
// no se retiene la única conexión del pool.
func (c *CacheStore) leerPayload(clave, kind string) (string, bool, error) {
	d := c.d
	var (
		payload   string
		expiresAt int64
	)
	err := d.sqlDB.QueryRow(
		`SELECT payload, expires_at FROM http_cache WHERE cache_key = ? AND kind = ?`,
		clave, kind,
	).Scan(&payload, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("no pude leer la caché SQLite (%s): %w", kind, err)
	}
	if d.reloj().Unix() >= expiresAt {
		if _, err := d.sqlDB.Exec(`DELETE FROM http_cache WHERE cache_key = ?`, clave); err != nil {
			slog.Warn("no pude borrar la entrada caducada de la caché SQLite",
				"clave", clave, "err", err)
		}
		return "", false, nil
	}
	return payload, true, nil
}

// borrarFila elimina una fila corrupta de http_cache (best-effort). Debe
// llamarse con d.mu tomado.
func (c *CacheStore) borrarFila(clave string) {
	if _, err := c.d.sqlDB.Exec(`DELETE FROM http_cache WHERE cache_key = ?`, clave); err != nil {
		slog.Warn("no pude borrar la entrada corrupta de la caché SQLite",
			"clave", clave, "err", err)
	}
}
