package db

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Descartados es el almacén de series descartadas de «Continuar viendo»,
// respaldado por la tabla SQLite continuar_descartados (T118c). Cero valor no
// es válido: usa OpenDescartados o (*DB).Descartados.
type Descartados struct {
	mu          sync.Mutex
	sqlDB       *sql.DB
	dueno       *DB // solo cuando se abrió en solitario con OpenDescartados
	padre       *DB // *DB subyacente para comprobar estado cerrado
	propietario bool
	now         func() time.Time // reloj inyectable; por defecto el de DB/time.Now
}

// Descartados devuelve una vista de descartados que comparte la MISMA conexión
// *sql.DB de d. El Close de esa vista es un no-op: la conexión pertenece a d.
func (d *DB) Descartados() *Descartados {
	return &Descartados{
		sqlDB: d.sqlDB,
		padre: d,
		now:   func() time.Time { return d.reloj() },
	}
}

// OpenDescartados abre el almacén de descartados del directorio indicado,
// creando el directorio y la base SQLite si hace falta. dir vacío no tiene
// significado especial (P3: este paquete no decide rutas): devuelve
// ErrDirectorioVacio, el mismo error que Open y OpenFavorites.
//
// La instancia es propietaria de su propia base: Close la cierra (la base es
// la misma comfort_anime.db del directorio, compartida con historial y
// favoritos).
func OpenDescartados(dir string) (*Descartados, error) {
	if dir == "" {
		return nil, ErrDirectorioVacio
	}
	d, err := Open(dir)
	if err != nil {
		return nil, err
	}
	desc := d.Descartados()
	desc.dueno = d
	desc.propietario = true
	return desc, nil
}

// Close cierra la base solo si fue abierta por OpenDescartados; cuando la
// vista cuelga de (*DB).Descartados() es un no-op. Idempotente.
func (d *Descartados) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.propietario || d.dueno == nil {
		return nil
	}
	return d.dueno.Close()
}

// reloj devuelve la hora actual según el reloj inyectable de la vista.
func (d *Descartados) reloj() time.Time {
	if d.now != nil {
		return d.now()
	}
	return time.Now()
}

// estaCerrado indica si la base subyacente está cerrada. Debe llamarse con
// d.mu adquirido (orden de locks: d.mu → d.padre.mu).
func (d *Descartados) estaCerrado() bool {
	if d.padre == nil {
		return true
	}
	d.padre.mu.Lock()
	defer d.padre.mu.Unlock()
	return d.padre.cerrado
}

// Descartar quita una serie de «Continuar viendo». Devuelve true si la clave
// era nueva y false si ya estaba descartada —en ese caso ACTUALIZA
// dismissed_at con el sello nuevo, para que el re-descarte vuelva a ocultar
// el progreso visto desde el descarte anterior—.
//
// Requiere Provider y AnimeID no vacíos. dismissedAt == 0 se sella con
// reloj().Unix(); un valor distinto de cero se conserva. Si el sello no cambia
// no se ejecuta UPDATE. Cerrado ⇒ ErrCerrado.
func (d *Descartados) Descartar(provider, animeID string, dismissedAt int64) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.estaCerrado() {
		return false, ErrCerrado
	}
	if provider == "" || animeID == "" {
		return false, errors.New("el descarte necesita provider y anime_id")
	}
	if dismissedAt == 0 {
		dismissedAt = d.reloj().Unix()
	}

	tx, err := d.sqlDB.Begin()
	if err != nil {
		return false, fmt.Errorf("no pude iniciar la transacción de descartados: %w", err)
	}
	defer tx.Rollback()

	var actual int64
	err = tx.QueryRow(
		`SELECT dismissed_at FROM continuar_descartados WHERE provider = ? AND anime_id = ? LIMIT 1`,
		provider, animeID,
	).Scan(&actual)
	switch {
	case err == sql.ErrNoRows:
		if _, err := tx.Exec(
			`INSERT INTO continuar_descartados (provider, anime_id, dismissed_at) VALUES (?, ?, ?)`,
			provider, animeID, dismissedAt,
		); err != nil {
			return false, fmt.Errorf("no pude guardar el descarte: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return false, fmt.Errorf("no pude confirmar el descarte: %w", err)
		}
		return true, nil
	case err != nil:
		return false, fmt.Errorf("no pude comprobar el descarte: %w", err)
	default:
		if actual == dismissedAt {
			return false, nil
		}
		if _, err := tx.Exec(
			`UPDATE continuar_descartados SET dismissed_at = ? WHERE provider = ? AND anime_id = ?`,
			dismissedAt, provider, animeID,
		); err != nil {
			return false, fmt.Errorf("no pude actualizar el descarte: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return false, fmt.Errorf("no pude confirmar el descarte: %w", err)
		}
		return false, nil
	}
}

// Restaurar devuelve una serie a «Continuar viendo» quitando su descarte.
// Devuelve true si existía; false si no. Cerrado ⇒ ErrCerrado.
func (d *Descartados) Restaurar(provider, animeID string) (bool, error) {
	quitados, err := d.RestaurarClaves([]ClaveAnime{{Provider: provider, AnimeID: animeID}})
	return quitados > 0, err
}

// DescartarClaves descarta en bloque una lista de claves dentro de UNA única
// transacción SQLite. Devuelve el número de claves NUEVAS. Las claves vacías
// se ignoran sin error y las duplicadas se deduplican. Las claves ya presentes
// actualizan dismissed_at cuando difiere, sin contar como nuevas.
// Cerrado ⇒ ErrCerrado.
func (d *Descartados) DescartarClaves(claves []ClaveAnime, dismissedAt int64) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.estaCerrado() {
		return 0, ErrCerrado
	}
	claves = clavesValidas(claves)
	if len(claves) == 0 {
		return 0, nil
	}
	if dismissedAt == 0 {
		dismissedAt = d.reloj().Unix()
	}

	tx, err := d.sqlDB.Begin()
	if err != nil {
		return 0, fmt.Errorf("no pude iniciar la transacción de descartados: %w", err)
	}
	defer tx.Rollback()

	nuevas := 0
	cambios := false
	for _, c := range claves {
		var actual int64
		err := tx.QueryRow(
			`SELECT dismissed_at FROM continuar_descartados WHERE provider = ? AND anime_id = ? LIMIT 1`,
			c.Provider, c.AnimeID,
		).Scan(&actual)
		switch {
		case err == sql.ErrNoRows:
			if _, err := tx.Exec(
				`INSERT INTO continuar_descartados (provider, anime_id, dismissed_at) VALUES (?, ?, ?)`,
				c.Provider, c.AnimeID, dismissedAt,
			); err != nil {
				return 0, fmt.Errorf("no pude guardar el descarte del lote: %w", err)
			}
			nuevas++
			cambios = true
		case err != nil:
			return 0, fmt.Errorf("no pude comprobar el descarte del lote: %w", err)
		default:
			if actual != dismissedAt {
				if _, err := tx.Exec(
					`UPDATE continuar_descartados SET dismissed_at = ? WHERE provider = ? AND anime_id = ?`,
					dismissedAt, c.Provider, c.AnimeID,
				); err != nil {
					return 0, fmt.Errorf("no pude actualizar el descarte del lote: %w", err)
				}
				cambios = true
			}
		}
	}
	if !cambios {
		return 0, nil
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("no pude confirmar el lote de descartados: %w", err)
	}
	return nuevas, nil
}

// RestaurarClaves restaura en bloque una lista de claves dentro de UNA única
// transacción SQLite. Devuelve cuántas entradas se han quitado. Las claves
// vacías se ignoran sin error y las duplicadas se deduplican.
// Cerrado ⇒ ErrCerrado.
func (d *Descartados) RestaurarClaves(claves []ClaveAnime) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.estaCerrado() {
		return 0, ErrCerrado
	}
	claves = clavesValidas(claves)
	if len(claves) == 0 {
		return 0, nil
	}

	tx, err := d.sqlDB.Begin()
	if err != nil {
		return 0, fmt.Errorf("no pude iniciar la transacción de restauración: %w", err)
	}
	defer tx.Rollback()

	quitados := 0
	for _, c := range claves {
		res, err := tx.Exec(
			`DELETE FROM continuar_descartados WHERE provider = ? AND anime_id = ?`,
			c.Provider, c.AnimeID,
		)
		if err != nil {
			return 0, fmt.Errorf("no pude restaurar el descarte del lote: %w", err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return 0, fmt.Errorf("no pude contar los descartes restaurados: %w", err)
		}
		quitados += int(n)
	}
	if quitados == 0 {
		return 0, nil
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("no pude confirmar la restauración de descartados: %w", err)
	}
	return quitados, nil
}

// Vaciar borra todas las entradas del almacén de descartados y devuelve
// cuántas había. Ya vacío ⇒ 0 sin error. Cerrado ⇒ ErrCerrado.
func (d *Descartados) Vaciar() (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.estaCerrado() {
		return 0, ErrCerrado
	}
	res, err := d.sqlDB.Exec(`DELETE FROM continuar_descartados`)
	if err != nil {
		return 0, fmt.Errorf("no pude vaciar los descartados: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("no pude contar los descartes vaciados: %w", err)
	}
	return int(n), nil
}

// DescartadoEn dice si la serie está descartada y con qué sello. Cerrado o no
// encontrada ⇒ (0, false).
func (d *Descartados) DescartadoEn(provider, animeID string) (int64, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.estaCerrado() {
		return 0, false
	}
	var at int64
	err := d.sqlDB.QueryRow(
		`SELECT dismissed_at FROM continuar_descartados WHERE provider = ? AND anime_id = ? LIMIT 1`,
		provider, animeID,
	).Scan(&at)
	if err != nil {
		return 0, false
	}
	return at, true
}

// Listar devuelve todos los descartes ordenados por dismissed_at descendente
// (lo más reciente primero) y, con empate, por clave ascendente (proveedor y
// slug). El resultado nunca es nil y sus elementos son copias. Cerrado ⇒
// slice vacío no nil.
func (d *Descartados) Listar() []DescartadoRegistro {
	d.mu.Lock()
	defer d.mu.Unlock()

	salida := make([]DescartadoRegistro, 0)
	if d.estaCerrado() {
		return salida
	}
	rows, err := d.sqlDB.Query(`
		SELECT provider, anime_id, dismissed_at
		FROM continuar_descartados
		ORDER BY dismissed_at DESC, provider ASC, anime_id ASC`)
	if err != nil {
		return salida
	}
	defer rows.Close()

	for rows.Next() {
		var r DescartadoRegistro
		if err := rows.Scan(&r.Provider, &r.AnimeID, &r.DismissedAt); err != nil {
			return salida
		}
		salida = append(salida, r)
	}
	if rows.Err() != nil {
		return salida
	}
	return salida
}
