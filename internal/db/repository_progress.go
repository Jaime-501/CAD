package db

import (
	"database/sql"
	"errors"
	"fmt"
	"math"

	"miapp/internal/models"
)

// SaveProgress guarda (o actualiza) el progreso de UN episodio. El
// reproductor lo llamará cada ~5 s.
//
// IsWatched lo calcula aquí el backend: el valor que traiga el llamador se
// ignora. T41: además del sello de tiempo —si UpdatedAt viene 0 se pone
// now().Unix(); si trae otra fecha se conserva, para que un "Deshacer"
// restaure el orden original— y del proveedor —si Provider viene vacío se
// rellena con ProviderName(), el prefijo de EpisodeID—.
//
// El upsert usa ON CONFLICT(anime_id, episode_id) DO UPDATE: SQLite conserva
// el id original de la fila, preservando el orden de primera guardada que
// devuelve GetProgress.
func (d *DB) SaveProgress(progress models.WatchProgress) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cerrado {
		return ErrCerrado
	}
	if progress.AnimeID == "" || progress.EpisodeID == "" {
		return errors.New("el progreso necesita anime_id y episode_id")
	}
	progress = normalizar(progress)
	if progress.UpdatedAt == 0 {
		progress.UpdatedAt = d.reloj().Unix()
	}
	if progress.Provider == "" {
		progress.Provider = progress.ProviderName()
	}
	visto := 0
	if progress.IsWatched {
		visto = 1
	}

	_, err := d.sqlDB.Exec(`
		INSERT INTO watch_progress (
			anime_id, episode_id, provider, "current_time", total_duration,
			is_watched, anime_title, cover_url, episode_number, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(anime_id, episode_id) DO UPDATE SET
			provider       = excluded.provider,
			"current_time" = excluded."current_time",
			total_duration = excluded.total_duration,
			is_watched     = excluded.is_watched,
			anime_title    = excluded.anime_title,
			cover_url      = excluded.cover_url,
			episode_number = excluded.episode_number,
			updated_at     = excluded.updated_at;`,
		progress.AnimeID, progress.EpisodeID, progress.Provider,
		progress.CurrentTime, progress.TotalDuration, visto,
		progress.AnimeTitle, progress.CoverURL, progress.EpisodeNumber,
		progress.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("no pude guardar el progreso: %w", err)
	}
	return nil
}

// GetProgress devuelve los registros de un anime en el orden en que se
// guardaron por primera vez (guardar otra vez actualiza en su sitio, sin
// moverlo). animeID vacío devuelve el historial entero. El resultado nunca
// es nil y sus elementos son copias: mutarlo no toca el almacén.
func (d *DB) GetProgress(animeID string) ([]models.WatchProgress, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cerrado {
		return nil, ErrCerrado
	}
	salida := make([]models.WatchProgress, 0)

	var (
		rows *sql.Rows
		err  error
	)
	if animeID == "" {
		rows, err = d.sqlDB.Query(`
			SELECT anime_id, episode_id, provider, "current_time", total_duration,
			       is_watched, anime_title, cover_url, episode_number, updated_at
			FROM watch_progress
			ORDER BY id ASC`)
	} else {
		rows, err = d.sqlDB.Query(`
			SELECT anime_id, episode_id, provider, "current_time", total_duration,
			       is_watched, anime_title, cover_url, episode_number, updated_at
			FROM watch_progress
			WHERE anime_id = ?
			ORDER BY id ASC`, animeID)
	}
	if err != nil {
		return nil, fmt.Errorf("no pude leer el historial: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		p, err := escanearProgreso(rows)
		if err != nil {
			return nil, fmt.Errorf("no pude leer el historial: %w", err)
		}
		salida = append(salida, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("no pude leer el historial: %w", err)
	}
	return salida, nil
}

// LastPerAnime devuelve el ÚLTIMO registro de cada anime (T41), que es lo
// que pinta la barra lateral: un registro por (proveedor efectivo, anime_id)
// —el de mayor UpdatedAt; con empate, el de mayor EpisodeNumber y después el
// de EpisodeID descendente lexicográfico— y el conjunto ordenado por
// UpdatedAt descendente, con empate por proveedor y anime_id ascendentes.
// Los registros antiguos sin fecha (UpdatedAt == 0) quedan al final.
//
// El proveedor se compara con la expresión efectiva de ProviderName(), que
// cubre los registros guardados antes de T41 sin el campo provider. El
// resultado nunca es nil (lista vacía sin registros). Cerrado ⇒ lista vacía
// (sin error: la firma no lo admite; el llamador comprueba antes con
// GetProgress si necesita distinguirlo).
func (d *DB) LastPerAnime() []models.WatchProgress {
	d.mu.Lock()
	defer d.mu.Unlock()

	salida := make([]models.WatchProgress, 0)
	if d.cerrado {
		return salida
	}

	rows, err := d.sqlDB.Query(`
		SELECT anime_id, episode_id, provider, "current_time", total_duration,
		       is_watched, anime_title, cover_url, episode_number, updated_at
		FROM (
			SELECT *,
			       ROW_NUMBER() OVER (
			           PARTITION BY eff_provider, anime_id
			           ORDER BY updated_at DESC, episode_number DESC, episode_id DESC
			       ) AS rn
			FROM (
				SELECT *,
				       CASE
				           WHEN provider <> '' THEN provider
				           WHEN instr(episode_id, ':') > 0 THEN substr(episode_id, 1, instr(episode_id, ':') - 1)
				           ELSE ''
				       END AS eff_provider
				FROM watch_progress
			)
		)
		WHERE rn = 1
		ORDER BY updated_at DESC, eff_provider ASC, anime_id ASC`)
	if err != nil {
		return salida
	}
	defer rows.Close()

	for rows.Next() {
		p, err := escanearProgreso(rows)
		if err != nil {
			return salida
		}
		salida = append(salida, p)
	}
	if rows.Err() != nil {
		return salida
	}
	return salida
}

// DeleteAnime borra TODOS los registros de un anime (todos sus episodios) de
// un proveedor y devuelve cuántos han sido (T41). El proveedor se compara
// con ProviderName(), así que también alcanza a los registros antiguos sin
// el campo provider. No existe ⇒ 0 sin error. Cerrado ⇒ ErrCerrado.
func (d *DB) DeleteAnime(provider, animeID string) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cerrado {
		return 0, ErrCerrado
	}
	res, err := d.sqlDB.Exec(`
		DELETE FROM watch_progress
		WHERE anime_id = ?
		  AND (CASE
		           WHEN provider <> '' THEN provider
		           WHEN instr(episode_id, ':') > 0 THEN substr(episode_id, 1, instr(episode_id, ':') - 1)
		           ELSE ''
		       END) = ?`, animeID, provider)
	if err != nil {
		return 0, fmt.Errorf("no pude borrar el anime del historial: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("no pude contar los registros borrados: %w", err)
	}
	return int(n), nil
}

// DeleteEpisode borra el progreso de UN episodio concreto (T104) y devuelve
// cuántos registros ha quitado. Se compara el proveedor con la expresión
// efectiva de ProviderName() —también alcanza a los registros antiguos sin el
// campo provider— y el anime_id y episode_id deben coincidir exactamente: el
// mismo episodio de otro anime o de otro proveedor no se toca. No existe ⇒ 0
// sin error. Cerrado ⇒ ErrCerrado. Mismo estilo que DeleteAnime.
func (d *DB) DeleteEpisode(provider, animeID, episodeID string) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cerrado {
		return 0, ErrCerrado
	}
	res, err := d.sqlDB.Exec(`
		DELETE FROM watch_progress
		WHERE anime_id = ?
		  AND episode_id = ?
		  AND (CASE
		           WHEN provider <> '' THEN provider
		           WHEN instr(episode_id, ':') > 0 THEN substr(episode_id, 1, instr(episode_id, ':') - 1)
		           ELSE ''
		       END) = ?`, animeID, episodeID, provider)
	if err != nil {
		return 0, fmt.Errorf("no pude borrar el episodio del historial: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("no pude contar los registros borrados: %w", err)
	}
	return int(n), nil
}

// DeleteProvider borra todos los registros de un proveedor y devuelve cuántos
// han sido (T41). Mismas reglas que DeleteAnime (ProviderName, 0 sin error,
// ErrCerrado).
func (d *DB) DeleteProvider(provider string) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cerrado {
		return 0, ErrCerrado
	}
	res, err := d.sqlDB.Exec(`
		DELETE FROM watch_progress
		WHERE (CASE
		           WHEN provider <> '' THEN provider
		           WHEN instr(episode_id, ':') > 0 THEN substr(episode_id, 1, instr(episode_id, ':') - 1)
		           ELSE ''
		       END) = ?`, provider)
	if err != nil {
		return 0, fmt.Errorf("no pude borrar el proveedor del historial: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("no pude contar los registros borrados: %w", err)
	}
	return int(n), nil
}

// Clear borra el historial entero y devuelve cuántos registros había (T41).
// Ya vacío ⇒ 0 sin error. Cerrado ⇒ ErrCerrado.
func (d *DB) Clear() (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cerrado {
		return 0, ErrCerrado
	}
	res, err := d.sqlDB.Exec(`DELETE FROM watch_progress`)
	if err != nil {
		return 0, fmt.Errorf("no pude vaciar el historial: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("no pude contar los registros borrados: %w", err)
	}
	return int(n), nil
}

// escanearProgreso lee una fila con las 10 columnas de watch_progress en el
// orden de las consultas del repositorio.
func escanearProgreso(fila interface{ Scan(dest ...any) error }) (models.WatchProgress, error) {
	var (
		p     models.WatchProgress
		visto int
	)
	err := fila.Scan(
		&p.AnimeID, &p.EpisodeID, &p.Provider,
		&p.CurrentTime, &p.TotalDuration, &visto,
		&p.AnimeTitle, &p.CoverURL, &p.EpisodeNumber, &p.UpdatedAt,
	)
	if err != nil {
		return models.WatchProgress{}, err
	}
	p.IsWatched = visto != 0
	return p, nil
}

// normalizar prepara un registro para guardarlo: sanea los flotantes no
// finitos —el <video> puede entregar NaN o Infinity, que SQLite/JSON no
// deben almacenar— y calcula IsWatched en el backend.
func normalizar(progress models.WatchProgress) models.WatchProgress {
	progress.CurrentTime = fino(progress.CurrentTime)
	progress.TotalDuration = fino(progress.TotalDuration)
	progress.IsWatched = esVisto(progress.CurrentTime, progress.TotalDuration)
	return progress
}

// esVisto aplica el umbral de T22: CurrentTime/TotalDuration >=
// UmbralIsWatched. Un episodio sin duración útil (TotalDuration <= 0, que
// además ya está saneado a 0) NUNCA se da por visto.
func esVisto(currentTime, totalDuration float64) bool {
	if totalDuration <= 0 {
		return false
	}
	return currentTime/totalDuration >= UmbralIsWatched
}

// fino devuelve 0 para NaN e infinitos (positivos o negativos): el <video>
// los produce con facilidad.
func fino(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}
