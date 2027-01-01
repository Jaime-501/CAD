package db

import (
	"database/sql"
	"fmt"
)

// EsquemaActual es la versión de esquema SQLite vigente (PRAGMA user_version).
const EsquemaActual = 2

// esquemaV1 contiene las 4 tablas y los 4 índices oficiales de T100
// (tareas/v1.6_PLAN.md §2).
var esquemaV1 = []string{
	`CREATE TABLE IF NOT EXISTS app_meta (
		key        TEXT    PRIMARY KEY,
		value      TEXT    NOT NULL,
		updated_at INTEGER NOT NULL
	);`,
	`CREATE TABLE IF NOT EXISTS watch_progress (
		id             INTEGER PRIMARY KEY AUTOINCREMENT,
		anime_id       TEXT    NOT NULL CHECK (anime_id <> ''),
		episode_id     TEXT    NOT NULL CHECK (episode_id <> ''),
		provider       TEXT    NOT NULL DEFAULT '',
		current_time   REAL    NOT NULL DEFAULT 0,
		total_duration REAL    NOT NULL DEFAULT 0,
		is_watched     INTEGER NOT NULL DEFAULT 0 CHECK (is_watched IN (0, 1)),
		anime_title    TEXT    NOT NULL DEFAULT '',
		cover_url      TEXT    NOT NULL DEFAULT '',
		episode_number INTEGER NOT NULL DEFAULT 0,
		updated_at     INTEGER NOT NULL DEFAULT 0,
		UNIQUE (anime_id, episode_id)
	);`,
	`CREATE INDEX IF NOT EXISTS idx_watch_progress_anime_seq
		ON watch_progress (anime_id, id ASC);`,
	`CREATE INDEX IF NOT EXISTS idx_watch_progress_provider_anime_recency
		ON watch_progress (provider, anime_id, updated_at DESC, episode_number DESC, episode_id DESC);`,
	`CREATE TABLE IF NOT EXISTS favorites (
		provider   TEXT    NOT NULL CHECK (provider <> ''),
		anime_id   TEXT    NOT NULL CHECK (anime_id <> ''),
		title      TEXT    NOT NULL DEFAULT '',
		cover_url  TEXT    NOT NULL DEFAULT '',
		added_at   INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (provider, anime_id)
	);`,
	`CREATE INDEX IF NOT EXISTS idx_favorites_added_at
		ON favorites (added_at DESC, provider ASC, anime_id ASC);`,
	`CREATE TABLE IF NOT EXISTS http_cache (
		cache_key  TEXT    PRIMARY KEY,
		kind       TEXT    NOT NULL CHECK (kind IN ('home', 'detail')),
		provider   TEXT    NOT NULL CHECK (provider <> ''),
		payload    TEXT    NOT NULL,
		expires_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL
	);`,
	`CREATE INDEX IF NOT EXISTS idx_http_cache_expires_at
		ON http_cache (expires_at);`,
}

// esquemaV2 añade la tabla continuar_descartados y su índice (T118c).
var esquemaV2 = []string{
	`CREATE TABLE IF NOT EXISTS continuar_descartados (
		provider     TEXT    NOT NULL CHECK (provider <> ''),
		anime_id     TEXT    NOT NULL CHECK (anime_id <> ''),
		dismissed_at INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (provider, anime_id)
	);`,
	`CREATE INDEX IF NOT EXISTS idx_continuar_descartados_dismissed_at
		ON continuar_descartados (dismissed_at DESC, provider ASC, anime_id ASC);`,
}

// migrarEsquema lee PRAGMA user_version y aplica las migraciones pendientes de
// forma transaccional (v0 → v1 → v2, o v1 → v2). Es idempotente: una base ya
// en EsquemaActual no se toca. Una versión futura (> EsquemaActual) es un
// error en español.
func migrarEsquema(sqlDB *sql.DB) error {
	var version int
	if err := sqlDB.QueryRow("PRAGMA user_version;").Scan(&version); err != nil {
		return fmt.Errorf("no pude leer la versión de esquema SQLite: %w", err)
	}
	if version > EsquemaActual {
		return fmt.Errorf("versión de esquema SQLite %d no soportada (máxima %d)", version, EsquemaActual)
	}
	if version < 1 {
		if err := aplicarEsquemaV1(sqlDB); err != nil {
			return err
		}
	}
	if version < 2 {
		if err := aplicarEsquemaV2(sqlDB); err != nil {
			return err
		}
	}
	return nil
}

// aplicarEsquemaV1 crea las tablas, índices y marca user_version = 1 dentro
// de una única transacción.
func aplicarEsquemaV1(sqlDB *sql.DB) error {
	tx, err := sqlDB.Begin()
	if err != nil {
		return fmt.Errorf("no pude iniciar la transacción del esquema SQLite: %w", err)
	}
	defer tx.Rollback()

	for _, sentencia := range esquemaV1 {
		if _, err := tx.Exec(sentencia); err != nil {
			return fmt.Errorf("no pude aplicar el esquema SQLite v1: %w", err)
		}
	}
	if _, err := tx.Exec("PRAGMA user_version = 1;"); err != nil {
		return fmt.Errorf("no pude fijar user_version del esquema SQLite: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("no pude confirmar el esquema SQLite v1: %w", err)
	}
	return nil
}

// aplicarEsquemaV2 crea la tabla continuar_descartados, su índice y marca
// user_version = 2 dentro de una única transacción.
func aplicarEsquemaV2(sqlDB *sql.DB) error {
	tx, err := sqlDB.Begin()
	if err != nil {
		return fmt.Errorf("no pude iniciar la transacción del esquema SQLite v2: %w", err)
	}
	defer tx.Rollback()

	for _, sentencia := range esquemaV2 {
		if _, err := tx.Exec(sentencia); err != nil {
			return fmt.Errorf("no pude aplicar el esquema SQLite v2: %w", err)
		}
	}
	if _, err := tx.Exec("PRAGMA user_version = 2;"); err != nil {
		return fmt.Errorf("no pude fijar user_version del esquema SQLite v2: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("no pude confirmar el esquema SQLite v2: %w", err)
	}
	return nil
}
