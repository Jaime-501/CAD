package db

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"miapp/internal/models"
)

// escribirLegado guarda datos tal cual en dir/nombre y devuelve su ruta.
func escribirLegado(t *testing.T, dir, nombre string, datos []byte) string {
	t.Helper()
	ruta := filepath.Join(dir, nombre)
	if err := os.WriteFile(ruta, datos, 0o644); err != nil {
		t.Fatalf("escribir %s: %v", nombre, err)
	}
	return ruta
}

// jsonLegado serializa un valor a JSON compacto para sembrar un archivo legado.
func jsonLegado(t *testing.T, v any) []byte {
	t.Helper()
	datos, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	return datos
}

// valorMeta devuelve el valor de app_meta[key] y si existe.
func valorMeta(t *testing.T, sqlDB *sql.DB, key string) (string, bool) {
	t.Helper()
	var valor string
	err := sqlDB.QueryRow(`SELECT value FROM app_meta WHERE key = ?`, key).Scan(&valor)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false
	}
	if err != nil {
		t.Fatalf("leer app_meta[%q]: %v", key, err)
	}
	return valor, true
}

// contarTabla cuenta las filas de una tabla de las cuatro de esquema fijo.
func contarTabla(t *testing.T, sqlDB *sql.DB, tabla string) int {
	t.Helper()
	var n int
	var err error
	switch tabla {
	case "watch_progress":
		err = sqlDB.QueryRow(`SELECT COUNT(*) FROM watch_progress`).Scan(&n)
	case "favorites":
		err = sqlDB.QueryRow(`SELECT COUNT(*) FROM favorites`).Scan(&n)
	default:
		t.Fatalf("tabla no soportada en contarTabla: %q", tabla)
	}
	if err != nil {
		t.Fatalf("COUNT %s: %v", tabla, err)
	}
	return n
}

// respaldosEn lista los nombres de archivo terminados en sufijoRespaldo.
func respaldosEn(t *testing.T, dir string) []string {
	t.Helper()
	entradas, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir(%q): %v", dir, err)
	}
	var salida []string
	for _, e := range entradas {
		if strings.HasSuffix(e.Name(), sufijoRespaldo) {
			salida = append(salida, e.Name())
		}
	}
	return salida
}

func TestMigracionArranqueLimpioSinJSONMarcaBanderaSinBak(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nuevo")
	d := abrir(t, dir)

	valor, existe := valorMeta(t, d.sqlDB, claveMetaMigracionJSON)
	if !existe || valor != "true" {
		t.Errorf("app_meta[%s] = %q (existe=%v); quería \"true\"", claveMetaMigracionJSON, valor, existe)
	}
	if respaldos := respaldosEn(t, dir); len(respaldos) != 0 {
		t.Errorf("respaldos = %v; quería ninguno en arranque limpio", respaldos)
	}
	if n := contarTabla(t, d.sqlDB, "watch_progress"); n != 0 {
		t.Errorf("watch_progress = %d; quería 0", n)
	}
	if n := contarTabla(t, d.sqlDB, "favorites"); n != 0 {
		t.Errorf("favorites = %d; quería 0", n)
	}
}

func TestMigracionImportaHistorialYFavoritosYCreaBak(t *testing.T) {
	dir := t.TempDir()

	progresos := []models.WatchProgress{
		{
			AnimeID: "bleach", EpisodeID: "jkanime:bleach:episode:1", Provider: "jkanime",
			CurrentTime: 45, TotalDuration: 100, IsWatched: false,
			AnimeTitle: "Bleach", CoverURL: "http://img/bleach.jpg",
			EpisodeNumber: 1, UpdatedAt: 1700000000,
		},
		{
			AnimeID: "bleach", EpisodeID: "jkanime:bleach:episode:2", Provider: "jkanime",
			CurrentTime: 95, TotalDuration: 100, IsWatched: false,
			AnimeTitle: "Bleach", CoverURL: "http://img/bleach.jpg",
			EpisodeNumber: 2, UpdatedAt: 1700000100,
		},
		// Legado v1.0/v1.1: sin provider y sin updated_at (deben conservarse).
		{
			AnimeID: "naruto", EpisodeID: "animeav1:naruto:episode:1", Provider: "",
			CurrentTime: 10, TotalDuration: 100, IsWatched: true,
			AnimeTitle: "Naruto", CoverURL: "http://img/naruto.jpg",
			EpisodeNumber: 1, UpdatedAt: 0,
		},
	}
	favoritos := []models.Favorite{
		{Provider: "jkanime", AnimeID: "bleach", Title: "Bleach", CoverURL: "http://img/bleach.jpg", AddedAt: 1700000200},
		{Provider: "animeav1", AnimeID: "naruto", Title: "Naruto", CoverURL: "http://img/naruto.jpg", AddedAt: 1700000300},
	}

	origHist := jsonLegado(t, progresos)
	origFav := jsonLegado(t, favoritos)
	rutaHist := escribirLegado(t, dir, nombreHistorialLegado, origHist)
	rutaFav := escribirLegado(t, dir, nombreFavoritosLegado, origFav)

	d := abrir(t, dir)

	// Todos los campos y el orden exacto del slice JSON en GetProgress.
	gotProgresos, err := d.GetProgress("")
	if err != nil {
		t.Fatalf("GetProgress(\"\"): %v", err)
	}
	wantProgresos := []models.WatchProgress{
		{
			AnimeID: "bleach", EpisodeID: "jkanime:bleach:episode:1", Provider: "jkanime",
			CurrentTime: 45, TotalDuration: 100, IsWatched: false,
			AnimeTitle: "Bleach", CoverURL: "http://img/bleach.jpg",
			EpisodeNumber: 1, UpdatedAt: 1700000000,
		},
		{
			AnimeID: "bleach", EpisodeID: "jkanime:bleach:episode:2", Provider: "jkanime",
			CurrentTime: 95, TotalDuration: 100, IsWatched: true,
			AnimeTitle: "Bleach", CoverURL: "http://img/bleach.jpg",
			EpisodeNumber: 2, UpdatedAt: 1700000100,
		},
		{
			AnimeID: "naruto", EpisodeID: "animeav1:naruto:episode:1", Provider: "",
			CurrentTime: 10, TotalDuration: 100, IsWatched: false,
			AnimeTitle: "Naruto", CoverURL: "http://img/naruto.jpg",
			EpisodeNumber: 1, UpdatedAt: 0,
		},
	}
	if !reflect.DeepEqual(gotProgresos, wantProgresos) {
		t.Errorf("GetProgress = %+v;\nquería %+v", gotProgresos, wantProgresos)
	}
	if n := contarTabla(t, d.sqlDB, "watch_progress"); n != 3 {
		t.Errorf("watch_progress = %d; quería 3", n)
	}

	// Orden de LastPerAnime: bleach (con fecha) primero y naruto (updated_at 0) al final.
	ultimos := d.LastPerAnime()
	if len(ultimos) != 2 {
		t.Fatalf("LastPerAnime = %+v; quería 2 entradas", ultimos)
	}
	if ultimos[0].AnimeID != "bleach" || ultimos[0].EpisodeID != "jkanime:bleach:episode:2" {
		t.Errorf("LastPerAnime[0] = %+v; quería el episodio 2 de bleach", ultimos[0])
	}
	if ultimos[1].AnimeID != "naruto" || ultimos[1].Provider != "" || ultimos[1].ProviderName() != "animeav1" {
		t.Errorf("LastPerAnime[1] = %+v; quería el legado de naruto al final", ultimos[1])
	}

	// Favoritos: todos los campos y orden AddedAt DESC.
	gotFavoritos := d.Favorites().List()
	wantFavoritos := []models.Favorite{
		{Provider: "animeav1", AnimeID: "naruto", Title: "Naruto", CoverURL: "http://img/naruto.jpg", AddedAt: 1700000300},
		{Provider: "jkanime", AnimeID: "bleach", Title: "Bleach", CoverURL: "http://img/bleach.jpg", AddedAt: 1700000200},
	}
	if !reflect.DeepEqual(gotFavoritos, wantFavoritos) {
		t.Errorf("List = %+v;\nquería %+v", gotFavoritos, wantFavoritos)
	}
	if n := contarTabla(t, d.sqlDB, "favorites"); n != 2 {
		t.Errorf("favorites = %d; quería 2", n)
	}

	valor, existe := valorMeta(t, d.sqlDB, claveMetaMigracionJSON)
	if !existe || valor != "true" {
		t.Errorf("app_meta[%s] = %q (existe=%v); quería \"true\"", claveMetaMigracionJSON, valor, existe)
	}

	// Los originales ya no existen con su nombre y los .bak conservan los bytes exactos.
	if _, err := os.Stat(rutaHist); !os.IsNotExist(err) {
		t.Errorf("%s sigue existiendo tras migrar (err=%v)", nombreHistorialLegado, err)
	}
	if _, err := os.Stat(rutaFav); !os.IsNotExist(err) {
		t.Errorf("%s sigue existiendo tras migrar (err=%v)", nombreFavoritosLegado, err)
	}
	bakHist, err := os.ReadFile(rutaHist + sufijoRespaldo)
	if err != nil {
		t.Fatalf("leer %s%s: %v", nombreHistorialLegado, sufijoRespaldo, err)
	}
	if !bytes.Equal(bakHist, origHist) {
		t.Error("historial.json.bak no conserva los bytes originales")
	}
	bakFav, err := os.ReadFile(rutaFav + sufijoRespaldo)
	if err != nil {
		t.Fatalf("leer %s%s: %v", nombreFavoritosLegado, sufijoRespaldo, err)
	}
	if !bytes.Equal(bakFav, origFav) {
		t.Error("favoritos.json.bak no conserva los bytes originales")
	}
}

func TestMigracionSoloHistorialSinFavoritos(t *testing.T) {
	dir := t.TempDir()
	progresos := []models.WatchProgress{
		{
			AnimeID: "bleach", EpisodeID: "jkanime:bleach:episode:1", Provider: "jkanime",
			CurrentTime: 95, TotalDuration: 100, AnimeTitle: "Bleach",
			EpisodeNumber: 1, UpdatedAt: 1700000000,
		},
	}
	origHist := jsonLegado(t, progresos)
	rutaHist := escribirLegado(t, dir, nombreHistorialLegado, origHist)

	d := abrir(t, dir)

	got, err := d.GetProgress("")
	if err != nil || len(got) != 1 || got[0].EpisodeID != "jkanime:bleach:episode:1" || !got[0].IsWatched {
		t.Errorf("GetProgress = %+v (err=%v); quería el episodio importado y visto", got, err)
	}
	if n := contarTabla(t, d.sqlDB, "favorites"); n != 0 {
		t.Errorf("favorites = %d; quería 0", n)
	}
	if _, err := os.Stat(rutaHist + sufijoRespaldo); err != nil {
		t.Errorf("falta historial.json.bak: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, nombreFavoritosLegado+sufijoRespaldo)); !os.IsNotExist(err) {
		t.Errorf("no debía existir favoritos.json.bak (err=%v)", err)
	}
	if _, err := os.Stat(rutaHist); !os.IsNotExist(err) {
		t.Errorf("historial.json sigue existiendo tras migrar (err=%v)", err)
	}
	valor, existe := valorMeta(t, d.sqlDB, claveMetaMigracionJSON)
	if !existe || valor != "true" {
		t.Errorf("app_meta[%s] = %q (existe=%v); quería \"true\"", claveMetaMigracionJSON, valor, existe)
	}
}

func TestMigracionSoloFavoritosSinHistorial(t *testing.T) {
	dir := t.TempDir()
	favoritos := []models.Favorite{
		{Provider: "jkanime", AnimeID: "bleach", Title: "Bleach", CoverURL: "http://img/bleach.jpg", AddedAt: 1700000200},
	}
	origFav := jsonLegado(t, favoritos)
	rutaFav := escribirLegado(t, dir, nombreFavoritosLegado, origFav)

	d := abrir(t, dir)

	got := d.Favorites().List()
	if len(got) != 1 || got[0].AnimeID != "bleach" || got[0].Title != "Bleach" || got[0].AddedAt != 1700000200 {
		t.Errorf("List = %+v; quería el favorito importado", got)
	}
	if n := contarTabla(t, d.sqlDB, "watch_progress"); n != 0 {
		t.Errorf("watch_progress = %d; quería 0", n)
	}
	if _, err := os.Stat(rutaFav + sufijoRespaldo); err != nil {
		t.Errorf("falta favoritos.json.bak: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, nombreHistorialLegado+sufijoRespaldo)); !os.IsNotExist(err) {
		t.Errorf("no debía existir historial.json.bak (err=%v)", err)
	}
	if _, err := os.Stat(rutaFav); !os.IsNotExist(err) {
		t.Errorf("favoritos.json sigue existiendo tras migrar (err=%v)", err)
	}
}

func TestMigracionNoSeRepiteSiBanderaActiva(t *testing.T) {
	dir := t.TempDir()
	original := []models.WatchProgress{
		{
			AnimeID: "bleach", EpisodeID: "jkanime:bleach:episode:1", Provider: "jkanime",
			CurrentTime: 30, TotalDuration: 100, AnimeTitle: "Bleach",
			EpisodeNumber: 1, UpdatedAt: 1700000000,
		},
	}
	origHist := jsonLegado(t, original)
	rutaHist := escribirLegado(t, dir, nombreHistorialLegado, origHist)

	d1, err := Open(dir)
	if err != nil {
		t.Fatalf("Open inicial: %v", err)
	}
	if err := d1.Close(); err != nil {
		t.Fatalf("Close inicial: %v", err)
	}
	bakHist := rutaHist + sufijoRespaldo
	bakAntes, err := os.ReadFile(bakHist)
	if err != nil {
		t.Fatalf("leer .bak inicial: %v", err)
	}

	nuevo := []models.WatchProgress{
		{
			AnimeID: "naruto", EpisodeID: "jkanime:naruto:episode:1", Provider: "jkanime",
			CurrentTime: 80, TotalDuration: 100, AnimeTitle: "Naruto",
			EpisodeNumber: 1, UpdatedAt: 1700000500,
		},
	}
	nuevoBytes := jsonLegado(t, nuevo)
	if err := os.WriteFile(rutaHist, nuevoBytes, 0o644); err != nil {
		t.Fatalf("escribir historial artificial: %v", err)
	}

	d2, err := Open(dir)
	if err != nil {
		t.Fatalf("Open con bandera activa: %v", err)
	}
	t.Cleanup(func() { _ = d2.Close() })

	got, err := d2.GetProgress("")
	if err != nil {
		t.Fatalf("GetProgress: %v", err)
	}
	if len(got) != 1 || got[0].AnimeID != "bleach" {
		t.Errorf("GetProgress = %+v; no debía reimportarse el historial nuevo", got)
	}
	bakDespues, err := os.ReadFile(bakHist)
	if err != nil {
		t.Fatalf("leer .bak tras reabrir: %v", err)
	}
	if !bytes.Equal(bakDespues, bakAntes) {
		t.Error("el .bak anterior fue pisado al reabrir con la bandera activa")
	}
	conservado, err := os.ReadFile(rutaHist)
	if err != nil {
		t.Fatalf("el historial.json artificial no debía tocarse: %v", err)
	}
	if !bytes.Equal(conservado, nuevoBytes) {
		t.Error("el historial.json artificial cambió al reabrir con la bandera activa")
	}
	if _, err := os.Stat(rutaHist + sufijoRespaldo); err != nil {
		t.Errorf("el .bak original desapareció: %v", err)
	}
}

func TestMigracionRollbackAnteFalloSQLNoRenombraJSON(t *testing.T) {
	dir := t.TempDir()
	progresos := []models.WatchProgress{
		{
			AnimeID: "bleach", EpisodeID: "jkanime:bleach:episode:1", Provider: "jkanime",
			CurrentTime: 30, TotalDuration: 100, AnimeTitle: "Bleach",
			EpisodeNumber: 1, UpdatedAt: 1700000000,
		},
	}
	favoritos := []models.Favorite{
		{Provider: "jkanime", AnimeID: "bleach", Title: "Bleach", CoverURL: "http://img/bleach.jpg", AddedAt: 1700000200},
	}
	origHist := jsonLegado(t, progresos)
	origFav := jsonLegado(t, favoritos)
	rutaHist := escribirLegado(t, dir, nombreHistorialLegado, origHist)
	rutaFav := escribirLegado(t, dir, nombreFavoritosLegado, origFav)

	sqlDB, err := abrirSQLite(dir)
	if err != nil {
		t.Fatalf("abrirSQLite: %v", err)
	}
	t.Cleanup(func() { _ = cerrarSQLite(sqlDB) })

	if _, err := sqlDB.Exec(`
		CREATE TRIGGER fallo_importacion BEFORE INSERT ON watch_progress
		BEGIN
			SELECT RAISE(ABORT, 'fallo de prueba');
		END;`); err != nil {
		t.Fatalf("crear trigger de prueba: %v", err)
	}

	if err := importarJSONLegado(sqlDB, dir, time.Unix(1700000000, 0)); err == nil {
		t.Fatal("importarJSONLegado devolvió nil con el trigger de fallo activo")
	}

	if n := contarTabla(t, sqlDB, "watch_progress"); n != 0 {
		t.Errorf("watch_progress = %d tras rollback; quería 0", n)
	}
	if n := contarTabla(t, sqlDB, "favorites"); n != 0 {
		t.Errorf("favorites = %d tras rollback; quería 0", n)
	}
	if _, existe := valorMeta(t, sqlDB, claveMetaMigracionJSON); existe {
		t.Error("app_meta no debía tener json_migrated_v1 tras el rollback")
	}
	histActual, err := os.ReadFile(rutaHist)
	if err != nil || !bytes.Equal(histActual, origHist) {
		t.Errorf("historial.json no quedó intacto (err=%v)", err)
	}
	favActual, err := os.ReadFile(rutaFav)
	if err != nil || !bytes.Equal(favActual, origFav) {
		t.Errorf("favoritos.json no quedó intacto (err=%v)", err)
	}
	if _, err := os.Stat(rutaHist + sufijoRespaldo); !os.IsNotExist(err) {
		t.Errorf("no debía crearse historial.json.bak tras rollback (err=%v)", err)
	}
	if _, err := os.Stat(rutaFav + sufijoRespaldo); !os.IsNotExist(err) {
		t.Errorf("no debía crearse favoritos.json.bak tras rollback (err=%v)", err)
	}
}

func TestMigracionToleranciaUnJSONCorruptoYOtroValido(t *testing.T) {
	dir := t.TempDir()
	basura := []byte("esto no es JSON {{{ basura \x00\x01")
	favoritos := []models.Favorite{
		{Provider: "jkanime", AnimeID: "bleach", Title: "Bleach", CoverURL: "http://img/bleach.jpg", AddedAt: 1700000200},
	}
	origFav := jsonLegado(t, favoritos)
	rutaHist := escribirLegado(t, dir, nombreHistorialLegado, basura)
	rutaFav := escribirLegado(t, dir, nombreFavoritosLegado, origFav)

	d := abrir(t, dir)

	if n := contarTabla(t, d.sqlDB, "watch_progress"); n != 0 {
		t.Errorf("watch_progress = %d; quería 0 (historial corrupto)", n)
	}
	got := d.Favorites().List()
	if len(got) != 1 || got[0].AnimeID != "bleach" {
		t.Errorf("List = %+v; quería el favorito válido importado", got)
	}
	bakHist, err := os.ReadFile(rutaHist + sufijoRespaldo)
	if err != nil {
		t.Fatalf("leer historial.json.bak: %v", err)
	}
	if !bytes.Equal(bakHist, basura) {
		t.Error("historial.json.bak no conserva la basura original byte a byte")
	}
	bakFav, err := os.ReadFile(rutaFav + sufijoRespaldo)
	if err != nil {
		t.Fatalf("leer favoritos.json.bak: %v", err)
	}
	if !bytes.Equal(bakFav, origFav) {
		t.Error("favoritos.json.bak no conserva los bytes originales")
	}
	if _, err := os.Stat(rutaHist); !os.IsNotExist(err) {
		t.Errorf("historial.json corrupto sigue con su nombre original (err=%v)", err)
	}
	if _, err := os.Stat(rutaFav); !os.IsNotExist(err) {
		t.Errorf("favoritos.json sigue con su nombre original (err=%v)", err)
	}
	valor, existe := valorMeta(t, d.sqlDB, claveMetaMigracionJSON)
	if !existe || valor != "true" {
		t.Errorf("app_meta[%s] = %q (existe=%v); quería \"true\"", claveMetaMigracionJSON, valor, existe)
	}
}

func TestMigracionJSONDuplicadosEInvalidosEditadosAMano(t *testing.T) {
	dir := t.TempDir()
	progresos := []models.WatchProgress{
		// Inválidos: se ignoran sin tumbar la importación.
		{AnimeID: "", EpisodeID: "jkanime:x:episode:1", Provider: "jkanime", UpdatedAt: 1},
		{AnimeID: "bleach", EpisodeID: "", Provider: "jkanime", UpdatedAt: 2},
		// Clave repetida: el primero fija la posición; el último gana los valores.
		{
			AnimeID: "bleach", EpisodeID: "jkanime:bleach:episode:1", Provider: "jkanime",
			CurrentTime: 10, TotalDuration: 100, AnimeTitle: "Viejo",
			EpisodeNumber: 1, UpdatedAt: 100,
		},
		{
			AnimeID: "bleach", EpisodeID: "jkanime:bleach:episode:2", Provider: "jkanime",
			CurrentTime: 50, TotalDuration: 100, AnimeTitle: "Bleach",
			EpisodeNumber: 2, UpdatedAt: 200,
		},
		{
			AnimeID: "bleach", EpisodeID: "jkanime:bleach:episode:1", Provider: "jkanime",
			CurrentTime: 95, TotalDuration: 100, AnimeTitle: "Nuevo",
			EpisodeNumber: 1, UpdatedAt: 300,
		},
	}
	favoritos := []models.Favorite{
		{Provider: "", AnimeID: "x", Title: "Inválido", AddedAt: 1},
		{Provider: "jkanime", AnimeID: "", Title: "Inválido", AddedAt: 2},
		{Provider: "jkanime", AnimeID: "bleach", Title: "Viejo", CoverURL: "u1", AddedAt: 100},
		{Provider: "animeav1", AnimeID: "naruto", Title: "Naruto", CoverURL: "u2", AddedAt: 200},
		{Provider: "jkanime", AnimeID: "bleach", Title: "Nuevo", CoverURL: "u3", AddedAt: 300},
	}
	escribirLegado(t, dir, nombreHistorialLegado, jsonLegado(t, progresos))
	escribirLegado(t, dir, nombreFavoritosLegado, jsonLegado(t, favoritos))

	d := abrir(t, dir)

	got, err := d.GetProgress("bleach")
	if err != nil {
		t.Fatalf("GetProgress: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("GetProgress = %+v; quería 2 registros", got)
	}
	if got[0].EpisodeID != "jkanime:bleach:episode:1" || got[1].EpisodeID != "jkanime:bleach:episode:2" {
		t.Errorf("orden = %+v; quería el del primer insertado", got)
	}
	if got[0].AnimeTitle != "Nuevo" || got[0].CurrentTime != 95 || !got[0].IsWatched || got[0].UpdatedAt != 300 {
		t.Errorf("episodio 1 = %+v; quería el upsert final con su posición original", got[0])
	}
	if n := contarTabla(t, d.sqlDB, "watch_progress"); n != 2 {
		t.Errorf("watch_progress = %d; quería 2 (inválidos descartados)", n)
	}

	lista := d.Favorites().List()
	if len(lista) != 2 {
		t.Fatalf("List = %+v; quería 2 favoritos", lista)
	}
	if lista[0].Provider != "jkanime" || lista[0].AnimeID != "bleach" ||
		lista[0].Title != "Nuevo" || lista[0].CoverURL != "u3" || lista[0].AddedAt != 300 {
		t.Errorf("List[0] = %+v; quería el upsert final de bleach", lista[0])
	}
	if lista[1].Provider != "animeav1" || lista[1].AnimeID != "naruto" {
		t.Errorf("List[1] = %+v; quería naruto", lista[1])
	}
	if n := contarTabla(t, d.sqlDB, "favorites"); n != 2 {
		t.Errorf("favorites = %d; quería 2 (inválidos descartados)", n)
	}
}
