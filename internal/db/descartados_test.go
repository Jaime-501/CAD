package db

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// Ayudas.
// ---------------------------------------------------------------------------

// abrirDescartados monta un almacén de descartados en dir (no tiene Close: no
// hay nada que cerrar).
func abrirDescartados(t *testing.T, dir string) *Descartados {
	t.Helper()
	d, err := OpenDescartados(dir)
	if err != nil {
		t.Fatalf("OpenDescartados(%q): %v", dir, err)
	}
	return d
}

// clavesDeListar devuelve las claves de Listar en su orden, para comparar.
func clavesDeListar(lista []DescartadoRegistro) []string {
	salida := make([]string, len(lista))
	for i, r := range lista {
		salida[i] = claveDescartado(r.Provider, r.AnimeID)
	}
	return salida
}

// ---------------------------------------------------------------------------
// Open.
// ---------------------------------------------------------------------------

func TestOpenDescartadosDirectorioVacio(t *testing.T) {
	if _, err := OpenDescartados(""); !errors.Is(err, ErrDirectorioVacio) {
		t.Errorf(`OpenDescartados("") = %v; quería ErrDirectorioVacio (P3: este paquete no decide rutas)`, err)
	}

	t.Run("crea el directorio si falta", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "anidado", "miapp")
		d := abrirDescartados(t, dir)
		if _, err := os.Stat(dir); err != nil {
			t.Errorf("el directorio no se creó (MkdirAll): %v", err)
		}
		if lista := d.Listar(); lista == nil || len(lista) != 0 {
			t.Errorf("Listar = %#v; quería lista vacía no nil", lista)
		}
	})
}

func TestDescartadosInicialVacio(t *testing.T) {
	dir := t.TempDir()
	d := abrirDescartados(t, dir)

	lista := d.Listar()
	if lista == nil {
		t.Fatal("Listar sin descartes no debe devolver nil")
	}
	if len(lista) != 0 {
		t.Errorf("Listar = %+v; quería vacío", lista)
	}
	if at, ok := d.DescartadoEn("jkanime", "bleach"); ok || at != 0 {
		t.Errorf("DescartadoEn sobre vacío = (%d, %v); quería (0, false)", at, ok)
	}

	// Nada se escribe hasta que alguien descarta (mismo criterio que Open del
	// historial y OpenFavorites).
	entradas, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entradas) != 0 {
		t.Errorf("entradas = %v; OpenDescartados no debe crear nada", entradas)
	}
}

// ---------------------------------------------------------------------------
// Descartar.
// ---------------------------------------------------------------------------

func TestDescartarNuevaYRepetidaActualizaSello(t *testing.T) {
	dir := t.TempDir()
	d := abrirDescartados(t, dir)

	nueva, err := d.Descartar("jkanime", "bleach", 100)
	if err != nil {
		t.Fatalf("1ª Descartar: %v", err)
	}
	if !nueva {
		t.Error("Descartar de una clave nueva debe devolver true")
	}
	if at, ok := d.DescartadoEn("jkanime", "bleach"); !ok || at != 100 {
		t.Errorf("DescartadoEn = (%d, %v); quería (100, true)", at, ok)
	}

	// Misma clave con un sello nuevo: NO es nueva, pero actualiza el sello.
	nueva, err = d.Descartar("jkanime", "bleach", 200)
	if err != nil {
		t.Fatalf("2ª Descartar: %v", err)
	}
	if nueva {
		t.Error("Descartar sobre una clave existente debe devolver false")
	}
	if at, ok := d.DescartadoEn("jkanime", "bleach"); !ok || at != 200 {
		t.Errorf("DescartadoEn = (%d, %v); el re-descarte debía dejar el sello nuevo (200)", at, ok)
	}
	lista := d.Listar()
	if len(lista) != 1 {
		t.Fatalf("Listar = %+v; el re-descarte no debe duplicar", lista)
	}
	if lista[0].DismissedAt != 200 {
		t.Errorf("DismissedAt = %d; quería el sello nuevo", lista[0].DismissedAt)
	}

	// Persiste: el archivo existe, es JSON válido, indentado y con la entrada.
	datos, err := os.ReadFile(filepath.Join(dir, nombreDescartados))
	if err != nil {
		t.Fatalf("ReadFile(continuar_descartados.json): %v", err)
	}
	if !bytes.Contains(datos, []byte("\n    \"provider\"")) {
		t.Errorf("el JSON debe ir indentado: %s", datos)
	}
	var enDisco []DescartadoRegistro
	if err := json.Unmarshal(datos, &enDisco); err != nil {
		t.Fatalf("continuar_descartados.json no es JSON válido: %v (%s)", err, datos)
	}
	if len(enDisco) != 1 || enDisco[0].Provider != "jkanime" ||
		enDisco[0].AnimeID != "bleach" || enDisco[0].DismissedAt != 200 {
		t.Errorf("en disco = %+v; quería el descarte con el sello nuevo", enDisco)
	}
	sinTemporales(t, dir)
}

func TestDescartarSellaConRelojCuandoEsCero(t *testing.T) {
	d := abrirDescartados(t, t.TempDir())
	fija := time.Unix(1_700_000_000, 0)
	d.now = func() time.Time { return fija }

	if _, err := d.Descartar("jkanime", "bleach", 0); err != nil {
		t.Fatalf("Descartar: %v", err)
	}
	if at, ok := d.DescartadoEn("jkanime", "bleach"); !ok || at != fija.Unix() {
		t.Errorf("DescartadoEn = (%d, %v); con sello 0 debía sellarse con el reloj (%d)", at, ok, fija.Unix())
	}
}

func TestDescartarNoReescribeSiElSelloNoCambia(t *testing.T) {
	dir := t.TempDir()
	d := abrirDescartados(t, dir)
	if _, err := d.Descartar("jkanime", "bleach", 100); err != nil {
		t.Fatalf("1ª Descartar: %v", err)
	}
	ruta := filepath.Join(dir, nombreDescartados)
	antes, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	escriturasAntes := d.escrituras

	nueva, err := d.Descartar("jkanime", "bleach", 100)
	if err != nil {
		t.Fatalf("2ª Descartar: %v", err)
	}
	if nueva {
		t.Error("la clave ya existía: false")
	}
	if d.escrituras != escriturasAntes {
		t.Errorf("escrituras = %d; con el mismo sello no debe reescribirse (antes %d)", d.escrituras, escriturasAntes)
	}
	despues, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("ReadFile tras el descarte repetido: %v", err)
	}
	if !bytes.Equal(antes, despues) {
		t.Error("el archivo cambió con el mismo sello: no debe reescribirse")
	}
}

func TestDescartarValidaVacios(t *testing.T) {
	dir := t.TempDir()
	d := abrirDescartados(t, dir)

	casos := []struct {
		nombre            string
		provider, animeID string
	}{
		{"sin provider", "", "bleach"},
		{"sin anime_id", "jkanime", ""},
		{"sin ninguno", "", ""},
	}
	for _, c := range casos {
		if _, err := d.Descartar(c.provider, c.animeID, 1); err == nil {
			t.Errorf("Descartar(%s) no debe dejar pasar la clave vacía", c.nombre)
		} else if !strings.Contains(err.Error(), "provider") || !strings.Contains(err.Error(), "anime_id") {
			t.Errorf("Descartar(%s) = %q; el mensaje debe nombrar los campos que faltan", c.nombre, err)
		}
	}

	if lista := d.Listar(); len(lista) != 0 {
		t.Errorf("Listar = %+v; no debe guardarse nada inválido", lista)
	}
	if _, err := os.Stat(filepath.Join(dir, nombreDescartados)); !os.IsNotExist(err) {
		t.Errorf("continuar_descartados.json no debe existir tras un descarte inválido (err=%v)", err)
	}
}

// TestDescartarDeNuevoDevuelveElSelloNuevo fija el caso límite de C2: la
// serie se descarta, se vuelve a ver (el sello avanza) y se descarta otra
// vez; DescartadoEn debe devolver el sello NUEVO, no el primero.
func TestDescartarDeNuevoDevuelveElSelloNuevo(t *testing.T) {
	d := abrirDescartados(t, t.TempDir())

	if _, err := d.Descartar("jkanime", "bleach", 100); err != nil {
		t.Fatalf("1er descarte: %v", err)
	}
	if _, err := d.Descartar("jkanime", "bleach", 300); err != nil {
		t.Fatalf("2º descarte: %v", err)
	}
	at, ok := d.DescartadoEn("jkanime", "bleach")
	if !ok || at != 300 {
		t.Errorf("DescartadoEn = (%d, %v); quería el sello nuevo (300, true)", at, ok)
	}
}

// ---------------------------------------------------------------------------
// Restaurar.
// ---------------------------------------------------------------------------

func TestRestaurarExistenteYInexistente(t *testing.T) {
	dir := t.TempDir()
	d := abrirDescartados(t, dir)
	for _, c := range []ClaveAnime{
		{Provider: "jkanime", AnimeID: "bleach"},
		{Provider: "jkanime", AnimeID: "naruto"},
	} {
		if nueva, err := d.Descartar(c.Provider, c.AnimeID, 100); err != nil || !nueva {
			t.Fatalf("Descartar(%s) = %v, %v", c.AnimeID, nueva, err)
		}
	}

	// Existe ⇒ true y desaparece.
	ok, err := d.Restaurar("jkanime", "bleach")
	if err != nil {
		t.Fatalf("Restaurar(existente): %v", err)
	}
	if !ok {
		t.Fatal("Restaurar de un descarte existente debe devolver true")
	}
	if _, existe := d.DescartadoEn("jkanime", "bleach"); existe {
		t.Error("DescartadoEn tras Restaurar debe ser false")
	}
	if lista := d.Listar(); len(lista) != 1 || lista[0].AnimeID != "naruto" {
		t.Errorf("Listar = %+v; solo debe quedar naruto", lista)
	}

	// No existen ⇒ false y SIN reescribir el archivo.
	ruta := filepath.Join(dir, nombreDescartados)
	antes, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	escriturasAntes := d.escrituras
	for _, caso := range []ClaveAnime{
		{Provider: "jkanime", AnimeID: "bleach"},    // el que acaba de salir
		{Provider: "jkanime", AnimeID: "one-piece"}, // nunca estuvo
		{Provider: "animeav1", AnimeID: "naruto"},   // mismo slug, otro proveedor
	} {
		ok, err := d.Restaurar(caso.Provider, caso.AnimeID)
		if err != nil {
			t.Fatalf("Restaurar(%s/%s): %v", caso.Provider, caso.AnimeID, err)
		}
		if ok {
			t.Errorf("Restaurar(%s/%s) = true; no existe tal descarte", caso.Provider, caso.AnimeID)
		}
	}
	if d.escrituras != escriturasAntes {
		t.Errorf("escrituras = %d; un Restaurar inexistente no debe reescribir (antes %d)",
			d.escrituras, escriturasAntes)
	}
	despues, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("ReadFile tras los Restaurar fallidos: %v", err)
	}
	if !bytes.Equal(antes, despues) {
		t.Error("el archivo cambió con Restaurar inexistente: no debe reescribirse")
	}
}

// ---------------------------------------------------------------------------
// Operaciones en bloque.
// ---------------------------------------------------------------------------

func TestDescartarClavesLoteMixtoConUnaSolaEscritura(t *testing.T) {
	dir := t.TempDir()
	d := abrirDescartados(t, dir)

	// Una ya descartada (con sello viejo): debe actualizar su sello sin contar
	// como nueva.
	if nueva, err := d.Descartar("jkanime", "bleach", 100); err != nil || !nueva {
		t.Fatalf("Descartar previo = %v, %v", nueva, err)
	}
	escriturasAntes := d.escrituras

	// Lote: existente + 2 nuevas + duplicada de una nueva + dos claves vacías.
	nuevas, err := d.DescartarClaves([]ClaveAnime{
		{Provider: "jkanime", AnimeID: "bleach"},
		{Provider: "jkanime", AnimeID: "naruto"},
		{Provider: "animeav1", AnimeID: "bleach"},
		{Provider: "jkanime", AnimeID: "naruto"}, // duplicada: no cuenta dos veces
		{Provider: "", AnimeID: "vacia"},         // vacía: se ignora sin error
		{Provider: "jkanime", AnimeID: ""},       // vacía: se ignora sin error
	}, 500)
	if err != nil {
		t.Fatalf("DescartarClaves: %v", err)
	}
	if nuevas != 2 {
		t.Errorf("nuevas = %d; solo naruto y animeav1:bleach eran nuevas", nuevas)
	}
	if d.escrituras != escriturasAntes+1 {
		t.Errorf("escrituras = %d; el lote entero debe persistirse con UNA escritura (antes %d)",
			d.escrituras, escriturasAntes)
	}

	lista := d.Listar()
	if len(lista) != 3 {
		t.Fatalf("Listar = %+v; quería 3 descartes", lista)
	}
	for _, r := range lista {
		if r.DismissedAt != 500 {
			t.Errorf("%s tiene sello %d; el lote aplica el sello nuevo a todos", claveDescartado(r.Provider, r.AnimeID), r.DismissedAt)
		}
	}
	if at, ok := d.DescartadoEn("jkanime", "bleach"); !ok || at != 500 {
		t.Errorf("la existente = (%d, %v); debía actualizar su sello a 500", at, ok)
	}

	// Un lote entero de claves ya descartadas con el mismo sello no reescribe.
	escriturasAntes = d.escrituras
	nuevas, err = d.DescartarClaves([]ClaveAnime{
		{Provider: "jkanime", AnimeID: "bleach"},
		{Provider: "animeav1", AnimeID: "bleach"},
	}, 500)
	if err != nil || nuevas != 0 {
		t.Fatalf("2º DescartarClaves = %d, %v; quería 0 sin error", nuevas, err)
	}
	if d.escrituras != escriturasAntes {
		t.Error("sin cambios de sello el lote no debe reescribir el archivo")
	}

	// Lote vacío (solo claves ignoradas) tampoco escribe.
	if nuevas, err := d.DescartarClaves([]ClaveAnime{{Provider: "", AnimeID: ""}}, 900); err != nil || nuevas != 0 {
		t.Errorf("DescartarClaves vacío = %d, %v; quería 0 sin error", nuevas, err)
	}
	if d.escrituras != escriturasAntes {
		t.Error("un lote vacío no debe reescribir el archivo")
	}

	sinTemporales(t, dir)
}

func TestRestaurarClavesLoteMixtoConUnaSolaEscritura(t *testing.T) {
	dir := t.TempDir()
	d := abrirDescartados(t, dir)
	for _, c := range []ClaveAnime{
		{Provider: "jkanime", AnimeID: "bleach"},
		{Provider: "jkanime", AnimeID: "naruto"},
		{Provider: "animeav1", AnimeID: "bleach"},
		{Provider: "jkanime", AnimeID: "one-piece"},
	} {
		if _, err := d.Descartar(c.Provider, c.AnimeID, 100); err != nil {
			t.Fatalf("Descartar(%s): %v", c.AnimeID, err)
		}
	}
	escriturasAntes := d.escrituras

	// Dos existentes + una duplicada + una vacía + una inexistente.
	quitados, err := d.RestaurarClaves([]ClaveAnime{
		{Provider: "jkanime", AnimeID: "bleach"},
		{Provider: "animeav1", AnimeID: "bleach"},
		{Provider: "jkanime", AnimeID: "bleach"}, // duplicada
		{Provider: "", AnimeID: ""},              // vacía
		{Provider: "jkanime", AnimeID: "nunca"},  // inexistente
	})
	if err != nil {
		t.Fatalf("RestaurarClaves: %v", err)
	}
	if quitados != 2 {
		t.Errorf("quitados = %d; solo bleach de jkanime y de animeav1", quitados)
	}
	if d.escrituras != escriturasAntes+1 {
		t.Errorf("escrituras = %d; el lote debe persistirse con UNA escritura (antes %d)",
			d.escrituras, escriturasAntes)
	}
	restante := clavesDeListar(d.Listar())
	esperado := []string{"jkanime:naruto", "jkanime:one-piece"}
	if len(restante) != 2 || restante[0] != esperado[0] || restante[1] != esperado[1] {
		t.Errorf("Listar = %v; quería %v", restante, esperado)
	}

	// Un lote sin ninguna entrada existente no reescribe.
	escriturasAntes = d.escrituras
	if quitados, err := d.RestaurarClaves([]ClaveAnime{{Provider: "jkanime", AnimeID: "nunca"}}); err != nil || quitados != 0 {
		t.Errorf("RestaurarClaves inexistente = %d, %v; quería 0 sin error", quitados, err)
	}
	if d.escrituras != escriturasAntes {
		t.Error("sin entradas que quitar no debe reescribirse el archivo")
	}
	sinTemporales(t, dir)
}

// ---------------------------------------------------------------------------
// Vaciar.
// ---------------------------------------------------------------------------

func TestVaciarConEntradasYSinEllas(t *testing.T) {
	dir := t.TempDir()
	d := abrirDescartados(t, dir)

	// Sin entradas: 0 sin error y sin crear el archivo.
	if n, err := d.Vaciar(); err != nil || n != 0 {
		t.Fatalf("Vaciar vacío = %d, %v; quería 0 sin error", n, err)
	}
	escriturasAntes := d.escrituras
	entradas, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entradas) != 0 {
		t.Errorf("entradas = %v; Vaciar sin entradas no debe escribir", entradas)
	}

	for _, c := range []ClaveAnime{
		{Provider: "jkanime", AnimeID: "bleach"},
		{Provider: "jkanime", AnimeID: "naruto"},
		{Provider: "animeav1", AnimeID: "bleach"},
	} {
		if _, err := d.Descartar(c.Provider, c.AnimeID, 100); err != nil {
			t.Fatalf("Descartar(%s): %v", c.AnimeID, err)
		}
	}

	n, err := d.Vaciar()
	if err != nil {
		t.Fatalf("Vaciar: %v", err)
	}
	if n != 3 {
		t.Errorf("Vaciar = %d; había 3 entradas", n)
	}
	if lista := d.Listar(); lista == nil || len(lista) != 0 {
		t.Errorf("Listar tras Vaciar = %#v; quería vacío no nil", lista)
	}
	if d.escrituras != escriturasAntes+3+1 {
		t.Errorf("escrituras = %d; 3 descartes + 1 vaciado", d.escrituras)
	}

	// Repetir: 0 sin reescribir.
	escriturasAntes = d.escrituras
	if n, err := d.Vaciar(); err != nil || n != 0 {
		t.Errorf("Vaciar repetido = %d, %v; quería 0 sin error", n, err)
	}
	if d.escrituras != escriturasAntes {
		t.Error("Vaciar sin entradas no debe reescribir")
	}

	// Y queda vacío en disco.
	datos, err := os.ReadFile(filepath.Join(dir, nombreDescartados))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(bytes.TrimSpace(datos)) != "[]" {
		t.Errorf("en disco = %q; tras Vaciar quería una lista vacía", datos)
	}
	sinTemporales(t, dir)
}

// ---------------------------------------------------------------------------
// Listar y DescartadoEn.
// ---------------------------------------------------------------------------

func TestListarNuncaNilCopiasYOrden(t *testing.T) {
	d := abrirDescartados(t, t.TempDir())

	// Se descartan en orden "desordenado" a propósito.
	for _, r := range []DescartadoRegistro{
		{Provider: "jkanime", AnimeID: "zeta", DismissedAt: 100},
		{Provider: "animeav1", AnimeID: "alpha", DismissedAt: 100},
		{Provider: "jkanime", AnimeID: "beta", DismissedAt: 200},
		{Provider: "jkanime", AnimeID: "alpha", DismissedAt: 100},
	} {
		if nueva, err := d.Descartar(r.Provider, r.AnimeID, r.DismissedAt); err != nil || !nueva {
			t.Fatalf("Descartar(%s) = %v, %v", r.AnimeID, nueva, err)
		}
	}

	esperado := []string{
		"jkanime:beta",   // DismissedAt 200: lo más reciente primero
		"animeav1:alpha", // 100, empate → clave ascendente
		"jkanime:alpha",
		"jkanime:zeta",
	}
	lista := d.Listar()
	if len(lista) != len(esperado) {
		t.Fatalf("Listar = %+v; quería %d entradas", lista, len(esperado))
	}
	for i, k := range esperado {
		if got := claveDescartado(lista[i].Provider, lista[i].AnimeID); got != k {
			t.Errorf("Listar[%d] = %s; quería %s (dismissed_at desc, empate por clave asc)", i, got, k)
		}
	}

	// Son copias: mutar lo devuelto no toca el almacén.
	lista[0].AnimeID = "borroso"
	lista[0].DismissedAt = -1
	if tras := d.Listar(); tras[0].AnimeID != "beta" || tras[0].DismissedAt != 200 {
		t.Errorf("Listar[0] = %+v; mutar lo devuelto no debe tocar el almacén", tras[0])
	}
	if at, ok := d.DescartadoEn("jkanime", "beta"); !ok || at != 200 {
		t.Errorf("DescartadoEn = (%d, %v); quería (200, true)", at, ok)
	}
}

// ---------------------------------------------------------------------------
// Persistencia, corruptos y concurrencia.
// ---------------------------------------------------------------------------

func TestDescartadosPersistenTrasReabrir(t *testing.T) {
	dir := t.TempDir()
	primera := abrirDescartados(t, dir)
	for _, r := range []DescartadoRegistro{
		{Provider: "jkanime", AnimeID: "bleach", DismissedAt: 100},
		{Provider: "animeav1", AnimeID: "bleach", DismissedAt: 200},
		{Provider: "jkanime", AnimeID: "naruto", DismissedAt: 300},
	} {
		if nueva, err := primera.Descartar(r.Provider, r.AnimeID, r.DismissedAt); err != nil || !nueva {
			t.Fatalf("Descartar(%s) = %v, %v", r.AnimeID, nueva, err)
		}
	}
	if ok, err := primera.Restaurar("jkanime", "bleach"); err != nil || !ok {
		t.Fatalf("Restaurar = %v, %v", ok, err)
	}

	segunda := abrirDescartados(t, dir)
	restante := clavesDeListar(segunda.Listar())
	esperado := []string{"jkanime:naruto", "animeav1:bleach"}
	if len(restante) != 2 || restante[0] != esperado[0] || restante[1] != esperado[1] {
		t.Fatalf("Listar tras reabrir = %v; quería %v", restante, esperado)
	}
	if at, ok := segunda.DescartadoEn("animeav1", "bleach"); !ok || at != 200 {
		t.Errorf("DescartadoEn tras reabrir = (%d, %v); el sello debe persistir", at, ok)
	}
	if _, ok := segunda.DescartadoEn("jkanime", "bleach"); ok {
		t.Error("el descarte restaurado no debe resucitar al reabrir")
	}
	sinTemporales(t, dir)
}

func TestDescartadosArchivoCorruptoSeRenombraABakYEmpiezaVacio(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, nombreDescartados)
	basura := []byte("{esto no es un array de descartes, ")
	if err := os.WriteFile(ruta, basura, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	d, err := OpenDescartados(dir)
	if err != nil {
		t.Fatalf("unos descartados corruptos NO deben impedir abrir: %v", err)
	}
	if lista := d.Listar(); lista == nil || len(lista) != 0 {
		t.Errorf("Listar = %#v; un corrupto empieza vacío (no nil)", lista)
	}

	// El contenido ilegible se conserva en .bak (no se pierde nada).
	respaldo := ruta + sufijoRespaldo
	leido, err := os.ReadFile(respaldo)
	if err != nil {
		t.Fatalf("el respaldo .bak no existe: %v", err)
	}
	if !bytes.Equal(leido, basura) {
		t.Errorf(".bak = %q; quería la basura original (%q)", leido, basura)
	}

	// Y al descartar se crea uno nuevo válido.
	if nueva, err := d.Descartar("jkanime", "bleach", 1); err != nil || !nueva {
		t.Fatalf("Descartar tras el respaldo = %v, %v", nueva, err)
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("ReadFile del archivo nuevo: %v", err)
	}
	var nuevos []DescartadoRegistro
	if err := json.Unmarshal(datos, &nuevos); err != nil {
		t.Fatalf("continuar_descartados.json nuevo no es JSON válido: %v (%s)", err, datos)
	}
	if len(nuevos) != 1 || claveDescartado(nuevos[0].Provider, nuevos[0].AnimeID) != "jkanime:bleach" {
		t.Errorf("nuevos = %+v; quería el descarte recién guardado", nuevos)
	}
	sinTemporales(t, dir)

	// Reabrir el ya reparado sigue funcionando sin crear otro .bak.
	segunda, err := OpenDescartados(dir)
	if err != nil {
		t.Fatalf("2ª OpenDescartados: %v", err)
	}
	if lista := segunda.Listar(); len(lista) != 1 {
		t.Errorf("Listar = %+v; quería el descarte guardado tras la reparación", lista)
	}
}

// TestDescartadosConcurrentes: la UI descarta y restaura mientras pinta
// Continuar. Con -race no debe aparecer ninguna carrera y el archivo debe
// quedar íntegro.
func TestDescartadosConcurrentes(t *testing.T) {
	dir := t.TempDir()
	d := abrirDescartados(t, dir)

	const borrables = 12
	for i := 0; i < borrables; i++ {
		if _, err := d.Descartar("jkanime", fmt.Sprintf("borra-%02d", i), int64(1000+i)); err != nil {
			t.Fatalf("Descartar(borra-%02d): %v", i, err)
		}
	}

	const (
		descartadoras   = 4
		porDescartadora = 15
		peleadores      = 3
		peleas          = 10
		restauradoras   = 3
		lectoras        = 2
	)
	var (
		wg          sync.WaitGroup
		restaurados atomic.Int64
	)

	// Descartan claves DISTINTAS: al final debe estar cada una exactamente una vez.
	for g := 0; g < descartadoras; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < porDescartadora; i++ {
				proveedor := "animeav1"
				anime := fmt.Sprintf("g%d-%d", g, i)
				nueva, err := d.Descartar(proveedor, anime, int64(2000+g*100+i))
				if err != nil {
					t.Errorf("Descartar(%s): %v", anime, err)
					return
				}
				if !nueva {
					t.Errorf("Descartar(%s) = false; debía ser una clave nueva", anime)
					return
				}
				if _, ok := d.DescartadoEn(proveedor, anime); !ok {
					t.Errorf("DescartadoEn(%s) tras su Descartar debe ser true", anime)
					return
				}
			}
		}(g)
	}
	// Peleas por la MISMA clave: el mutex debe serializarlas sin duplicarla.
	for g := 0; g < peleadores; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < peleas; i++ {
				if _, err := d.Descartar("jkanime", "pelea", int64(g*100+i+1)); err != nil {
					t.Errorf("Descartar(pelea g=%d,i=%d): %v", g, i, err)
					return
				}
			}
		}(g)
	}
	// Restauradoras: la suma de "true" es exacta (nadie las vuelve a crear).
	for r := 0; r < restauradoras; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < borrables; i++ {
				ok, err := d.Restaurar("jkanime", fmt.Sprintf("borra-%02d", i))
				if err != nil {
					t.Errorf("Restaurar(borra-%02d): %v", i, err)
					return
				}
				if ok {
					restaurados.Add(1)
				}
			}
		}()
	}
	// Lectoras entremezcladas (Continuar se repinta solo).
	for l := 0; l < lectoras; l++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 20; i++ {
				if d.Listar() == nil {
					t.Error("Listar no debe devolver nil")
					return
				}
				d.DescartadoEn("jkanime", "pelea")
			}
		}()
	}
	wg.Wait()

	if total := restaurados.Load(); total != borrables {
		t.Errorf("suma de restaurados = %d; los %d borrables existían y nadie los re-crea", total, borrables)
	}
	for i := 0; i < borrables; i++ {
		if _, ok := d.DescartadoEn("jkanime", fmt.Sprintf("borra-%02d", i)); ok {
			t.Errorf("borra-%02d sigue descartado", i)
			break
		}
	}
	if _, ok := d.DescartadoEn("jkanime", "pelea"); !ok {
		t.Error("la clave peleada debía sobrevivir exactamente una vez")
	}
	esperados := descartadoras*porDescartadora + 1 // + la clave peleada
	lista := d.Listar()
	if len(lista) != esperados {
		t.Fatalf("Listar = %d descartes; esperaba %d (se han perdido Descartar)", len(lista), esperados)
	}

	// El archivo en disco está íntegro: se reabre y vuelve a parsear.
	reabierta := abrirDescartados(t, dir)
	if enDisco := reabierta.Listar(); len(enDisco) != esperados {
		t.Errorf("en disco = %d descartes; esperaba %d", len(enDisco), esperados)
	}
	sinTemporales(t, dir)
}
