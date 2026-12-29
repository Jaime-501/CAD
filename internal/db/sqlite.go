package db

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// NombreArchivoDB es el nombre fijo de la base de datos SQLite dentro del
// directorio inyectado (T100). La ruta del usuario la decide quien llama
// (P3: app.go); este paquete nunca consulta os.UserConfigDir.
const NombreArchivoDB = "comfort_anime.db"

// abrirSQLite abre (o crea) comfort_anime.db en dir, aplica los PRAGMAs
// obligatorios en el DSN, configura el pool a una única conexión compartida
// y aplica las migraciones de esquema.
//
// Si el archivo existente no es una base SQLite válida (basura, cabecera
// truncada, imagen corrupta), se cierra, se respalda como .bak (junto con
// sus -wal/-shm si existen), se avisa por slog.Warn y se reabre una base
// limpia. Un error de E/S o de permisos sí se devuelve.
func abrirSQLite(dir string) (*sql.DB, error) {
	if dir == "" {
		return nil, ErrDirectorioVacio
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("no pude crear el directorio de la base de datos %q: %w", dir, err)
	}

	ruta := filepath.Join(dir, NombreArchivoDB)
	sqlDB, err := abrirConexionSQLite(ruta)
	if err == nil {
		if err = verificarSaludSQLite(sqlDB); err == nil {
			if err = migrarEsquema(sqlDB); err == nil {
				return sqlDB, nil
			}
		}
	}
	if sqlDB != nil {
		_ = sqlDB.Close()
	}

	if !esErrorCorrupcionSQLite(err) {
		return nil, err
	}

	causa := err
	if err := respaldarSQLiteCorrupta(ruta); err != nil {
		return nil, err
	}
	respaldo := ruta + sufijoRespaldo
	slog.Warn("base de datos SQLite corrupta respaldada; se empieza vacía",
		"ruta", ruta, "respaldo", respaldo, "err", causa)

	sqlDB, err = abrirConexionSQLite(ruta)
	if err != nil {
		return nil, err
	}
	if err := verificarSaludSQLite(sqlDB); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if err := migrarEsquema(sqlDB); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return sqlDB, nil
}

// abrirConexionSQLite abre el *sql.DB con el DSN que fija los PRAGMAs y el
// pool de una única conexión (serializa escrituras sin SQLITE_BUSY).
func abrirConexionSQLite(ruta string) (*sql.DB, error) {
	sqlDB, err := sql.Open("sqlite", construirDSNSQLite(ruta))
	if err != nil {
		return nil, fmt.Errorf("no pude abrir la base de datos SQLite %q: %w", ruta, err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	return sqlDB, nil
}

// construirDSNSQLite arma el DSN de modernc.org/sqlite sobre la ruta plana
// del archivo con los PRAGMAs obligatorios y _txlock=immediate (T100).
func construirDSNSQLite(ruta string) string {
	q := url.Values{}
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "synchronous(NORMAL)")
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "busy_timeout(5000)")
	q.Set("_txlock", "immediate")
	return ruta + "?" + q.Encode()
}

// verificarSaludSQLite fuerza la apertura real del archivo y valida que no
// esté corrupto con PRAGMA quick_check(1).
func verificarSaludSQLite(sqlDB *sql.DB) error {
	var resultado string
	if err := sqlDB.QueryRow("PRAGMA quick_check(1);").Scan(&resultado); err != nil {
		return fmt.Errorf("la base de datos SQLite no es válida: %w", err)
	}
	if resultado != "ok" {
		return fmt.Errorf("database disk image is malformed: %s", resultado)
	}
	return nil
}

// esErrorCorrupcionSQLite reconoce los errores de SQLite que indican archivo
// no válido o imagen corrupta (SQLITE_NOTADB / SQLITE_CORRUPT).
func esErrorCorrupcionSQLite(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "file is not a database") ||
		strings.Contains(msg, "not a database") ||
		strings.Contains(msg, "database disk image is malformed") ||
		strings.Contains(msg, "malformed") ||
		strings.Contains(msg, "sqlite_notadb") ||
		strings.Contains(msg, "sqlite_corrupt")
}

// respaldarSQLiteCorrupta mueve comfort_anime.db (y sus -wal/-shm si
// existen) a .bak para dejar el camino limpio a una base nueva. Debe
// llamarse con la conexión ya cerrada (en Windows el rename falla con lock).
func respaldarSQLiteCorrupta(ruta string) error {
	respaldo := ruta + sufijoRespaldo
	if err := os.Remove(respaldo); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("no pude sustituir el respaldo anterior de la base de datos %q: %w", respaldo, err)
	}
	if err := os.Rename(ruta, respaldo); err != nil {
		return fmt.Errorf("no pude respaldar la base de datos SQLite corrupta %q: %w", ruta, err)
	}
	for _, sufijo := range []string{"-wal", "-shm"} {
		origen := ruta + sufijo
		if _, err := os.Stat(origen); err != nil {
			continue
		}
		destino := origen + sufijoRespaldo
		_ = os.Remove(destino)
		if err := os.Rename(origen, destino); err != nil {
			// Tras respaldar el principal, un sidecar que no se puede
			// renombrar se limpia para no contaminar la base nueva.
			_ = os.Remove(origen)
		}
	}
	return nil
}

// cerrarSQLite vacía el WAL sobre comfort_anime.db (best-effort) y cierra la
// conexión.
func cerrarSQLite(sqlDB *sql.DB) error {
	if sqlDB == nil {
		return nil
	}
	_, _ = sqlDB.Exec("PRAGMA wal_checkpoint(TRUNCATE);")
	return sqlDB.Close()
}
