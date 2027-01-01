// Package db persiste el historial de visualización (T22) y los favoritos
// (T42) en una base SQLite (T100/T101) dentro de un directorio inyectable: lo
// elige quien llama —en la app, app.go decide la ruta— y en los tests es
// t.TempDir(). Este paquete NO consulta el sistema (P3: portabilidad Android,
// ver portabilidad_test). Abrir el almacén es cosa del núcleo de la app
// (arrancar en startup, cerrar en shutdown).
//
// Qué guarda: registros models.WatchProgress (un episodio dentro de un
// anime), con IsWatched CALCULADO AQUÍ —no confíes en el que traiga el
// llamador—: CurrentTime/TotalDuration >= UmbralIsWatched, ignorando los
// episodios con TotalDuration <= 0.
//
// T41: cada guardada sella UpdatedAt (si el registro viene sin fecha) y
// rellena Provider; LastPerAnime da el último registro por anime ordenado
// por recencia —lo que pinta la barra lateral— y DeleteAnime /
// DeleteProvider / Clear borran registros.
//
// T101: la persistencia real es SQLite (comfort_anime.db); DB y Favorites
// comparten las mismas firmas públicas y reglas de negocio que en T22/T41/T42.
package db

import (
	"database/sql"
	"errors"
	"log/slog"
	"sync"
	"time"
)

const (
	// UmbralIsWatched es la fracción mínima de un episodio que hay que tener
	// vista para darlo por visto: CurrentTime/TotalDuration >= 0.90. Es el
	// único punto donde se decide ese criterio (constante configurable).
	UmbralIsWatched = 0.90

	// sufijoRespaldo se añade al nombre para el archivo corrupto: el
	// contenido ilegible se conserva (alguien puede querer recuperarlo a
	// mano) y el sitio queda limpio para empezar de cero.
	sufijoRespaldo = ".bak"
)

// ErrCerrado es lo que devuelven SaveProgress/GetProgress después de Close.
var ErrCerrado = errors.New("el historial de visualización está cerrado")

// ErrDirectorioVacio es lo que devuelve Open cuando el directorio está
// vacío: decidir la ruta por defecto es cosa de quien llama (P3: app.go),
// nunca de este paquete.
var ErrDirectorioVacio = errors.New("el historial necesita un directorio no vacío")

// DB es el almacén del historial. Cero valor no es válido: usa Open. Es
// segura para concurrencia y no crea goroutines.
type DB struct {
	mu      sync.Mutex
	sqlDB   *sql.DB
	cerrado bool
	now     func() time.Time // reloj inyectable; por defecto time.Now (T41)
}

// Open abre el historial del directorio indicado, creando el directorio y la
// base SQLite (comfort_anime.db) si hacen falta. dir vacío no tiene
// significado especial (P3: este paquete no decide rutas): devuelve
// ErrDirectorioVacio y quien llama resuelve la suya.
//
// Si comfort_anime.db está corrupto, abrirSQLite lo respalda como .bak y
// recrea una base limpia SIN devolver error: un historial corrupto nunca hace
// fallar el arranque. Solo un fallo de E/S real (sin permisos, directorio
// inexistente...) devuelve error.
func Open(dir string) (*DB, error) {
	sqlDB, err := abrirSQLite(dir)
	if err != nil {
		return nil, err
	}
	if err := importarJSONLegado(sqlDB, dir, time.Now()); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	d := &DB{sqlDB: sqlDB, now: time.Now}
	// Limpieza rápida best-effort de la caché L2 caducada (T103): que la base
	// no acumule basura histórica en disco. Un fallo no impide arrancar.
	if _, err := d.Cache().PruneExpired(); err != nil {
		slog.Warn("no pude purgar la caché SQLite caducada al abrir", "err", err)
	}
	return d, nil
}

// Cache devuelve la caché persistente L2 (http_cache, T103) sobre la MISMA
// conexión *sql.DB de d: comparte estado cerrado y reloj.
func (d *DB) Cache() *CacheStore {
	return &CacheStore{d: d}
}

// reloj devuelve la hora actual según el reloj inyectable del almacén.
func (d *DB) reloj() time.Time {
	if d.now != nil {
		return d.now()
	}
	return time.Now()
}

// Close deja el almacén cerrado: vacía el WAL (best-effort), cierra la
// conexión SQLite y hace que las llamadas posteriores a SaveProgress,
// GetProgress, DeleteAnime, DeleteEpisode, DeleteProvider o Clear devuelvan
// ErrCerrado (LastPerAnime devuelve una lista vacía). Idempotente.
func (d *DB) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cerrado {
		return nil
	}
	d.cerrado = true
	return cerrarSQLite(d.sqlDB)
}
