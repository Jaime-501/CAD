package db

import (
	"bytes"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// abrirSQLitePrueba abre la base para tests y la cierra al terminar.
func abrirSQLitePrueba(t *testing.T, dir string) *sql.DB {
	t.Helper()
	sqlDB, err := abrirSQLite(dir)
	if err != nil {
		t.Fatalf("abrirSQLite(%q): %v", dir, err)
	}
	t.Cleanup(func() {
		if err := cerrarSQLite(sqlDB); err != nil {
			t.Errorf("cerrarSQLite: %v", err)
		}
	})
	return sqlDB
}

func TestAbrirSQLiteDirectorioVacioFalla(t *testing.T) {
	sqlDB, err := abrirSQLite("")
	if sqlDB != nil {
		_ = sqlDB.Close()
		t.Fatal("abrirSQLite(\"\") devolvió una conexión")
	}
	if !errors.Is(err, ErrDirectorioVacio) {
		t.Fatalf("error = %v; esperado ErrDirectorioVacio", err)
	}
}

func TestAbrirSQLiteConfiguraPragmasObligatorios(t *testing.T) {
	sqlDB := abrirSQLitePrueba(t, t.TempDir())

	var journal string
	if err := sqlDB.QueryRow("PRAGMA journal_mode;").Scan(&journal); err != nil {
		t.Fatalf("PRAGMA journal_mode: %v", err)
	}
	if journal != "wal" {
		t.Errorf("journal_mode = %q; esperado \"wal\"", journal)
	}

	var synchronous int
	if err := sqlDB.QueryRow("PRAGMA synchronous;").Scan(&synchronous); err != nil {
		t.Fatalf("PRAGMA synchronous: %v", err)
	}
	if synchronous != 1 {
		t.Errorf("synchronous = %d; esperado 1 (NORMAL)", synchronous)
	}

	var foreignKeys int
	if err := sqlDB.QueryRow("PRAGMA foreign_keys;").Scan(&foreignKeys); err != nil {
		t.Fatalf("PRAGMA foreign_keys: %v", err)
	}
	if foreignKeys != 1 {
		t.Errorf("foreign_keys = %d; esperado 1", foreignKeys)
	}

	var busyTimeout int
	if err := sqlDB.QueryRow("PRAGMA busy_timeout;").Scan(&busyTimeout); err != nil {
		t.Fatalf("PRAGMA busy_timeout: %v", err)
	}
	if busyTimeout != 5000 {
		t.Errorf("busy_timeout = %d; esperado 5000", busyTimeout)
	}
}

func TestMigracionesCreanTablasIndicesYUserVersion2(t *testing.T) {
	sqlDB := abrirSQLitePrueba(t, t.TempDir())

	tablas := []string{"app_meta", "watch_progress", "favorites", "http_cache", "continuar_descartados"}
	for _, nombre := range tablas {
		var n int
		if err := sqlDB.QueryRow(
			"SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", nombre,
		).Scan(&n); err != nil {
			t.Fatalf("sqlite_master tabla %q: %v", nombre, err)
		}
		if n != 1 {
			t.Errorf("tabla %q: encontrada %d veces; esperado 1", nombre, n)
		}
	}

	indices := []string{
		"idx_watch_progress_anime_seq",
		"idx_watch_progress_provider_anime_recency",
		"idx_favorites_added_at",
		"idx_http_cache_expires_at",
		"idx_continuar_descartados_dismissed_at",
	}
	for _, nombre := range indices {
		var n int
		if err := sqlDB.QueryRow(
			"SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = ?", nombre,
		).Scan(&n); err != nil {
			t.Fatalf("sqlite_master índice %q: %v", nombre, err)
		}
		if n != 1 {
			t.Errorf("índice %q: encontrado %d veces; esperado 1", nombre, n)
		}
	}

	var version int
	if err := sqlDB.QueryRow("PRAGMA user_version;").Scan(&version); err != nil {
		t.Fatalf("PRAGMA user_version: %v", err)
	}
	if EsquemaActual != 2 {
		t.Fatalf("EsquemaActual = %d; esperado 2", EsquemaActual)
	}
	if version != EsquemaActual {
		t.Errorf("user_version = %d; esperado %d", version, EsquemaActual)
	}
}

func TestMigracionV1AV2ConservaDatos(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, NombreArchivoDB)
	v1DB, err := sql.Open("sqlite", ruta)
	if err != nil {
		t.Fatalf("sql.Open v1: %v", err)
	}
	if err := aplicarEsquemaV1(v1DB); err != nil {
		_ = v1DB.Close()
		t.Fatalf("aplicarEsquemaV1: %v", err)
	}
	for _, s := range []string{
		`INSERT INTO app_meta (key, value, updated_at) VALUES ('json_migrated_v1', 'true', 100)`,
		`INSERT INTO watch_progress (anime_id, episode_id, provider, "current_time", total_duration, is_watched, anime_title, cover_url, episode_number, updated_at)
			VALUES ('bleach', 'jkanime:1', 'jkanime', 42.5, 100, 0, 'Bleach', 'http://img/b.jpg', 1, 200)`,
		`INSERT INTO favorites (provider, anime_id, title, cover_url, added_at)
			VALUES ('animeav1', 'naruto', 'Naruto', 'http://img/n.jpg', 300)`,
	} {
		if _, err := v1DB.Exec(s); err != nil {
			_ = v1DB.Close()
			t.Fatalf("INSERT en base v1: %v", err)
		}
	}
	if err := v1DB.Close(); err != nil {
		t.Fatalf("cerrar base v1: %v", err)
	}

	// Reabrir con abrirSQLite debe migrar v1 → v2 sin perder filas.
	sqlDB := abrirSQLitePrueba(t, dir)

	var version int
	if err := sqlDB.QueryRow("PRAGMA user_version;").Scan(&version); err != nil {
		t.Fatalf("PRAGMA user_version: %v", err)
	}
	if version != 2 {
		t.Errorf("user_version = %d; esperado 2 tras migrar v1 → v2", version)
	}
	var n int
	if err := sqlDB.QueryRow(
		"SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'continuar_descartados'",
	).Scan(&n); err != nil || n != 1 {
		t.Errorf("tabla continuar_descartados no creada tras migración v1→v2 (n=%d, err=%v)", n, err)
	}
	if err := sqlDB.QueryRow(
		"SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = 'idx_continuar_descartados_dismissed_at'",
	).Scan(&n); err != nil || n != 1 {
		t.Errorf("índice idx_continuar_descartados_dismissed_at no creado tras migración v1→v2 (n=%d, err=%v)", n, err)
	}
	if err := sqlDB.QueryRow("SELECT COUNT(*) FROM watch_progress WHERE anime_id = 'bleach'").Scan(&n); err != nil || n != 1 {
		t.Errorf("watch_progress perdió la fila de bleach (n=%d, err=%v)", n, err)
	}
	if err := sqlDB.QueryRow("SELECT COUNT(*) FROM favorites WHERE anime_id = 'naruto'").Scan(&n); err != nil || n != 1 {
		t.Errorf("favorites perdió la fila de naruto (n=%d, err=%v)", n, err)
	}
}

func TestMigracionesSonIdempotentesAlReabrir(t *testing.T) {
	dir := t.TempDir()
	sqlDB, err := abrirSQLite(dir)
	if err != nil {
		t.Fatalf("abrirSQLite: %v", err)
	}

	sentencias := []string{
		`INSERT INTO app_meta (key, value, updated_at) VALUES ('prueba', 'listo', 111)`,
		`INSERT INTO watch_progress (anime_id, episode_id, provider, current_time, total_duration, is_watched, anime_title, cover_url, episode_number, updated_at)
			VALUES ('anime-1', 'jkanime:1', 'jkanime', 30.5, 100, 0, 'Anime Uno', 'http://img/1.jpg', 1, 222)`,
		`INSERT INTO favorites (provider, anime_id, title, cover_url, added_at)
			VALUES ('jkanime', 'anime-1', 'Anime Uno', 'http://img/1.jpg', 333)`,
		`INSERT INTO http_cache (cache_key, kind, provider, payload, expires_at, updated_at)
			VALUES ('home:jkanime', 'home', 'jkanime', '[]', 444, 555)`,
	}
	for _, s := range sentencias {
		if _, err := sqlDB.Exec(s); err != nil {
			t.Fatalf("INSERT de prueba: %v", err)
		}
	}
	if err := cerrarSQLite(sqlDB); err != nil {
		t.Fatalf("cerrarSQLite: %v", err)
	}

	sqlDB = abrirSQLitePrueba(t, dir)

	var version int
	if err := sqlDB.QueryRow("PRAGMA user_version;").Scan(&version); err != nil {
		t.Fatalf("PRAGMA user_version: %v", err)
	}
	if version != EsquemaActual {
		t.Errorf("user_version = %d; esperado %d", version, EsquemaActual)
	}

	var valor string
	if err := sqlDB.QueryRow("SELECT value FROM app_meta WHERE key = 'prueba'").Scan(&valor); err != nil {
		t.Fatalf("app_meta tras reabrir: %v", err)
	}
	if valor != "listo" {
		t.Errorf("app_meta.value = %q; esperado \"listo\"", valor)
	}

	var count int
	if err := sqlDB.QueryRow("SELECT COUNT(*) FROM app_meta").Scan(&count); err != nil {
		t.Fatalf("COUNT app_meta: %v", err)
	}
	if count != 1 {
		t.Errorf("app_meta tiene %d filas tras reabrir; esperado 1", count)
	}
	if err := sqlDB.QueryRow("SELECT COUNT(*) FROM watch_progress").Scan(&count); err != nil {
		t.Fatalf("COUNT watch_progress: %v", err)
	}
	if count != 1 {
		t.Errorf("watch_progress tiene %d filas tras reabrir; esperado 1", count)
	}
	if err := sqlDB.QueryRow("SELECT COUNT(*) FROM favorites").Scan(&count); err != nil {
		t.Fatalf("COUNT favorites: %v", err)
	}
	if count != 1 {
		t.Errorf("favorites tiene %d filas tras reabrir; esperado 1", count)
	}
	if err := sqlDB.QueryRow("SELECT COUNT(*) FROM http_cache").Scan(&count); err != nil {
		t.Fatalf("COUNT http_cache: %v", err)
	}
	if count != 1 {
		t.Errorf("http_cache tiene %d filas tras reabrir; esperado 1", count)
	}
}

func TestMigracionesRechazanUserVersionFutura(t *testing.T) {
	dir := t.TempDir()
	sqlDB, err := abrirSQLite(dir)
	if err != nil {
		t.Fatalf("abrirSQLite: %v", err)
	}
	if _, err := sqlDB.Exec("PRAGMA user_version = 99;"); err != nil {
		t.Fatalf("fijar user_version: %v", err)
	}
	if err := cerrarSQLite(sqlDB); err != nil {
		t.Fatalf("cerrarSQLite: %v", err)
	}

	sqlDB, err = abrirSQLite(dir)
	if sqlDB != nil {
		_ = sqlDB.Close()
		t.Fatal("abrirSQLite aceptó una base con user_version 99")
	}
	if err == nil {
		t.Fatal("abrirSQLite no devolvió error con user_version 99")
	}
	esperado := "versión de esquema SQLite 99 no soportada (máxima 2)"
	if !strings.Contains(err.Error(), esperado) {
		t.Errorf("error = %q; esperado que contenga %q", err.Error(), esperado)
	}
}

func TestAbrirSQLiteArchivoCorruptoSeRespaldaABakYRecreaLimpio(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, NombreArchivoDB)
	basura := []byte("esto no es una base de datos SQLite, es basura \x00\x01\x02")
	if err := os.WriteFile(ruta, basura, 0o644); err != nil {
		t.Fatalf("escribir basura: %v", err)
	}

	sqlDB := abrirSQLitePrueba(t, dir)

	respaldo := ruta + sufijoRespaldo
	conservado, err := os.ReadFile(respaldo)
	if err != nil {
		t.Fatalf("leer respaldo %q: %v", respaldo, err)
	}
	if !bytes.Equal(conservado, basura) {
		t.Errorf("el respaldo no conserva los bytes originales")
	}

	var version int
	if err := sqlDB.QueryRow("PRAGMA user_version;").Scan(&version); err != nil {
		t.Fatalf("PRAGMA user_version: %v", err)
	}
	if version != EsquemaActual {
		t.Errorf("user_version = %d; esperado %d", version, EsquemaActual)
	}
	var n int
	if err := sqlDB.QueryRow(
		"SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'watch_progress'",
	).Scan(&n); err != nil {
		t.Fatalf("sqlite_master: %v", err)
	}
	if n != 1 {
		t.Errorf("la base recreada no tiene watch_progress")
	}
	nuevo, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("leer base nueva: %v", err)
	}
	if bytes.Equal(nuevo, basura) {
		t.Errorf("comfort_anime.db sigue conteniendo la basura original")
	}
}

func TestAbrirSQLiteRutaConEspaciosYCaracteresEspeciales(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Carpeta con espacios y acentuación ñ")
	sqlDB, err := abrirSQLite(dir)
	if err != nil {
		t.Fatalf("abrirSQLite(%q): %v", dir, err)
	}
	if _, err := sqlDB.Exec(
		`INSERT INTO app_meta (key, value, updated_at) VALUES ('ruta', 'ok', 1)`,
	); err != nil {
		t.Fatalf("INSERT en ruta especial: %v", err)
	}
	if err := cerrarSQLite(sqlDB); err != nil {
		t.Fatalf("cerrarSQLite: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, NombreArchivoDB)); err != nil {
		t.Fatalf("no existe %s: %v", NombreArchivoDB, err)
	}

	sqlDB = abrirSQLitePrueba(t, dir)
	var valor string
	if err := sqlDB.QueryRow("SELECT value FROM app_meta WHERE key = 'ruta'").Scan(&valor); err != nil {
		t.Fatalf("leer tras reabrir: %v", err)
	}
	if valor != "ok" {
		t.Errorf("value = %q; esperado \"ok\"", valor)
	}
}

func TestConstraintsDeTablasSQLite(t *testing.T) {
	sqlDB := abrirSQLitePrueba(t, t.TempDir())

	casos := []struct {
		nombre    string
		sentencia string
	}{
		{
			nombre:    "watch_progress anime_id vacío",
			sentencia: `INSERT INTO watch_progress (anime_id, episode_id) VALUES ('', 'jkanime:1')`,
		},
		{
			nombre:    "watch_progress episode_id vacío",
			sentencia: `INSERT INTO watch_progress (anime_id, episode_id) VALUES ('anime-1', '')`,
		},
		{
			nombre:    "watch_progress is_watched fuera de 0/1",
			sentencia: `INSERT INTO watch_progress (anime_id, episode_id, is_watched) VALUES ('anime-1', 'jkanime:1', 2)`,
		},
		{
			nombre:    "favorites provider vacío",
			sentencia: `INSERT INTO favorites (provider, anime_id) VALUES ('', 'anime-1')`,
		},
		{
			nombre:    "favorites anime_id vacío",
			sentencia: `INSERT INTO favorites (provider, anime_id) VALUES ('jkanime', '')`,
		},
		{
			nombre:    "http_cache provider vacío",
			sentencia: `INSERT INTO http_cache (cache_key, kind, provider, payload, expires_at, updated_at) VALUES ('k', 'home', '', '[]', 1, 1)`,
		},
		{
			nombre:    "http_cache kind inválido",
			sentencia: `INSERT INTO http_cache (cache_key, kind, provider, payload, expires_at, updated_at) VALUES ('k', 'video', 'jkanime', '[]', 1, 1)`,
		},
		{
			nombre:    "continuar_descartados provider vacío",
			sentencia: `INSERT INTO continuar_descartados (provider, anime_id, dismissed_at) VALUES ('', 'bleach', 1)`,
		},
		{
			nombre:    "continuar_descartados anime_id vacío",
			sentencia: `INSERT INTO continuar_descartados (provider, anime_id, dismissed_at) VALUES ('jkanime', '', 1)`,
		},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if _, err := sqlDB.Exec(caso.sentencia); err == nil {
				t.Fatalf("SQLite aceptó una fila inválida (%s)", caso.nombre)
			}
		})
	}
}
