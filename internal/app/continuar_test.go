package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"miapp/internal/db"
	"miapp/internal/models"
)

// nuevoEntornoContinuar monta un entorno con un proveedor falso registrado y
// el núcleo arrancado: el historial, los favoritos y los descartes se abren en
// el t.TempDir() del entorno.
func nuevoEntornoContinuar(t *testing.T) *entorno {
	t.Helper()
	e := nuevoEntorno(t, &proveedorFalso{nombre: proveedorPrincipal})
	if err := e.n.Arrancar(e.emis.emitir); err != nil {
		t.Fatalf("arrancar: %v", err)
	}
	return e
}

// descartarConSello escribe un descarte con un sello CONTROLADO: el filtro de
// T105 compara updated_at con dismissed_at, y los tests necesitan valores
// deterministas (el reloj real no se puede mover desde internal/app).
func descartarConSello(t *testing.T, e *entorno, provider, animeID string, sello int64) {
	t.Helper()
	d := e.n.descartadosAbierto()
	if d == nil {
		t.Fatal("el entorno no tiene almacén de descartados abierto")
	}
	if _, err := d.Descartar(provider, animeID, sello); err != nil {
		t.Fatalf("Descartar(%s, %s, %d): %v", provider, animeID, sello, err)
	}
}

// descartes es una foto del almacén de descartes (claves ordenadas por el
// propio almacén); sirve para comprobar que un borrado parcial NO lo toca.
func descartes(t *testing.T, e *entorno) []db.DescartadoRegistro {
	t.Helper()
	d := e.n.descartadosAbierto()
	if d == nil {
		t.Fatal("el entorno no tiene almacén de descartados abierto")
	}
	return d.Listar()
}

// TestHistorialRecienteFiltraDescartadas cubre C2/C3: qué se oculta, cuándo
// reaparece una serie descartada y los bordes del sello.
func TestHistorialRecienteFiltraDescartadas(t *testing.T) {
	t.Run("sin descartados se comporta como antes", func(t *testing.T) {
		e := nuevoEntornoContinuar(t)
		guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:1", 10, 1000)
		guardarRegistro(t, e, "naruto", proveedorPrincipal+":naruto:episode:1", 10, 2000)

		reciente, err := e.n.HistorialReciente()
		if err != nil {
			t.Fatalf("HistorialReciente: %v", err)
		}
		if len(reciente) != 2 || reciente[0].AnimeID != "naruto" || reciente[1].AnimeID != "bleach" {
			t.Errorf("reciente = %+v; sin descartes se esperaba el orden de LastPerAnime", reciente)
		}
	})

	t.Run("descartada sin progreso nuevo se oculta", func(t *testing.T) {
		e := nuevoEntornoContinuar(t)
		guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:1", 10, 1000)
		descartarConSello(t, e, proveedorPrincipal, "bleach", 2000)

		reciente, err := e.n.HistorialReciente()
		if err != nil {
			t.Fatalf("HistorialReciente: %v", err)
		}
		if reciente == nil {
			t.Error("HistorialReciente devolvió nil; nunca debe ser nil")
		}
		if len(reciente) != 0 {
			t.Errorf("reciente = %+v; la serie descartada no debe aparecer", reciente)
		}
	})

	t.Run("updated_at mayor reaparece", func(t *testing.T) {
		e := nuevoEntornoContinuar(t)
		guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:1", 10, 1000)
		descartarConSello(t, e, proveedorPrincipal, "bleach", 2000)
		guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:2", 10, 2001)

		reciente, err := e.n.HistorialReciente()
		if err != nil {
			t.Fatalf("HistorialReciente: %v", err)
		}
		if len(reciente) != 1 || reciente[0].EpisodeID != proveedorPrincipal+":bleach:episode:2" {
			t.Errorf("reciente = %+v; un progreso con updated_at > dismissed_at resucita la serie", reciente)
		}
	})

	t.Run("mismo segundo no reaparece", func(t *testing.T) {
		e := nuevoEntornoContinuar(t)
		guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:1", 10, 2000)
		descartarConSello(t, e, proveedorPrincipal, "bleach", 2000)

		reciente, err := e.n.HistorialReciente()
		if err != nil {
			t.Fatalf("HistorialReciente: %v", err)
		}
		if len(reciente) != 0 {
			t.Errorf("reciente = %+v; updated_at == dismissed_at NO debe resucitar (comparación estricta)", reciente)
		}
	})

	t.Run("updated_at cero nunca reaparece", func(t *testing.T) {
		e := nuevoEntornoContinuar(t)
		// Un registro anterior a T41 no tiene fecha: SaveProgress ya lo
		// sellaría, así que se escribe el historial a mano antes de abrirlo.
		historialViejo := `[{"anime_id":"bleach","episode_id":"jkanime:bleach:episode:1",` +
			`"current_time":10,"total_duration":100,"is_watched":false,"provider":"jkanime",` +
			`"anime_title":"Bleach","cover_url":"","episode_number":1,"updated_at":0}]`
		if err := os.WriteFile(filepath.Join(e.dirHistorial, "historial.json"), []byte(historialViejo), 0o644); err != nil {
			t.Fatalf("escribir historial viejo: %v", err)
		}
		// Se cierra y se vuelve a abrir para cargar el archivo escrito.
		if err := e.n.Cerrar(); err != nil {
			t.Fatalf("cerrar: %v", err)
		}
		if err := e.n.Arrancar(e.emis.emitir); err != nil {
			t.Fatalf("reabrir: %v", err)
		}
		descartarConSello(t, e, proveedorPrincipal, "bleach", 1000)

		reciente, err := e.n.HistorialReciente()
		if err != nil {
			t.Fatalf("HistorialReciente: %v", err)
		}
		if len(reciente) != 0 {
			t.Errorf("reciente = %+v; updated_at == 0 no debe reaparecer nunca", reciente)
		}
		completo, err := e.n.HistorialCompleto()
		if err != nil {
			t.Fatalf("HistorialCompleto: %v", err)
		}
		if len(completo) != 1 {
			t.Errorf("HistorialCompleto = %+v; el registro viejo sí debe estar en el historial", completo)
		}
	})

	t.Run("re-descarte vuelve a ocultar", func(t *testing.T) {
		e := nuevoEntornoContinuar(t)
		guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:1", 10, 1000)
		descartarConSello(t, e, proveedorPrincipal, "bleach", 2000)

		// Se ve de nuevo (progreso nuevo) y se vuelve a descartar.
		guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:2", 10, 3000)
		if reciente, err := e.n.HistorialReciente(); err != nil || len(reciente) != 1 {
			t.Fatalf("tras ver de nuevo: reciente = %+v, err = %v; debía reaparecer", reciente, err)
		}
		descartarConSello(t, e, proveedorPrincipal, "bleach", 4000)

		reciente, err := e.n.HistorialReciente()
		if err != nil {
			t.Fatalf("HistorialReciente: %v", err)
		}
		if len(reciente) != 0 {
			t.Errorf("reciente = %+v; el segundo descarte debe volver a ocultarla", reciente)
		}
	})
}

// TestHistorialRecienteBordesSinDescartados cubre el almacén nil (C9: se
// comporta como antes de T105, con sentinel en los descartes) y el historial
// cerrado (vacío sin error, como LastPerAnime).
func TestHistorialRecienteBordesSinDescartados(t *testing.T) {
	t.Run("almacén nil", func(t *testing.T) {
		e := nuevoEntornoContinuar(t)
		guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:1", 10, 1000)

		e.n.mu.Lock()
		e.n.descartados = nil
		e.n.mu.Unlock()

		reciente, err := e.n.HistorialReciente()
		if err != nil {
			t.Fatalf("HistorialReciente: %v", err)
		}
		if len(reciente) != 1 {
			t.Errorf("reciente = %+v; sin almacén de descartes todo sigue visible (C9)", reciente)
		}

		claves := []models.ContinuarClave{{Provider: proveedorPrincipal, AnimeID: "bleach"}}
		if _, err := e.n.DescartarContinuarClaves(claves); !errors.Is(err, ErrDescartadosNoDisponible) {
			t.Errorf("DescartarContinuarClaves = %v; se esperaba ErrDescartadosNoDisponible", err)
		}
		if _, err := e.n.RestaurarContinuarClaves(claves); !errors.Is(err, ErrDescartadosNoDisponible) {
			t.Errorf("RestaurarContinuarClaves = %v; se esperaba ErrDescartadosNoDisponible", err)
		}

		// Lista vacía: no hay nada que hacer y no se toca el almacén (aunque
		// sea nil).
		if n, err := e.n.DescartarContinuarClaves(nil); n != 0 || err != nil {
			t.Errorf("DescartarContinuarClaves(nil) = (%d, %v); se esperaba (0, nil)", n, err)
		}
		if n, err := e.n.RestaurarContinuarClaves(nil); n != 0 || err != nil {
			t.Errorf("RestaurarContinuarClaves(nil) = (%d, %v); se esperaba (0, nil)", n, err)
		}
	})

	t.Run("historial cerrado", func(t *testing.T) {
		e := nuevoEntornoContinuar(t)
		guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:1", 10, 1000)
		if err := e.n.Cerrar(); err != nil {
			t.Fatalf("cerrar: %v", err)
		}

		reciente, err := e.n.HistorialReciente()
		if err != nil {
			t.Errorf("HistorialReciente tras cerrar = %v; LastPerAnime no devuelve error", err)
		}
		if reciente == nil {
			t.Error("HistorialReciente tras cerrar devolvió nil; nunca debe ser nil")
		}
		if len(reciente) != 0 {
			t.Errorf("reciente = %+v; cerrado debe quedar vacío", reciente)
		}
	})
}

// TestRetomarYSiguienteEpisodioConSerieDescartada es el test explícito de C4:
// Retomar y SiguienteEpisodio parten del historial, no del almacén de
// descartes, así que una serie descartada sigue funcionando.
func TestRetomarYSiguienteEpisodioConSerieDescartada(t *testing.T) {
	fake := &streamerFalso{
		proveedorFalso: proveedorFalso{nombre: proveedorPrincipal},
		streamF: func(ctx context.Context, id string, onBatch func(models.EpisodeBatch)) (models.AnimeDetail, []models.Episode, error) {
			onBatch(models.EpisodeBatch{AnimeID: id, Batch: 2,
				Episodes: []models.Episode{{ID: "jkanime:bleach:episode:3", Number: 3, Kind: models.KindEpisode}}})
			onBatch(models.EpisodeBatch{AnimeID: id, Batch: 2, Done: true})
			return models.AnimeDetail{ID: id, Status: "Concluido"}, episodiosDe(2), nil
		},
	}
	e := nuevoEntorno(t, fake)
	if err := e.n.Arrancar(e.emis.emitir); err != nil {
		t.Fatalf("arrancar: %v", err)
	}
	// Episodio 2 VISTO (100/100) y la serie descartada después.
	guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:2", 100, 1000)
	descartarConSello(t, e, proveedorPrincipal, "bleach", 2000)

	if reciente, err := e.n.HistorialReciente(); err != nil || len(reciente) != 0 {
		t.Fatalf("reciente = %+v, err = %v; debía estar descartada", reciente, err)
	}

	info, err := e.n.Retomar(context.Background(), proveedorPrincipal, "bleach")
	if err != nil {
		t.Fatalf("Retomar: %v", err)
	}
	if info.Action != models.ResumeActionNext || info.EpisodeID != proveedorPrincipal+":bleach:episode:3" {
		t.Errorf("info = %+v; Retomar debe seguir funcionando con la serie descartada (C4)", info)
	}

	siguiente, err := e.n.SiguienteEpisodio(context.Background(), proveedorPrincipal, "bleach",
		proveedorPrincipal+":bleach:episode:2")
	if err != nil {
		t.Fatalf("SiguienteEpisodio: %v", err)
	}
	if !siguiente.Found || siguiente.EpisodeID != proveedorPrincipal+":bleach:episode:3" {
		t.Errorf("siguiente = %+v; SiguienteEpisodio no depende de los descartes (C4)", siguiente)
	}
}

// TestDescartarContinuarClavesLoteMixtoYDuplicadas: la operación en bloque
// convierte a db.ClaveAnime, deduplica, ignora vacías, cuenta solo las nuevas
// y no valida el proveedor contra el registro.
func TestDescartarContinuarClavesLoteMixtoYDuplicadas(t *testing.T) {
	e := nuevoEntornoContinuar(t)

	nuevas, err := e.n.DescartarContinuarClaves([]models.ContinuarClave{
		{Provider: proveedorPrincipal, AnimeID: "bleach"},
		{Provider: proveedorPrincipal, AnimeID: "bleach"}, // duplicada
		{Provider: proveedorComplemento, AnimeID: "naruto"},
		{Provider: "", AnimeID: "sin-proveedor"},           // vacía: db la ignora
		{Provider: "proveedor-retirado", AnimeID: "serie"}, // no se valida el registro
	})
	if err != nil {
		t.Fatalf("DescartarContinuarClaves: %v", err)
	}
	if nuevas != 3 {
		t.Errorf("nuevas = %d; se esperaban 3 (bleach, naruto y la del proveedor retirado)", nuevas)
	}
	if lista := descartes(t, e); len(lista) != 3 {
		t.Errorf("descartes = %+v; se esperaban 3 entradas (duplicada y vacía fuera)", lista)
	}

	// Volver a descartar lo ya descartado no cuenta como nuevo.
	if nuevas, err := e.n.DescartarContinuarClaves([]models.ContinuarClave{
		{Provider: proveedorPrincipal, AnimeID: "bleach"},
	}); err != nil || nuevas != 0 {
		t.Errorf("re-descarte = (%d, %v); se esperaba (0, nil)", nuevas, err)
	}

	// Lista vacía: (0, nil) sin tocar el almacén.
	if nuevas, err := e.n.DescartarContinuarClaves([]models.ContinuarClave{}); err != nil || nuevas != 0 {
		t.Errorf("lista vacía = (%d, %v); se esperaba (0, nil)", nuevas, err)
	}
}

// TestRestaurarContinuarClavesDeshaceSoloLasIndicadas es el caso del
// «Deshacer» (C6): restaura exactamente las claves pedidas sin tocar el resto.
func TestRestaurarContinuarClavesDeshaceSoloLasIndicadas(t *testing.T) {
	e := nuevoEntornoContinuar(t)
	guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:1", 10, 1000)
	guardarRegistro(t, e, "naruto", proveedorPrincipal+":naruto:episode:1", 10, 2000)

	if nuevas, err := e.n.DescartarContinuarClaves([]models.ContinuarClave{
		{Provider: proveedorPrincipal, AnimeID: "bleach"},
		{Provider: proveedorPrincipal, AnimeID: "naruto"},
	}); err != nil || nuevas != 2 {
		t.Fatalf("descartar = (%d, %v); se esperaba (2, nil)", nuevas, err)
	}
	if reciente, err := e.n.HistorialReciente(); err != nil || len(reciente) != 0 {
		t.Fatalf("reciente = %+v, err = %v; las dos debían estar ocultas", reciente, err)
	}

	quitadas, err := e.n.RestaurarContinuarClaves([]models.ContinuarClave{
		{Provider: proveedorPrincipal, AnimeID: "bleach"},
		{Provider: proveedorPrincipal, AnimeID: "bleach"}, // duplicada
	})
	if err != nil {
		t.Fatalf("RestaurarContinuarClaves: %v", err)
	}
	if quitadas != 1 {
		t.Errorf("quitadas = %d; se esperaba 1 (bleach, la duplicada no cuenta)", quitadas)
	}

	lista := descartes(t, e)
	if len(lista) != 1 || lista[0].AnimeID != "naruto" {
		t.Errorf("descartes = %+v; solo naruto debe seguir descartada", lista)
	}
	reciente, err := e.n.HistorialReciente()
	if err != nil {
		t.Fatalf("HistorialReciente: %v", err)
	}
	if len(reciente) != 1 || reciente[0].AnimeID != "bleach" {
		t.Errorf("reciente = %+v; solo bleach debe volver a Continuar", reciente)
	}

	// Restaurar una clave que no estaba, o una lista vacía, no es error.
	if quitadas, err := e.n.RestaurarContinuarClaves([]models.ContinuarClave{
		{Provider: proveedorPrincipal, AnimeID: "inexistente"},
	}); err != nil || quitadas != 0 {
		t.Errorf("restaurar inexistente = (%d, %v); se esperaba (0, nil)", quitadas, err)
	}
	if quitadas, err := e.n.RestaurarContinuarClaves(nil); err != nil || quitadas != 0 {
		t.Errorf("restaurar nil = (%d, %v); se esperaba (0, nil)", quitadas, err)
	}
}

// TestHistorialCompletoIncluyeDescartadasYFallaCerrado: la vista Historial ve
// todos los episodios (también los de series descartadas) y distingue el
// almacén cerrado con ErrCerrado.
func TestHistorialCompletoIncluyeDescartadasYFallaCerrado(t *testing.T) {
	e := nuevoEntornoContinuar(t)
	guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:1", 10, 1000)
	guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:2", 10, 2000)
	guardarRegistro(t, e, "naruto", proveedorPrincipal+":naruto:episode:1", 10, 3000)
	descartarConSello(t, e, proveedorPrincipal, "bleach", 4000)

	completo, err := e.n.HistorialCompleto()
	if err != nil {
		t.Fatalf("HistorialCompleto: %v", err)
	}
	if len(completo) != 3 {
		t.Errorf("HistorialCompleto = %+v; se esperaban los 3 episodios, incluida la serie descartada", completo)
	}
	// La vista Continuar sí la oculta: el filtro es solo de HistorialReciente.
	if reciente, err := e.n.HistorialReciente(); err != nil || len(reciente) != 1 || reciente[0].AnimeID != "naruto" {
		t.Errorf("reciente = %+v, err = %v; bleach debía seguir descartada", reciente, err)
	}

	if err := e.n.Cerrar(); err != nil {
		t.Fatalf("cerrar: %v", err)
	}
	if _, err := e.n.HistorialCompleto(); !errors.Is(err, db.ErrCerrado) {
		t.Errorf("HistorialCompleto tras cerrar = %v; se esperaba db.ErrCerrado", err)
	}
}

// TestBorrarProgresoEpisodio: borra solo el episodio pedido, valida los tres
// campos antes de tocar db y propaga ErrCerrado.
func TestBorrarProgresoEpisodio(t *testing.T) {
	e := nuevoEntornoContinuar(t)
	guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:1", 10, 1000)
	guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:2", 10, 2000)
	guardarRegistro(t, e, "naruto", proveedorPrincipal+":naruto:episode:1", 10, 3000)

	borrados, err := e.n.BorrarProgresoEpisodio(proveedorPrincipal, "bleach", proveedorPrincipal+":bleach:episode:1")
	if err != nil {
		t.Fatalf("BorrarProgresoEpisodio: %v", err)
	}
	if borrados != 1 {
		t.Errorf("borrados = %d; se esperaba 1", borrados)
	}
	completo, err := e.n.HistorialCompleto()
	if err != nil {
		t.Fatalf("HistorialCompleto: %v", err)
	}
	if len(completo) != 2 {
		t.Fatalf("completo = %+v; solo debía desaparecer el episodio 1 de bleach", completo)
	}
	for _, r := range completo {
		if r.EpisodeID == proveedorPrincipal+":bleach:episode:1" {
			t.Error("el episodio borrado sigue en el historial")
		}
	}

	// Borrar otra vez el mismo episodio: 0 sin error.
	if borrados, err := e.n.BorrarProgresoEpisodio(proveedorPrincipal, "bleach", proveedorPrincipal+":bleach:episode:1"); err != nil || borrados != 0 {
		t.Errorf("borrado repetido = (%d, %v); se esperaba (0, nil)", borrados, err)
	}

	// Los tres campos vacíos se rechazan antes de tocar db.
	casos := []struct {
		nombre                       string
		provider, animeID, episodeID string
	}{
		{"proveedor vacío", "", "bleach", proveedorPrincipal + ":bleach:episode:2"},
		{"anime vacío", proveedorPrincipal, "", proveedorPrincipal + ":bleach:episode:2"},
		{"episodio vacío", proveedorPrincipal, "bleach", ""},
	}
	for _, c := range casos {
		if n, err := e.n.BorrarProgresoEpisodio(c.provider, c.animeID, c.episodeID); err == nil || n != 0 {
			t.Errorf("%s: (%d, %v); se esperaba error sin borrar nada", c.nombre, n, err)
		} else if !strings.Contains(err.Error(), "necesita") {
			t.Errorf("%s: error = %q; debe decir en español qué falta", c.nombre, err)
		}
	}
	if completo, err := e.n.HistorialCompleto(); err != nil || len(completo) != 2 {
		t.Errorf("completo = %+v, err = %v; los argumentos vacíos no deben borrar nada", completo, err)
	}

	if err := e.n.Cerrar(); err != nil {
		t.Fatalf("cerrar: %v", err)
	}
	if _, err := e.n.BorrarProgresoEpisodio(proveedorPrincipal, "bleach", proveedorPrincipal+":bleach:episode:2"); !errors.Is(err, db.ErrCerrado) {
		t.Errorf("tras cerrar = %v; se esperaba db.ErrCerrado", err)
	}
}

// TestBorrarHistorialTodoPurgaDescartados: solo el «borrar todo» purga el
// almacén de descartes (C7 revisado); los borrados parciales no lo tocan.
func TestBorrarHistorialTodoPurgaDescartados(t *testing.T) {
	e := nuevoEntornoContinuar(t)
	guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:1", 10, 1000)
	descartarConSello(t, e, proveedorPrincipal, "bleach", 2000)

	// Borrar la serie NO purga su descarte (así el Deshacer es correcto).
	if borrados, err := e.n.BorrarHistorialAnime(proveedorPrincipal, "bleach"); err != nil || borrados != 1 {
		t.Fatalf("BorrarHistorialAnime = (%d, %v); se esperaba (1, nil)", borrados, err)
	}
	if lista := descartes(t, e); len(lista) != 1 || lista[0].AnimeID != "bleach" {
		t.Errorf("descartes = %+v; borrar la serie no debe tocar los descartes (C7)", lista)
	}

	// Borrar el proveedor tampoco.
	guardarRegistro(t, e, "naruto", proveedorPrincipal+":naruto:episode:1", 10, 3000)
	descartarConSello(t, e, proveedorPrincipal, "naruto", 4000)
	if borrados, err := e.n.BorrarHistorialProveedor(proveedorPrincipal); err != nil || borrados != 1 {
		t.Fatalf("BorrarHistorialProveedor = (%d, %v); se esperaba (1, nil)", borrados, err)
	}
	if lista := descartes(t, e); len(lista) != 2 {
		t.Errorf("descartes = %+v; borrar el proveedor no debe tocar los descartes (C7)", lista)
	}

	// «Borrar todo» sí los purga.
	guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:1", 10, 5000)
	if borrados, err := e.n.BorrarHistorialTodo(); err != nil || borrados != 1 {
		t.Fatalf("BorrarHistorialTodo = (%d, %v); se esperaba (1, nil)", borrados, err)
	}
	if lista := descartes(t, e); len(lista) != 0 {
		t.Errorf("descartes = %+v; «borrar todo» debe vaciarlos (C7 revisado)", lista)
	}
	if reciente, err := e.n.HistorialReciente(); err != nil || len(reciente) != 0 {
		t.Errorf("reciente = %+v, err = %v; el historial debe quedar vacío", reciente, err)
	}

	// Sin descartes, una serie nueva vuelve a Continuar.
	guardarRegistro(t, e, "bleach", proveedorPrincipal+":bleach:episode:1", 10, 6000)
	reciente, err := e.n.HistorialReciente()
	if err != nil {
		t.Fatalf("HistorialReciente: %v", err)
	}
	if len(reciente) != 1 || reciente[0].AnimeID != "bleach" {
		t.Errorf("reciente = %+v; tras purgar los descartes la serie debe verse", reciente)
	}
}
