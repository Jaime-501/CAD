package db

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"miapp/internal/models"
)

const (
	// claveMetaMigracionJSON marca en app_meta que la migración única desde
	// los JSON legados ya se completó (T102).
	claveMetaMigracionJSON = "json_migrated_v1"
	nombreHistorialLegado  = "historial.json"
	nombreFavoritosLegado  = "favoritos.json"
)

// importarJSONLegado migra una única vez historial.json y favoritos.json a
// SQLite (T102) sin pérdida de datos: lee y parsea antes de la transacción,
// inserta todo y marca json_migrated_v1 dentro de la MISMA transacción, y
// solo renombra los originales a .bak tras un tx.Commit() correcto. Jamás
// borra los JSON originales.
//
// Si un JSON legado está corrupto se respalda como .bak con slog.Warn y se
// sigue con el otro archivo (tolerancia histórica de T22/T42). Un error real
// de E/S impide la migración y deja todo intacto para reintentar.
func importarJSONLegado(sqlDB *sql.DB, dir string, ahora time.Time) error {
	var valor string
	err := sqlDB.QueryRow(
		`SELECT value FROM app_meta WHERE key = ?`, claveMetaMigracionJSON,
	).Scan(&valor)
	switch {
	case err == nil:
		if valor == "true" {
			return nil
		}
	case errors.Is(err, sql.ErrNoRows):
	default:
		return fmt.Errorf("no pude comprobar la migración JSON legada: %w", err)
	}

	rutaHist := filepath.Join(dir, nombreHistorialLegado)
	rutaFav := filepath.Join(dir, nombreFavoritosLegado)

	datosHist, existeHist, err := leerLegado(rutaHist)
	if err != nil {
		return err
	}
	datosFav, existeFav, err := leerLegado(rutaFav)
	if err != nil {
		return err
	}
	if !existeHist && !existeFav {
		return marcarMigracionJSON(sqlDB, ahora)
	}

	var (
		progresos  []models.WatchProgress
		favoritos  []models.Favorite
		aRespaldar []string
	)

	if existeHist {
		corrupto := false
		if len(datosHist) > 0 {
			if err := json.Unmarshal(datosHist, &progresos); err != nil {
				corrupto = true
				progresos = nil
				slog.Warn("archivo JSON legado corrupto respaldado durante migración",
					"archivo", rutaHist, "err", err)
				if errResp := respaldarLegado(rutaHist); errResp != nil {
					slog.Warn("no pude respaldar el archivo JSON legado corrupto",
						"archivo", rutaHist, "err", errResp)
				}
			}
		}
		if !corrupto {
			aRespaldar = append(aRespaldar, rutaHist)
		}
	}

	if existeFav {
		corrupto := false
		if len(datosFav) > 0 {
			if err := json.Unmarshal(datosFav, &favoritos); err != nil {
				corrupto = true
				favoritos = nil
				slog.Warn("archivo JSON legado corrupto respaldado durante migración",
					"archivo", rutaFav, "err", err)
				if errResp := respaldarLegado(rutaFav); errResp != nil {
					slog.Warn("no pude respaldar el archivo JSON legado corrupto",
						"archivo", rutaFav, "err", errResp)
				}
			}
		}
		if !corrupto {
			aRespaldar = append(aRespaldar, rutaFav)
		}
	}

	progresosLimpios := make([]models.WatchProgress, 0, len(progresos))
	for _, p := range progresos {
		if p.AnimeID == "" || p.EpisodeID == "" {
			slog.Warn("registro de progreso legado ignorado durante migración: falta anime_id o episode_id",
				"anime_id", p.AnimeID, "episode_id", p.EpisodeID)
			continue
		}
		progresosLimpios = append(progresosLimpios, normalizar(p))
	}

	favoritosLimpios := make([]models.Favorite, 0, len(favoritos))
	for _, fav := range favoritos {
		if fav.Provider == "" || fav.AnimeID == "" {
			slog.Warn("favorito legado ignorado durante migración: falta provider o anime_id",
				"provider", fav.Provider, "anime_id", fav.AnimeID)
			continue
		}
		favoritosLimpios = append(favoritosLimpios, fav)
	}

	tx, err := sqlDB.Begin()
	if err != nil {
		return fmt.Errorf("no pude iniciar la transacción de la migración JSON legada: %w", err)
	}
	if err := insertarProgresosLegados(tx, progresosLimpios); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := insertarFavoritosLegados(tx, favoritosLimpios); err != nil {
		_ = tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`
		INSERT INTO app_meta (key, value, updated_at) VALUES (?, 'true', ?)
		ON CONFLICT(key) DO UPDATE SET value = 'true', updated_at = excluded.updated_at;`,
		claveMetaMigracionJSON, ahora.Unix(),
	); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("no pude marcar la migración JSON legada: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("no pude confirmar la migración JSON legada: %w", err)
	}

	// Solo tras el commit correcto se respaldan los JSON originales. Un
	// fallo del rename (antivirus, bloqueo del SO) no es fatal: los datos ya
	// están a salvo en SQLite con json_migrated_v1 = 'true'.
	for _, ruta := range aRespaldar {
		if err := respaldarLegado(ruta); err != nil {
			slog.Warn("no pude respaldar el archivo JSON legado tras migrar",
				"archivo", ruta, "err", err)
		}
	}
	return nil
}

// leerLegado lee un archivo JSON legado candidato. Devuelve existe=false si
// no está en disco; un error real de E/S (permisos, ruta inválida...) se
// devuelve tal cual para abortar la migración antes de tocar nada.
func leerLegado(ruta string) ([]byte, bool, error) {
	info, err := os.Stat(ruta)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("no pude inspeccionar el archivo JSON legado %q: %w", ruta, err)
	}
	if info.IsDir() {
		return nil, false, fmt.Errorf("la ruta del archivo JSON legado %q es un directorio", ruta)
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("no pude leer el archivo JSON legado %q: %w", ruta, err)
	}
	return datos, true, nil
}

// marcarMigracionJSON fija json_migrated_v1 = 'true' cuando no había ningún
// archivo legado que migrar (instalación limpia).
func marcarMigracionJSON(sqlDB *sql.DB, ahora time.Time) error {
	_, err := sqlDB.Exec(`
		INSERT INTO app_meta (key, value, updated_at) VALUES (?, 'true', ?)
		ON CONFLICT(key) DO UPDATE SET value = 'true', updated_at = excluded.updated_at;`,
		claveMetaMigracionJSON, ahora.Unix(),
	)
	if err != nil {
		return fmt.Errorf("no pude marcar la migración JSON legada: %w", err)
	}
	return nil
}

// insertarProgresosLegados inserta los registros de watch_progress en el
// orden exacto del slice legado (para que id AUTOINCREMENT conserve el orden
// histórico de primera guardada). Cita "current_time" porque es palabra
// clave de SQLite. No sella UpdatedAt ni Provider: los registros v1.0/v1.1
// conservan sus ceros.
func insertarProgresosLegados(tx *sql.Tx, progresos []models.WatchProgress) error {
	if len(progresos) == 0 {
		return nil
	}
	stmt, err := tx.Prepare(`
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
			updated_at     = excluded.updated_at;`)
	if err != nil {
		return fmt.Errorf("no pude preparar la inserción del progreso legado: %w", err)
	}
	for _, p := range progresos {
		visto := 0
		if p.IsWatched {
			visto = 1
		}
		if _, err := stmt.Exec(
			p.AnimeID, p.EpisodeID, p.Provider,
			p.CurrentTime, p.TotalDuration, visto,
			p.AnimeTitle, p.CoverURL, p.EpisodeNumber, p.UpdatedAt,
		); err != nil {
			_ = stmt.Close()
			return fmt.Errorf("no pude importar el progreso legado: %w", err)
		}
	}
	if err := stmt.Close(); err != nil {
		return fmt.Errorf("no pude cerrar la inserción del progreso legado: %w", err)
	}
	return nil
}

// insertarFavoritosLegados inserta los favoritos legados; con claves
// duplicadas el último actualiza title, cover_url y added_at (mismo
// comportamiento que enMemoria() de T42).
func insertarFavoritosLegados(tx *sql.Tx, favoritos []models.Favorite) error {
	if len(favoritos) == 0 {
		return nil
	}
	stmt, err := tx.Prepare(`
		INSERT INTO favorites (provider, anime_id, title, cover_url, added_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(provider, anime_id) DO UPDATE SET
			title     = excluded.title,
			cover_url = excluded.cover_url,
			added_at  = excluded.added_at;`)
	if err != nil {
		return fmt.Errorf("no pude preparar la inserción de favoritos legados: %w", err)
	}
	for _, fav := range favoritos {
		if _, err := stmt.Exec(
			fav.Provider, fav.AnimeID, fav.Title, fav.CoverURL, fav.AddedAt,
		); err != nil {
			_ = stmt.Close()
			return fmt.Errorf("no pude importar el favorito legado: %w", err)
		}
	}
	if err := stmt.Close(); err != nil {
		return fmt.Errorf("no pude cerrar la inserción de favoritos legados: %w", err)
	}
	return nil
}

// respaldarLegado renombra ruta a ruta+".bak", sustituyendo un respaldo
// previo si existía (en Windows os.Rename falla si el destino existe).
func respaldarLegado(ruta string) error {
	destino := ruta + sufijoRespaldo
	if err := os.Remove(destino); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("no pude sustituir el respaldo previo %q: %w", destino, err)
	}
	if err := os.Rename(ruta, destino); err != nil {
		return fmt.Errorf("no pude respaldar %q como %q: %w", ruta, destino, err)
	}
	return nil
}
