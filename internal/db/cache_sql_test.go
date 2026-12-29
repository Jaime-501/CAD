package db

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"

	"miapp/internal/models"
)

func TestCacheSQLHomeGuardarLeerYCopiaIndependiente(t *testing.T) {
	d := abrir(t, t.TempDir())
	c := d.Cache()

	sections := []models.HomeSection{
		{
			ID:    "emision",
			Title: "En emisión",
			Items: []models.Anime{
				{ID: "bleach", Title: "Bleach", CoverURL: "http://img/bleach.jpg", Provider: "jkanime"},
				{ID: "naruto", Title: "Naruto", CoverURL: "http://img/naruto.jpg", Provider: "jkanime"},
			},
		},
		{
			ID:    "recientes",
			Title: "Recientes",
			Items: []models.Anime{
				{ID: "onepiece", Title: "One Piece", Provider: "jkanime"},
			},
		},
	}
	if err := c.SetHome("jkanime", sections, 10*time.Minute); err != nil {
		t.Fatalf("SetHome: %v", err)
	}

	got, ok, err := c.GetHome("jkanime")
	if err != nil || !ok {
		t.Fatalf("GetHome = (ok=%v, err=%v); quería hit", ok, err)
	}
	if !reflect.DeepEqual(got, sections) {
		t.Errorf("GetHome = %+v;\nquería %+v", got, sections)
	}

	// Mutar el slice devuelto (incluidos los items anidados) no altera la
	// siguiente lectura: cada GetHome deserializa una copia independiente.
	got[0].Title = "mutado"
	got[0].Items[0].Title = "mutado"
	got[1].Items = append(got[1].Items, models.Anime{ID: "extra"})

	got2, ok, err := c.GetHome("jkanime")
	if err != nil || !ok {
		t.Fatalf("segundo GetHome = (ok=%v, err=%v); quería hit", ok, err)
	}
	if !reflect.DeepEqual(got2, sections) {
		t.Errorf("segundo GetHome = %+v;\nquería la copia original %+v", got2, sections)
	}
}

func TestCacheSQLHomeCaducaConRelojInyectadoYSeAutolimpia(t *testing.T) {
	d := abrir(t, t.TempDir())
	base := time.Unix(1_700_000_000, 0)
	ahora := base
	d.now = func() time.Time { return ahora }

	c := d.Cache()
	if err := c.SetHome("jkanime", []models.HomeSection{{ID: "emision", Title: "Emisión"}}, 10*time.Minute); err != nil {
		t.Fatalf("SetHome: %v", err)
	}
	if _, ok, err := c.GetHome("jkanime"); err != nil || !ok {
		t.Fatalf("GetHome dentro del TTL = (ok=%v, err=%v); quería hit", ok, err)
	}

	// En el borde exacto expires_at (now >= expires_at) ya está caducada.
	ahora = base.Add(10 * time.Minute)
	got, ok, err := c.GetHome("jkanime")
	if err != nil {
		t.Fatalf("GetHome caducada devolvió error: %v", err)
	}
	if ok || got != nil {
		t.Errorf("GetHome caducada = (%+v, ok=%v); quería (nil, false)", got, ok)
	}

	var n int
	if err := d.sqlDB.QueryRow(`SELECT COUNT(*) FROM http_cache WHERE cache_key = ?`, "home:jkanime").Scan(&n); err != nil {
		t.Fatalf("contar http_cache: %v", err)
	}
	if n != 0 {
		t.Errorf("la fila caducada sigue en http_cache (count=%d); quería autolimpieza", n)
	}
}

func TestCacheSQLHomePersisteTrasCerrarYReabrir(t *testing.T) {
	dir := t.TempDir()
	instante := time.Now()

	d1, err := Open(dir)
	if err != nil {
		t.Fatalf("Open inicial: %v", err)
	}
	t.Cleanup(func() { _ = d1.Close() })
	d1.now = func() time.Time { return instante }

	sections := []models.HomeSection{
		{
			ID:    "emision",
			Title: "En emisión",
			Items: []models.Anime{{ID: "bleach", Title: "Bleach", Provider: "jkanime"}},
		},
	}
	if err := d1.Cache().SetHome("animeav1", sections, 10*time.Minute); err != nil {
		t.Fatalf("SetHome: %v", err)
	}
	if err := d1.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	d2, err := Open(dir)
	if err != nil {
		t.Fatalf("Open tras cerrar: %v", err)
	}
	t.Cleanup(func() { _ = d2.Close() })
	// Reloj dentro del TTL de la entrada (instante+10m).
	d2.now = func() time.Time { return instante.Add(5 * time.Minute) }

	got, ok, err := d2.Cache().GetHome("animeav1")
	if err != nil || !ok {
		t.Fatalf("GetHome tras reabrir = (ok=%v, err=%v); quería hit inmediato desde disco", ok, err)
	}
	if !reflect.DeepEqual(got, sections) {
		t.Errorf("GetHome tras reabrir = %+v;\nquería %+v", got, sections)
	}
}

func TestCacheSQLDetailGuardarLeerYDelete(t *testing.T) {
	d := abrir(t, t.TempDir())
	c := d.Cache()

	detail := models.AnimeDetail{
		ID:            "bleach",
		Title:         "Bleach",
		Provider:      "jkanime",
		Type:          "TV",
		Status:        "En emisión",
		Synopsis:      "Un shinigami y una adolescente...",
		Cover:         "http://img/bleach.jpg",
		Genres:        []string{"Acción", "Aventura", "Sobrenatural"},
		TotalEpisodes: 366,
	}
	eps := []models.Episode{
		{ID: "jkanime:bleach:episode:1", Number: 1, Title: "El día en que me convertí en shinigami", Thumbnail: "http://img/1.jpg", Kind: models.KindEpisode},
		{ID: "jkanime:bleach:episode:2", Number: 2, Title: "El precio de la muerte", Thumbnail: "http://img/2.jpg", Kind: models.KindEpisode},
		{ID: "jkanime:bleach:episode:3", Number: 3, Title: "El hermano mayor", Thumbnail: "http://img/3.jpg", Kind: models.KindSpecial},
	}
	if err := c.SetDetail("jkanime", "bleach", detail, eps, 10*time.Minute); err != nil {
		t.Fatalf("SetDetail: %v", err)
	}

	got, ok, err := c.GetDetail("jkanime", "bleach")
	if err != nil || !ok {
		t.Fatalf("GetDetail = (ok=%v, err=%v); quería hit", ok, err)
	}
	if !reflect.DeepEqual(got.Detail, detail) {
		t.Errorf("Detail = %+v;\nquería %+v", got.Detail, detail)
	}
	if !reflect.DeepEqual(got.Episodes, eps) {
		t.Errorf("Episodes = %+v;\nquería %+v", got.Episodes, eps)
	}

	if err := c.DeleteDetail("jkanime", "bleach"); err != nil {
		t.Fatalf("DeleteDetail: %v", err)
	}
	if _, ok, err := c.GetDetail("jkanime", "bleach"); err != nil || ok {
		t.Errorf("GetDetail tras borrar = (ok=%v, err=%v); quería miss sin error", ok, err)
	}
	if err := c.DeleteDetail("jkanime", "bleach"); err != nil {
		t.Errorf("DeleteDetail inexistente devolvió error: %v", err)
	}
}

func TestCacheSQLPruneExpiredLimpiaAlReabrir(t *testing.T) {
	dir := t.TempDir()
	// base queda en el pasado respecto al time.Now() real que usará el Open
	// al reabrir (T103 ejecuta PruneExpired con el reloj real en Open).
	base := time.Now().Add(-time.Hour)

	d1, err := Open(dir)
	if err != nil {
		t.Fatalf("Open inicial: %v", err)
	}
	t.Cleanup(func() { _ = d1.Close() })
	d1.now = func() time.Time { return base }

	homeViejo := []models.HomeSection{{ID: "emision", Title: "Viejo"}}
	detalleViejo := models.AnimeDetail{ID: "naruto", Title: "Naruto", Provider: "animeav1"}
	homeVivo := []models.HomeSection{
		{ID: "recientes", Title: "Vivo", Items: []models.Anime{{ID: "bleach", Title: "Bleach"}}},
	}

	// Con base = ahora-1h y TTL corto de 30 min, ambas caducan en el pasado.
	if err := d1.Cache().SetHome("viejo", homeViejo, 30*time.Minute); err != nil {
		t.Fatalf("SetHome viejo: %v", err)
	}
	if err := d1.Cache().SetDetail("animeav1", "naruto", detalleViejo, nil, 30*time.Minute); err != nil {
		t.Fatalf("SetDetail viejo: %v", err)
	}
	// La viva caduca en base+2h = ahora+1h (futuro).
	if err := d1.Cache().SetHome("vivo", homeVivo, 2*time.Hour); err != nil {
		t.Fatalf("SetHome vivo: %v", err)
	}
	if err := d1.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	d2, err := Open(dir)
	if err != nil {
		t.Fatalf("Open tras cerrar: %v", err)
	}
	t.Cleanup(func() { _ = d2.Close() })

	// Limpieza automática al abrir: solo queda la fila viva.
	var n int
	if err := d2.sqlDB.QueryRow(`SELECT COUNT(*) FROM http_cache`).Scan(&n); err != nil {
		t.Fatalf("contar http_cache: %v", err)
	}
	if n != 1 {
		t.Errorf("http_cache tras reabrir = %d filas; quería 1 (las 2 vencidas purgadas al abrir)", n)
	}
	var clave string
	if err := d2.sqlDB.QueryRow(`SELECT cache_key FROM http_cache`).Scan(&clave); err != nil {
		t.Fatalf("leer cache_key superviviente: %v", err)
	}
	if clave != "home:vivo" {
		t.Errorf("clave superviviente = %q; quería home:vivo", clave)
	}

	if _, ok, err := d2.Cache().GetHome("viejo"); err != nil || ok {
		t.Errorf("GetHome viejo tras reabrir = (ok=%v, err=%v); quería miss sin error", ok, err)
	}
	if _, ok, err := d2.Cache().GetDetail("animeav1", "naruto"); err != nil || ok {
		t.Errorf("GetDetail viejo tras reabrir = (ok=%v, err=%v); quería miss sin error", ok, err)
	}
	got, ok, err := d2.Cache().GetHome("vivo")
	if err != nil || !ok {
		t.Fatalf("GetHome vivo = (ok=%v, err=%v); quería hit", ok, err)
	}
	if !reflect.DeepEqual(got, homeVivo) {
		t.Errorf("home vivo = %+v; quería %+v", got, homeVivo)
	}
}

func TestCacheSQLPayloadCorruptoDegradaAMissYBorraFila(t *testing.T) {
	d := abrir(t, t.TempDir())
	c := d.Cache()
	if err := c.SetHome("jkanime", []models.HomeSection{{ID: "emision"}}, 10*time.Minute); err != nil {
		t.Fatalf("SetHome: %v", err)
	}
	if _, err := d.sqlDB.Exec(
		`UPDATE http_cache SET payload = ? WHERE cache_key = ?`,
		"{esto no es json", "home:jkanime",
	); err != nil {
		t.Fatalf("corromper payload: %v", err)
	}

	got, ok, err := c.GetHome("jkanime")
	if err != nil {
		t.Fatalf("GetHome con payload corrupto devolvió error: %v", err)
	}
	if ok || got != nil {
		t.Errorf("GetHome con payload corrupto = (%+v, ok=%v); quería (nil, false)", got, ok)
	}
	var n int
	if err := d.sqlDB.QueryRow(`SELECT COUNT(*) FROM http_cache WHERE cache_key = ?`, "home:jkanime").Scan(&n); err != nil {
		t.Fatalf("contar http_cache: %v", err)
	}
	if n != 0 {
		t.Errorf("la fila corrupta sigue en http_cache (count=%d); quería borrada", n)
	}
}

func TestCacheSQLOperacionesTrasCloseDevuelvenErrCerrado(t *testing.T) {
	d, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	c := d.Cache()

	if err := c.SetHome("jkanime", []models.HomeSection{{ID: "x"}}, time.Minute); !errors.Is(err, ErrCerrado) {
		t.Errorf("SetHome tras Close = %v; quería ErrCerrado", err)
	}
	if got, ok, err := c.GetHome("jkanime"); !errors.Is(err, ErrCerrado) || ok || got != nil {
		t.Errorf("GetHome tras Close = (%+v, ok=%v, err=%v); quería (nil, false, ErrCerrado)", got, ok, err)
	}
	if err := c.SetDetail("jkanime", "bleach", models.AnimeDetail{}, nil, time.Minute); !errors.Is(err, ErrCerrado) {
		t.Errorf("SetDetail tras Close = %v; quería ErrCerrado", err)
	}
	if got, ok, err := c.GetDetail("jkanime", "bleach"); !errors.Is(err, ErrCerrado) || ok || !reflect.DeepEqual(got, CachedDetail{}) {
		t.Errorf("GetDetail tras Close = (%+v, ok=%v, err=%v); quería (cero, false, ErrCerrado)", got, ok, err)
	}
	if err := c.DeleteDetail("jkanime", "bleach"); !errors.Is(err, ErrCerrado) {
		t.Errorf("DeleteDetail tras Close = %v; quería ErrCerrado", err)
	}
	if n, err := c.PruneExpired(); !errors.Is(err, ErrCerrado) || n != 0 {
		t.Errorf("PruneExpired tras Close = (%d, %v); quería (0, ErrCerrado)", n, err)
	}
}

func TestCacheSQLConcurrenciaLecturaEscritura(t *testing.T) {
	d := abrir(t, t.TempDir())
	base := time.Now()
	d.now = func() time.Time { return base }
	c := d.Cache()

	const goroutines = 8
	const iteraciones = 40
	errs := make(chan error, goroutines*iteraciones*2)
	var wg sync.WaitGroup

	for g := 0; g < goroutines; g++ {
		g := g
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iteraciones; i++ {
				home := []models.HomeSection{{
					ID:    "emision",
					Title: fmt.Sprintf("g%d-i%d", g, i),
					Items: []models.Anime{{ID: "bleach", Title: "Bleach", Provider: "jkanime"}},
				}}
				detalle := models.AnimeDetail{
					ID: "bleach", Title: "Bleach", Provider: "jkanime",
					Genres: []string{"Acción"},
				}
				eps := []models.Episode{{ID: "jkanime:bleach:episode:1", Number: 1, Kind: models.KindEpisode}}
				switch (g + i) % 5 {
				case 0:
					if err := c.SetHome("jkanime", home, time.Minute); err != nil {
						errs <- fmt.Errorf("SetHome: %w", err)
					}
				case 1:
					if _, _, err := c.GetHome("jkanime"); err != nil {
						errs <- fmt.Errorf("GetHome: %w", err)
					}
				case 2:
					if err := c.SetDetail("jkanime", "bleach", detalle, eps, time.Minute); err != nil {
						errs <- fmt.Errorf("SetDetail: %w", err)
					}
				case 3:
					if _, _, err := c.GetDetail("jkanime", "bleach"); err != nil {
						errs <- fmt.Errorf("GetDetail: %w", err)
					}
				case 4:
					if _, err := c.PruneExpired(); err != nil {
						errs <- fmt.Errorf("PruneExpired: %w", err)
					}
				}
				if i%7 == 0 {
					if err := c.DeleteDetail("jkanime", "bleach"); err != nil {
						errs <- fmt.Errorf("DeleteDetail: %w", err)
					}
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("operación concurrente falló: %v", err)
	}
}
