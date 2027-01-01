package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"miapp/internal/cache"
	"miapp/internal/db"
	"miapp/internal/models"
	"miapp/internal/scraper"
	"miapp/internal/scraper/jkanime/extractors"
)

// nuevoNucleoEnDir crea un Nucleo real-en-cuanto-a-BD sobre dir con los
// proveedores indicados, sin arrancar ni registrar cleanup automático (el
// llamador gestiona Arrancar/Cerrar para probar reinicios).
func nuevoNucleoEnDir(t *testing.T, dir string, ps ...scraper.Provider) (*Nucleo, *emisorFalso) {
	t.Helper()
	reg := scraper.NewRegistry()
	for _, p := range ps {
		if err := reg.Register(p); err != nil {
			t.Fatalf("no pude registrar %q: %v", p.Name(), err)
		}
	}
	emis := nuevoEmisorFalso()
	px := nuevoProxyFalso()
	n := NuevoNucleo(reg, px, extractors.SelectBestSource, emis.emitir, cache.New(ttlCacheDetalle), dir)
	return n, emis
}

func existeArchivo(t *testing.T, ruta string) bool {
	t.Helper()
	_, err := os.Stat(ruta)
	if err == nil {
		return true
	}
	if os.IsNotExist(err) {
		return false
	}
	t.Fatalf("os.Stat(%q): %v", ruta, err)
	return false
}

// TestNucleoMigraJSONExistenteAlArrancar siembra historial.json y
// favoritos.json antes de Arrancar, comprueba que los datos quedan accesibles
// desde el Nucleo y que en disco se crean comfort_anime.db y ambos .bak.
func TestNucleoMigraJSONExistenteAlArrancar(t *testing.T) {
	dir := t.TempDir()
	historial := []models.WatchProgress{
		{
			AnimeID:       "bleach",
			EpisodeID:     "jkanime:bleach:episode:1",
			Provider:      proveedorPrincipal,
			CurrentTime:   120,
			TotalDuration: 1200,
			AnimeTitle:    "Bleach",
			CoverURL:      "https://example.test/bleach.jpg",
			EpisodeNumber: 1,
			UpdatedAt:     1700000100,
		},
	}
	favoritos := []models.Favorite{
		{
			Provider: proveedorPrincipal,
			AnimeID:  "naruto",
			Title:    "Naruto",
			CoverURL: "https://example.test/naruto.jpg",
			AddedAt:  1700000200,
		},
	}
	histJSON, err := json.MarshalIndent(historial, "", "  ")
	if err != nil {
		t.Fatalf("marshal historial: %v", err)
	}
	favJSON, err := json.MarshalIndent(favoritos, "", "  ")
	if err != nil {
		t.Fatalf("marshal favoritos: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "historial.json"), histJSON, 0o600); err != nil {
		t.Fatalf("escribir historial.json: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "favoritos.json"), favJSON, 0o600); err != nil {
		t.Fatalf("escribir favoritos.json: %v", err)
	}

	n, emis := nuevoNucleoEnDir(t, dir, &proveedorFalso{nombre: proveedorPrincipal})
	if err := n.Arrancar(emis.emitir); err != nil {
		t.Fatalf("Arrancar: %v", err)
	}
	t.Cleanup(func() { _ = n.Cerrar() })

	prog, err := n.VerProgreso("bleach")
	if err != nil {
		t.Fatalf("VerProgreso: %v", err)
	}
	if len(prog) != 1 || prog[0].EpisodeID != "jkanime:bleach:episode:1" || prog[0].CurrentTime != 120 {
		t.Fatalf("VerProgreso = %+v; se esperaba 1 entrada de bleach ep 1", prog)
	}

	reciente, err := n.HistorialReciente()
	if err != nil {
		t.Fatalf("HistorialReciente: %v", err)
	}
	if len(reciente) != 1 || reciente[0].AnimeID != "bleach" {
		t.Fatalf("HistorialReciente = %+v; se esperaba bleach", reciente)
	}

	favs, err := n.ListarFavoritos()
	if err != nil {
		t.Fatalf("ListarFavoritos: %v", err)
	}
	if len(favs) != 1 || favs[0].AnimeID != "naruto" || favs[0].Provider != proveedorPrincipal {
		t.Fatalf("ListarFavoritos = %+v; se esperaba naruto", favs)
	}

	for _, nombre := range []string{db.NombreArchivoDB, "historial.json.bak", "favoritos.json.bak"} {
		if !existeArchivo(t, filepath.Join(dir, nombre)) {
			t.Errorf("falta %s en %s", nombre, dir)
		}
	}
	for _, nombre := range []string{"historial.json", "favoritos.json"} {
		if existeArchivo(t, filepath.Join(dir, nombre)) {
			t.Errorf("no debería seguir existiendo %s sin .bak", nombre)
		}
	}
}

// TestNucleoHomePersisteEnSQLiteEntreReinicios comprueba que L2 evita volver
// al proveedor tras reiniciar el Nucleo y que noCache=true salta L1 y L2.
func TestNucleoHomePersisteEnSQLiteEntreReinicios(t *testing.T) {
	dir := t.TempDir()
	hp1 := &homeFalso{
		proveedorFalso: proveedorFalso{nombre: proveedorPrincipal},
		secciones:      seccionesDePrueba(),
	}
	n1, emis1 := nuevoNucleoEnDir(t, dir, hp1)
	if err := n1.Arrancar(emis1.emitir); err != nil {
		t.Fatalf("Arrancar 1: %v", err)
	}
	got1, err := n1.Home(context.Background(), proveedorPrincipal, false)
	if err != nil {
		t.Fatalf("Home 1: %v", err)
	}
	if len(got1) != 2 || hp1.totalLlamadas() != 1 {
		t.Fatalf("Home 1: len=%d llamadas=%d; se esperaba 2 y 1", len(got1), hp1.totalLlamadas())
	}
	if err := n1.Cerrar(); err != nil {
		t.Fatalf("Cerrar 1: %v", err)
	}

	// Segundo Nucleo nuevo (L1 vacía) sobre el mismo dir.
	actualizadas := []models.HomeSection{
		{ID: "emision", Title: "En emisión", Items: []models.Anime{
			{ID: "one-piece", Title: "One Piece", Provider: proveedorPrincipal},
		}},
	}
	hp2 := &homeFalso{
		proveedorFalso: proveedorFalso{nombre: proveedorPrincipal},
		secciones:      actualizadas,
	}
	n2, emis2 := nuevoNucleoEnDir(t, dir, hp2)
	if err := n2.Arrancar(emis2.emitir); err != nil {
		t.Fatalf("Arrancar 2: %v", err)
	}
	t.Cleanup(func() { _ = n2.Cerrar() })

	got2, err := n2.Home(context.Background(), proveedorPrincipal, false)
	if err != nil {
		t.Fatalf("Home 2 (desde L2): %v", err)
	}
	if hp2.totalLlamadas() != 0 {
		t.Fatalf("Home 2 debía leer de SQLite L2 sin llamar al provider: llamadas=%d", hp2.totalLlamadas())
	}
	if len(got2) != 2 || got2[0].Items[0].ID != "bleach" {
		t.Fatalf("Home 2 devolvió datos inesperados: %+v", got2)
	}

	// noCache=true salta L1 y L2 y refresca desde el provider.
	got3, err := n2.Home(context.Background(), proveedorPrincipal, true)
	if err != nil {
		t.Fatalf("Home 3 (noCache): %v", err)
	}
	if hp2.totalLlamadas() != 1 {
		t.Fatalf("noCache debía llamar al provider: llamadas=%d", hp2.totalLlamadas())
	}
	if len(got3) != 1 || got3[0].Items[0].ID != "one-piece" {
		t.Fatalf("Home 3 no devolvió secciones actualizadas: %+v", got3)
	}
}

// TestNucleoDetalleCompletoPersisteEnSQLiteEntreReinicios verifica que un
// stream completado se persiste en L2 y que un segundo Nucleo lo sirve sin
// llamar al provider, con episodios ordenados y emitiendo episodes:complete.
func TestNucleoDetalleCompletoPersisteEnSQLiteEntreReinicios(t *testing.T) {
	dir := t.TempDir()
	st1 := &streamerFalso{
		proveedorFalso: proveedorFalso{nombre: proveedorPrincipal},
		streamF: func(ctx context.Context, id string, onBatch func(models.EpisodeBatch)) (models.AnimeDetail, []models.Episode, error) {
			det := models.AnimeDetail{ID: id, Title: "Bleach", Provider: proveedorPrincipal, Status: "Finalizado"}
			ep1 := models.Episode{ID: "jkanime:bleach:episode:1", Number: 1, Kind: models.KindEpisode}
			ep2 := models.Episode{ID: "jkanime:bleach:episode:2", Number: 2, Kind: models.KindEpisode}
			ep3 := models.Episode{ID: "jkanime:bleach:episode:3", Number: 3, Kind: models.KindEpisode}
			// Enviamos ep3 antes de ep2 para verificar ordenación al hidratar desde L2.
			onBatch(models.EpisodeBatch{AnimeID: id, Batch: 2, Episodes: []models.Episode{ep3}})
			onBatch(models.EpisodeBatch{AnimeID: id, Batch: 3, Episodes: []models.Episode{ep2}, Done: true})
			return det, []models.Episode{ep1}, nil
		},
	}

	n1, emis1 := nuevoNucleoEnDir(t, dir, st1)
	if err := n1.Arrancar(emis1.emitir); err != nil {
		t.Fatalf("Arrancar 1: %v", err)
	}
	if _, err := n1.Detalle(context.Background(), proveedorPrincipal, "bleach"); err != nil {
		t.Fatalf("Detalle 1: %v", err)
	}
	emis1.esperar(t, 3) // 2 updates + 1 complete
	if err := n1.Cerrar(); err != nil {
		t.Fatalf("Cerrar 1: %v", err)
	}

	// Segundo Nucleo nuevo sobre el mismo dir: L1 vacía, debe hidratar de L2.
	st2 := &streamerFalso{
		proveedorFalso: proveedorFalso{nombre: proveedorPrincipal},
		streamF: func(ctx context.Context, id string, onBatch func(models.EpisodeBatch)) (models.AnimeDetail, []models.Episode, error) {
			t.Errorf("no debía llamarse al provider en hit de L2")
			return models.AnimeDetail{}, nil, errors.New("no esperado")
		},
	}
	n2, emis2 := nuevoNucleoEnDir(t, dir, st2)
	if err := n2.Arrancar(emis2.emitir); err != nil {
		t.Fatalf("Arrancar 2: %v", err)
	}
	t.Cleanup(func() { _ = n2.Cerrar() })

	res, err := n2.Detalle(context.Background(), proveedorPrincipal, "bleach")
	if err != nil {
		t.Fatalf("Detalle 2 (L2): %v", err)
	}
	if ops := st2.operaciones(); len(ops) != 0 {
		t.Fatalf("st2 recibió operaciones inesperadas: %v", ops)
	}
	if res.Detail.ID != "bleach" || res.Detail.Title != "Bleach" {
		t.Fatalf("Detail inesperado: %+v", res.Detail)
	}
	if len(res.Episodes) != 3 || res.Episodes[0].Number != 1 || res.Episodes[1].Number != 2 || res.Episodes[2].Number != 3 {
		t.Fatalf("episodios inesperados o desordenados: %+v", res.Episodes)
	}
	evts := emis2.lista()
	if len(evts) != 1 || evts[0].Nombre != "episodes:complete" {
		t.Fatalf("eventos esperados = [episodes:complete]; recibidos = %+v", evts)
	}
	comp, ok := evts[0].Datos.(EpisodiosCompletados)
	if !ok || comp.AnimeID != "bleach" || comp.Error != "" {
		t.Fatalf("payload episodes:complete inesperado: %+v", evts[0].Datos)
	}
}

// TestNucleoDetalleIncompletoOFallidoNoPersisteEnSQLite comprueba que un
// stream que falla o se cancela antes de Done no deja entrada en L2.
func TestNucleoDetalleIncompletoOFallidoNoPersisteEnSQLite(t *testing.T) {
	t.Run("stream fallido con Done+Err", func(t *testing.T) {
		dir := t.TempDir()
		st1 := &streamerFalso{
			proveedorFalso: proveedorFalso{nombre: proveedorPrincipal},
			streamF: func(ctx context.Context, id string, onBatch func(models.EpisodeBatch)) (models.AnimeDetail, []models.Episode, error) {
				det := models.AnimeDetail{ID: id, Title: "Fallo", Provider: proveedorPrincipal}
				ep1 := models.Episode{ID: "jkanime:fallo:episode:1", Number: 1, Kind: models.KindEpisode}
				onBatch(models.EpisodeBatch{AnimeID: id, Batch: 2, Done: true, Err: "timeout de página"})
				return det, []models.Episode{ep1}, nil
			},
		}
		n1, emis1 := nuevoNucleoEnDir(t, dir, st1)
		if err := n1.Arrancar(emis1.emitir); err != nil {
			t.Fatalf("Arrancar 1: %v", err)
		}
		if _, err := n1.Detalle(context.Background(), proveedorPrincipal, "fallo"); err != nil {
			t.Fatalf("Detalle 1: %v", err)
		}
		emis1.esperar(t, 2)
		if err := n1.Cerrar(); err != nil {
			t.Fatalf("Cerrar 1: %v", err)
		}

		llamadas2 := 0
		st2 := &streamerFalso{
			proveedorFalso: proveedorFalso{nombre: proveedorPrincipal},
			streamF: func(ctx context.Context, id string, onBatch func(models.EpisodeBatch)) (models.AnimeDetail, []models.Episode, error) {
				llamadas2++
				det := models.AnimeDetail{ID: id, Title: "Recuperado", Provider: proveedorPrincipal}
				onBatch(models.EpisodeBatch{AnimeID: id, Batch: 1, Done: true})
				return det, nil, nil
			},
		}
		n2, emis2 := nuevoNucleoEnDir(t, dir, st2)
		if err := n2.Arrancar(emis2.emitir); err != nil {
			t.Fatalf("Arrancar 2: %v", err)
		}
		t.Cleanup(func() { _ = n2.Cerrar() })

		res, err := n2.Detalle(context.Background(), proveedorPrincipal, "fallo")
		if err != nil {
			t.Fatalf("Detalle 2: %v", err)
		}
		if llamadas2 != 1 || res.Detail.Title != "Recuperado" {
			t.Fatalf("L2 no debía tener el stream fallido: llamadas=%d title=%q", llamadas2, res.Detail.Title)
		}
	})

	t.Run("stream incompleto cancelado al cerrar", func(t *testing.T) {
		dir := t.TempDir()
		var wg sync.WaitGroup
		wg.Add(1)
		listo := make(chan struct{})
		st1 := &streamerFalso{
			proveedorFalso: proveedorFalso{nombre: proveedorPrincipal},
			streamF: func(ctx context.Context, id string, onBatch func(models.EpisodeBatch)) (models.AnimeDetail, []models.Episode, error) {
				det := models.AnimeDetail{ID: id, Title: "Incompleto", Provider: proveedorPrincipal}
				ep1 := models.Episode{ID: "jkanime:incompleto:episode:1", Number: 1, Kind: models.KindEpisode}
				go func() {
					defer wg.Done()
					close(listo)
					<-ctx.Done()
				}()
				return det, []models.Episode{ep1}, nil
			},
		}
		n1, emis1 := nuevoNucleoEnDir(t, dir, st1)
		if err := n1.Arrancar(emis1.emitir); err != nil {
			t.Fatalf("Arrancar 1: %v", err)
		}
		if _, err := n1.Detalle(context.Background(), proveedorPrincipal, "incompleto"); err != nil {
			t.Fatalf("Detalle 1: %v", err)
		}
		<-listo
		if err := n1.Cerrar(); err != nil {
			t.Fatalf("Cerrar 1: %v", err)
		}
		wg.Wait()

		llamadas2 := 0
		st2 := &streamerFalso{
			proveedorFalso: proveedorFalso{nombre: proveedorPrincipal},
			streamF: func(ctx context.Context, id string, onBatch func(models.EpisodeBatch)) (models.AnimeDetail, []models.Episode, error) {
				llamadas2++
				det := models.AnimeDetail{ID: id, Title: "CompletoAhora", Provider: proveedorPrincipal}
				onBatch(models.EpisodeBatch{AnimeID: id, Batch: 1, Done: true})
				return det, nil, nil
			},
		}
		n2, emis2 := nuevoNucleoEnDir(t, dir, st2)
		if err := n2.Arrancar(emis2.emitir); err != nil {
			t.Fatalf("Arrancar 2: %v", err)
		}
		t.Cleanup(func() { _ = n2.Cerrar() })

		res, err := n2.Detalle(context.Background(), proveedorPrincipal, "incompleto")
		if err != nil {
			t.Fatalf("Detalle 2: %v", err)
		}
		if llamadas2 != 1 || res.Detail.Title != "CompletoAhora" {
			t.Fatalf("L2 no debía tener el stream incompleto: llamadas=%d title=%q", llamadas2, res.Detail.Title)
		}
	})
}

// TestNucleoCerrarVaciaWALYBloquearGuardadosTardios comprueba que Cerrar
// impide guardados tardíos (db.ErrCerrado) y deja todos los datos íntegros en
// comfort_anime.db para el siguiente arranque.
func TestNucleoCerrarVaciaWALYBloquearGuardadosTardios(t *testing.T) {
	dir := t.TempDir()
	prov := &proveedorFalso{nombre: proveedorPrincipal}
	n1, emis1 := nuevoNucleoEnDir(t, dir, prov)
	if err := n1.Arrancar(emis1.emitir); err != nil {
		t.Fatalf("Arrancar 1: %v", err)
	}
	if err := n1.GuardarProgreso(models.WatchProgress{
		AnimeID:       "bleach",
		EpisodeID:     "jkanime:bleach:episode:5",
		Provider:      proveedorPrincipal,
		CurrentTime:   300,
		TotalDuration: 1200,
		EpisodeNumber: 5,
	}); err != nil {
		t.Fatalf("GuardarProgreso: %v", err)
	}
	if err := n1.AgregarFavorito(models.Favorite{
		Provider: proveedorPrincipal,
		AnimeID:  "bleach",
		Title:    "Bleach",
	}); err != nil {
		t.Fatalf("AgregarFavorito: %v", err)
	}

	if err := n1.Cerrar(); err != nil {
		t.Fatalf("Cerrar 1: %v", err)
	}

	err := n1.GuardarProgreso(models.WatchProgress{
		AnimeID:       "bleach",
		EpisodeID:     "jkanime:bleach:episode:6",
		Provider:      proveedorPrincipal,
		CurrentTime:   10,
		TotalDuration: 1200,
	})
	if !errors.Is(err, db.ErrCerrado) {
		t.Fatalf("GuardarProgreso tras Cerrar = %v; se esperaba db.ErrCerrado", err)
	}

	n2, emis2 := nuevoNucleoEnDir(t, dir, prov)
	if err := n2.Arrancar(emis2.emitir); err != nil {
		t.Fatalf("Arrancar 2: %v", err)
	}
	t.Cleanup(func() { _ = n2.Cerrar() })

	prog, err := n2.VerProgreso("bleach")
	if err != nil {
		t.Fatalf("VerProgreso 2: %v", err)
	}
	if len(prog) != 1 || prog[0].EpisodeID != "jkanime:bleach:episode:5" {
		t.Fatalf("progreso tras reabrir inesperado: %+v", prog)
	}
	favs, err := n2.ListarFavoritos()
	if err != nil {
		t.Fatalf("ListarFavoritos 2: %v", err)
	}
	if len(favs) != 1 || favs[0].AnimeID != "bleach" {
		t.Fatalf("favoritos tras reabrir inesperados: %+v", favs)
	}
}

// TestNucleoFuentesNuncaSePersistenEnSQLite es la guardia de la Regla General 9:
// llamar a Fuentes nunca escribe filas en http_cache.
func TestNucleoFuentesNuncaSePersistenEnSQLite(t *testing.T) {
	dir := t.TempDir()
	prov := &proveedorFalso{
		nombre: proveedorPrincipal,
		fuentesF: func(ctx context.Context, episodeID string, opts scraper.SourceOpts) ([]models.VideoSource, error) {
			return []models.VideoSource{
				{
					URL:     "https://cdn.example.test/video/master.m3u8?token=SECRET",
					Type:    models.ResourceHLS,
					Server:  "HLS",
					Quality: "1080p",
				},
			}, nil
		},
	}
	n, emis := nuevoNucleoEnDir(t, dir, prov)
	if err := n.Arrancar(emis.emitir); err != nil {
		t.Fatalf("Arrancar: %v", err)
	}

	fuentes, err := n.Fuentes(context.Background(), proveedorPrincipal, "jkanime:bleach:episode:1", false)
	if err != nil {
		t.Fatalf("Fuentes: %v", err)
	}
	if len(fuentes) != 1 {
		t.Fatalf("fuentes = %d; se esperaba 1", len(fuentes))
	}
	if err := n.Cerrar(); err != nil {
		t.Fatalf("Cerrar: %v", err)
	}

	sqlDB, err := sql.Open("sqlite", filepath.Join(dir, db.NombreArchivoDB))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer sqlDB.Close()

	var filas int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM http_cache`).Scan(&filas); err != nil {
		t.Fatalf("contando http_cache: %v", err)
	}
	if filas != 0 {
		t.Fatalf("http_cache tiene %d filas tras Fuentes; Regla General 9 exige 0", filas)
	}
}
