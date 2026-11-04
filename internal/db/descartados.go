package db

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// nombreDescartados es el almacén de «Continuar viendo» descartados (T104)
// dentro del directorio inyectado: vive JUNTO a historial.json y
// favoritos.json y no los toca (cada almacén tiene el suyo).
const nombreDescartados = "continuar_descartados.json"

// DescartadoRegistro es una entrada del almacén de descartados: el anime
// (proveedor + slug) que la persona quitó de «Continuar viendo» y cuándo lo
// hizo (Unix en segundos). El filtro de T105 compara dismissed_at con el
// updated_at del historial para decidir si la serie reaparece.
type DescartadoRegistro struct {
	Provider    string `json:"provider"`
	AnimeID     string `json:"anime_id"`
	DismissedAt int64  `json:"dismissed_at"`
}

// ClaveAnime identifica una serie para las operaciones en bloque del almacén
// de descartados (T104). Es un tipo de db, no de models: el almacén no
// conoce «Continuar viendo», solo claves.
type ClaveAnime struct {
	Provider string
	AnimeID  string
}

// Descartados es el almacén de series descartadas de «Continuar viendo»
// (T104). Cero valor no es válido: usa OpenDescartados. Seguro para
// concurrencia (un único sync.Mutex), sin goroutines y con la misma
// escritura atómica y tolerancia a corruptos que el historial y los
// favoritos. A diferencia de DB no hay Close: no hay ciclo de vida que
// gestionar (cada operación ya escribió a disco).
type Descartados struct {
	mu   sync.Mutex
	dir  string           // directorio del archivo (mismo dir que el temporal)
	ruta string           // ruta completa de continuar_descartados.json
	now  func() time.Time // reloj inyectable; por defecto time.Now

	lista  []DescartadoRegistro
	indice map[string]int // clave → posición en lista

	// escrituras cuenta las escrituras a disco completadas. Solo lo leen los
	// tests: permite comprobar que un lote se persiste con UNA escritura y
	// que una operación sin cambios no reescribe nada.
	escrituras int
}

// claveDescartado es la clave única del almacén: Provider + ":" + AnimeID,
// la misma convención que Favorite.Key (el slug se comparte entre
// proveedores).
func claveDescartado(provider, animeID string) string {
	return provider + ":" + animeID
}

// OpenDescartados abre el almacén de descartados del directorio indicado,
// creando el directorio si hace falta. dir vacío no tiene significado
// especial (P3: este paquete no decide rutas): devuelve ErrDirectorioVacio,
// el mismo error que Open y OpenFavorites.
//
// Un archivo que no existe (primera ejecución) o vacío deja el almacén sin
// descartes; uno con contenido ilegible se respalda como .bak y se empieza
// vacío SIN devolver error. Solo un fallo de E/S real devuelve error.
func OpenDescartados(dir string) (*Descartados, error) {
	if dir == "" {
		return nil, ErrDirectorioVacio
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("no pude crear el directorio de descartados %q: %w", dir, err)
	}

	d := &Descartados{
		dir:    dir,
		ruta:   filepath.Join(dir, nombreDescartados),
		now:    time.Now,
		lista:  make([]DescartadoRegistro, 0),
		indice: make(map[string]int),
	}
	if err := d.cargar(); err != nil {
		return nil, err
	}
	return d, nil
}

// Descartar quita una serie de «Continuar viendo». Devuelve true si la clave
// era nueva y false si ya estaba descartada —en ese caso ACTUALIZA
// dismissed_at con el sello nuevo, para que el re-descarte vuelva a ocultar
// el progreso visto desde el descarte anterior—.
//
// Requiere Provider y AnimeID no vacíos (la clave es Provider + ":" +
// AnimeID). dismissedAt == 0 se sella con now().Unix(); un valor distinto de
// cero se conserva. Si el sello no cambia no se reescribe el archivo. Si la
// escritura a disco falla, el descarte queda en memoria (la próxima
// operación lo reintenta) y se devuelve el error junto al bool.
func (d *Descartados) Descartar(provider, animeID string, dismissedAt int64) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if provider == "" || animeID == "" {
		return false, errors.New("el descarte necesita provider y anime_id")
	}
	if dismissedAt == 0 {
		dismissedAt = d.now().Unix()
	}

	k := claveDescartado(provider, animeID)
	if i, ok := d.indice[k]; ok {
		if d.lista[i].DismissedAt == dismissedAt {
			return false, nil
		}
		d.lista[i].DismissedAt = dismissedAt
		if err := d.escribir(); err != nil {
			return false, err
		}
		return false, nil
	}

	d.enMemoria(DescartadoRegistro{Provider: provider, AnimeID: animeID, DismissedAt: dismissedAt})
	if err := d.escribir(); err != nil {
		return true, err
	}
	return true, nil
}

// Restaurar devuelve una serie a «Continuar viendo» quitando su descarte.
// Devuelve true si existía; false si no —en ese caso el archivo no se
// reescribe—. Si la escritura falla, la entrada ya no está en memoria (la
// próxima operación la persiste) y se devuelve el error junto al true.
func (d *Descartados) Restaurar(provider, animeID string) (bool, error) {
	quitados, err := d.RestaurarClaves([]ClaveAnime{{Provider: provider, AnimeID: animeID}})
	return quitados > 0, err
}

// DescartarClaves descarta en bloque una lista de claves (el «descartar
// proveedor» y el «borrar todo» de Continuar los componen en internal/app,
// que es quien conoce el historial). Devuelve el número de claves NUEVAS.
//
// Las claves vacías se ignoran sin error y las duplicadas se deduplican. Las
// claves ya presentes actualizan dismissed_at (mismo criterio que Descartar)
// pero no cuentan como nuevas. Todo el lote se persiste con UNA sola
// escritura atómica; si ninguna entrada cambia, no se reescribe el archivo.
func (d *Descartados) DescartarClaves(claves []ClaveAnime, dismissedAt int64) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if dismissedAt == 0 {
		dismissedAt = d.now().Unix()
	}

	nuevas := 0
	cambios := false
	for _, c := range clavesValidas(claves) {
		k := claveDescartado(c.Provider, c.AnimeID)
		if i, ok := d.indice[k]; ok {
			if d.lista[i].DismissedAt != dismissedAt {
				d.lista[i].DismissedAt = dismissedAt
				cambios = true
			}
			continue
		}
		d.enMemoria(DescartadoRegistro{Provider: c.Provider, AnimeID: c.AnimeID, DismissedAt: dismissedAt})
		nuevas++
		cambios = true
	}
	if !cambios {
		return 0, nil
	}
	if err := d.escribir(); err != nil {
		return nuevas, err
	}
	return nuevas, nil
}

// RestaurarClaves restaura en bloque una lista de claves (el «Deshacer» de
// los descartes). Devuelve cuántas entradas se han quitado. Las claves vacías
// se ignoran sin error y las duplicadas se deduplican. Todo el lote se
// persiste con UNA sola escritura atómica; si no se quita nada, no se
// reescribe el archivo.
func (d *Descartados) RestaurarClaves(claves []ClaveAnime) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	claves = clavesValidas(claves)
	if len(claves) == 0 {
		return 0, nil
	}
	quitar := make(map[string]struct{}, len(claves))
	for _, c := range claves {
		quitar[claveDescartado(c.Provider, c.AnimeID)] = struct{}{}
	}

	restantes := make([]DescartadoRegistro, 0, len(d.lista))
	quitados := 0
	for _, r := range d.lista {
		if _, ok := quitar[claveDescartado(r.Provider, r.AnimeID)]; ok {
			quitados++
			continue
		}
		restantes = append(restantes, r)
	}
	if quitados == 0 {
		return 0, nil
	}
	d.lista = restantes
	d.reindexar()
	if err := d.escribir(); err != nil {
		return quitados, err
	}
	return quitados, nil
}

// Vaciar borra todas las entradas del almacén de descartados y devuelve
// cuántas había (lo usará ClearProgress en T105). Ya vacío ⇒ 0 sin error y
// sin reescribir el archivo.
func (d *Descartados) Vaciar() (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	habia := len(d.lista)
	if habia == 0 {
		return 0, nil
	}
	d.lista = make([]DescartadoRegistro, 0)
	d.indice = make(map[string]int)
	if err := d.escribir(); err != nil {
		return habia, err
	}
	return habia, nil
}

// DescartadoEn dice si la serie está descartada y con qué sello. El filtro
// de Continuar (T105) compara ese sello con el updated_at del historial: un
// bool no basta porque un progreso nuevo resucita la serie.
func (d *Descartados) DescartadoEn(provider, animeID string) (int64, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()

	i, ok := d.indice[claveDescartado(provider, animeID)]
	if !ok {
		return 0, false
	}
	return d.lista[i].DismissedAt, true
}

// Listar devuelve todos los descartes ordenados por dismissed_at descendente
// (lo más reciente primero) y, con empate, por clave ascendente (proveedor y
// slug). El resultado nunca es nil y sus elementos son copias: mutarlos no
// toca el almacén.
func (d *Descartados) Listar() []DescartadoRegistro {
	d.mu.Lock()
	defer d.mu.Unlock()

	salida := make([]DescartadoRegistro, len(d.lista))
	copy(salida, d.lista)
	sort.Slice(salida, func(i, j int) bool {
		if salida[i].DismissedAt != salida[j].DismissedAt {
			return salida[i].DismissedAt > salida[j].DismissedAt
		}
		if salida[i].Provider != salida[j].Provider {
			return salida[i].Provider < salida[j].Provider
		}
		return salida[i].AnimeID < salida[j].AnimeID
	})
	return salida
}

// clavesValidas deduplica la entrada de las operaciones en bloque e ignora
// las claves con provider o anime_id vacíos (sin error: son lotes de la UI,
// en los que una entrada incompleta no invalida el resto). Conserva el orden
// de primera aparición.
func clavesValidas(claves []ClaveAnime) []ClaveAnime {
	vistas := make(map[string]struct{}, len(claves))
	salida := make([]ClaveAnime, 0, len(claves))
	for _, c := range claves {
		if c.Provider == "" || c.AnimeID == "" {
			continue
		}
		k := claveDescartado(c.Provider, c.AnimeID)
		if _, ok := vistas[k]; ok {
			continue
		}
		vistas[k] = struct{}{}
		salida = append(salida, c)
	}
	return salida
}

// cargar lee el archivo y lo indexa. No existe o vacío → sin descartes;
// ilegible como JSON → respaldo .bak y sin descartes (sin error); cualquier
// otro fallo de lectura sí se devuelve.
func (d *Descartados) cargar() error {
	datos, err := os.ReadFile(d.ruta)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("no pude leer los descartados %q: %w", d.ruta, err)
	}
	if len(datos) == 0 {
		return nil
	}

	var lista []DescartadoRegistro
	if err := json.Unmarshal(datos, &lista); err != nil {
		d.respaldar(err)
		return nil
	}
	for _, r := range lista {
		d.enMemoria(r)
	}
	return nil
}

// enMemoria inserta o reemplaza una entrada conservando su posición. Llamar
// con el mutex puesto.
func (d *Descartados) enMemoria(r DescartadoRegistro) {
	k := claveDescartado(r.Provider, r.AnimeID)
	if i, ok := d.indice[k]; ok {
		d.lista[i] = r
		return
	}
	d.indice[k] = len(d.lista)
	d.lista = append(d.lista, r)
}

// reindexar reconstruye el índice tras un borrado (las posiciones cambian).
// Llamar con el mutex puesto.
func (d *Descartados) reindexar() {
	d.indice = make(map[string]int, len(d.lista))
	for i, r := range d.lista {
		d.indice[claveDescartado(r.Provider, r.AnimeID)] = i
	}
}

// respaldar renombra el archivo corrupto a .bak (si ya existía otro .bak, se
// sustituye) y deja el sitio limpio. Un fallo al renombrar solo se loguea:
// los descartes siguen empezando vacíos.
func (d *Descartados) respaldar(causa error) {
	respaldo := d.ruta + sufijoRespaldo
	if err := os.Rename(d.ruta, respaldo); err != nil {
		slog.Warn("no pude respaldar los descartados corruptos", "ruta", d.ruta, "err", err)
		return
	}
	slog.Warn("descartados corruptos respaldados; se empieza vacío",
		"respaldo", respaldo, "err", causa)
}

// escribir vuelca la lista entera con escritura atómica —misma lógica que
// DB.escribir y Favorites.escribir, aquí sin tocar db.go—: primero a un
// archivo temporal DENTRO del mismo directorio y sync, y después rename sobre
// el definitivo. Si algo falla, el temporal se elimina y el archivo anterior
// queda intacto. El JSON va indentado (legible a mano: son pocos registros).
// Llamar con el mutex puesto.
func (d *Descartados) escribir() error {
	datos, err := json.MarshalIndent(d.lista, "", "  ")
	if err != nil {
		return fmt.Errorf("no pude serializar los descartados: %w", err)
	}

	tmp, err := os.CreateTemp(d.dir, nombreDescartados+".*.tmp")
	if err != nil {
		return fmt.Errorf("no pude crear el archivo temporal de descartados: %w", err)
	}
	nombreTmp := tmp.Name()
	sustituido := false
	defer func() {
		tmp.Close() // si ya se cerró, este error no interesa
		if !sustituido {
			os.Remove(nombreTmp)
		}
	}()

	if _, err := tmp.Write(datos); err != nil {
		return fmt.Errorf("no pude escribir los descartados: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("no pude sincronizar los descartados: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("no pude cerrar el descartado temporal: %w", err)
	}
	if err := os.Rename(nombreTmp, d.ruta); err != nil {
		return fmt.Errorf("no pude reemplazar los descartados: %w", err)
	}
	sustituido = true
	d.escrituras++
	return nil
}
