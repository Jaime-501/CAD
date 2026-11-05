package app

import (
	"fmt"
	"strings"

	"miapp/internal/db"
	"miapp/internal/models"
)

// filtrarContinuar aplica las decisiones C2/C3 al listado de LastPerAnime:
// quita las series descartadas de «Continuar viendo» salvo que tengan progreso
// NUEVO. Un almacén nil (núcleo sin directorio de datos o con la apertura
// fallida) devuelve la lista tal cual: sin descartes, Continuar se comporta
// exactamente como antes de T105 (C9).
//
// La comparación es estricta (updated_at > dismissed_at): un guardado en el
// mismo segundo que el descarte NO resucita la serie, y un registro antiguo
// sin fecha (updated_at == 0) nunca reaparece. El resultado nunca es nil.
func filtrarContinuar(lista []models.WatchProgress, d *db.Descartados) []models.WatchProgress {
	salida := make([]models.WatchProgress, 0, len(lista))
	for _, r := range lista {
		if d != nil {
			if sello, descartada := d.DescartadoEn(r.ProviderName(), r.AnimeID); descartada && r.UpdatedAt <= sello {
				continue
			}
		}
		salida = append(salida, r)
	}
	return salida
}

// DescartarContinuarClaves quita de «Continuar viendo» las series indicadas
// (T105) y devuelve cuántas claves eran nuevas. El frontend arma la lista con
// lo que muestra Continuar; el descarte de un proveedor o del todo es la misma
// operación con más claves, así que no hay métodos por proveedor.
//
// No se valida el proveedor contra el registro (una serie puede venir de un
// proveedor ya retirado): db ignora las claves vacías y deduplica. El sello lo
// pone el reloj del almacén (0). Una lista vacía devuelve (0, nil) sin tocar
// el almacén. Sin almacén de descartes, ErrDescartadosNoDisponible.
func (n *Nucleo) DescartarContinuarClaves(claves []models.ContinuarClave) (int, error) {
	if len(claves) == 0 {
		return 0, nil
	}
	d := n.descartadosAbierto()
	if d == nil {
		return 0, ErrDescartadosNoDisponible
	}
	return d.DescartarClaves(aClavesDB(claves), 0)
}

// RestaurarContinuarClaves deshace un descarte (el «Deshacer» de Continuar,
// C6): quita las entradas indicadas del almacén y devuelve cuántas había.
// Mismas reglas que el descarte: sin validar el registro, vacías ignoradas y
// duplicadas deduplicadas por db; lista vacía ⇒ (0, nil) sin tocar disco.
func (n *Nucleo) RestaurarContinuarClaves(claves []models.ContinuarClave) (int, error) {
	if len(claves) == 0 {
		return 0, nil
	}
	d := n.descartadosAbierto()
	if d == nil {
		return 0, ErrDescartadosNoDisponible
	}
	return d.RestaurarClaves(aClavesDB(claves))
}

// aClavesDB traduce las claves del contrato Wails al tipo del almacén. El
// almacén es de db y no conoce models (T104).
func aClavesDB(claves []models.ContinuarClave) []db.ClaveAnime {
	salida := make([]db.ClaveAnime, len(claves))
	for i, c := range claves {
		salida[i] = db.ClaveAnime{Provider: c.Provider, AnimeID: c.AnimeID}
	}
	return salida
}

// HistorialCompleto devuelve TODOS los episodios guardados, incluidas las
// series descartadas de «Continuar viendo» (T105): es la fuente de la vista
// Historial, que agrupa por serie en el frontend (P1). Delega en
// GetProgress("") —historial entero, orden de primera guardada y copias—; no
// aplica el filtro de Continuar.
//
// Sin almacén abierto ⇒ ErrHistorialNoDisponible; tras cerrarlo ⇒ ErrCerrado
// (GetProgress sí distingue, a diferencia de LastPerAnime).
func (n *Nucleo) HistorialCompleto() ([]models.WatchProgress, error) {
	h := n.historialAbierto()
	if h == nil {
		return nil, ErrHistorialNoDisponible
	}
	return h.GetProgress("")
}

// BorrarProgresoEpisodio borra un episodio concreto del historial (el borrado
// real de la vista Historial) y devuelve cuántos registros quitó (0 si no
// estaba). Valida los tres campos ANTES de tocar db: un "" llegaría a
// DeleteEpisode tal cual y borraría de más. Sin almacén ⇒
// ErrHistorialNoDisponible; cerrado ⇒ ErrCerrado.
func (n *Nucleo) BorrarProgresoEpisodio(provider, animeID, episodeID string) (int, error) {
	provider = strings.TrimSpace(provider)
	animeID = strings.TrimSpace(animeID)
	episodeID = strings.TrimSpace(episodeID)
	if provider == "" || animeID == "" || episodeID == "" {
		return 0, fmt.Errorf("borrar un episodio necesita proveedor, anime y episodio: provider=%q animeID=%q episodeID=%q",
			provider, animeID, episodeID)
	}
	h := n.historialAbierto()
	if h == nil {
		return 0, ErrHistorialNoDisponible
	}
	return h.DeleteEpisode(provider, animeID, episodeID)
}

// descartadosAbierto devuelve el almacén de descartes bajo el mutex del
// núcleo: nil antes de arrancar o si su apertura falló. db.Descartados no
// tiene Close, así que cerrar no lo invalida (a diferencia del historial).
func (n *Nucleo) descartadosAbierto() *db.Descartados {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.descartados
}
