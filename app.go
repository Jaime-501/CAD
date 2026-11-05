package main

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"miapp/internal/app"
	"miapp/internal/logx"
	"miapp/internal/models"
)

// App es la estructura enlazada con Wails. Es deliberadamente delgada: solo
// traduce el ciclo de vida, el contexto y el directorio de datos de Wails, y
// delega en el núcleo testeable (internal/app), que no conoce Wails ni saca
// ningún test de la red real. Este archivo es lo único de la capa Go que
// depende de Wails: ni internal/** ni el núcleo importan github.com/wailsapp.
type App struct {
	// mu protege ctx: antes de startup es nil y los métodos podrían
	// leerlo desde otra goroutine.
	mu   sync.RWMutex
	ctx  context.Context
	core *app.Nucleo
}

// DetalleResultado es la respuesta de GetAnimeDetails: el detalle y la
// primera tanda de episodios que ya trae el provider. Los lotes siguientes
// llegan por el evento episodes:update. Es la única forma de devolver dos
// valores a Wails: BoundMethod.Call solo admite (valor, error).
//
// Vive en package main —con los mismos campos y tags que
// app.DetalleResultado de internal/app— para que Wails la siga generando en
// el namespace `main` y frontend/wailsjs/** no cambie (T37/P5).
type DetalleResultado struct {
	Detail   models.AnimeDetail `json:"detail"`
	Episodes []models.Episode   `json:"episodes"`
}

// NewApp crea la aplicación con sus dependencias reales (registro de
// proveedores, proxy local y selector de mejor fuente). No toca la red ni
// escucha puertos: eso ocurre en startup.
func NewApp() *App {
	return &App{core: app.NuevoNucleoPorDefecto(dirHistorial())}
}

// dirHistorial es el directorio del historial de visualización (T22):
// os.UserConfigDir()/miapp. Es el ÚNICO punto del código que pregunta la
// configuración del usuario (P3): todo lo demás vive en internal/** y es
// portable. Si el sistema no la da, devuelve "" y el historial no se abre —
// el aviso lo emite arrancar, igual que antes.
func dirHistorial() string {
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, "miapp")
}

// startup se llama cuando la app arranca: guarda el contexto de Wails —el
// que exige runtime.EventsEmit—, instala el logger con redacción de
// secretos (T01) también como logger por defecto de slog (T06, los warns de
// jkanime) y arranca el núcleo (emisor + proxy escuchando en 127.0.0.1).
//
// No hay flag público de debug en Wails (internal/app.IsDebug es interno):
// MIAPP_DEV activa los logs en modo texto/debug.
func (a *App) startup(ctx context.Context) {
	a.mu.Lock()
	a.ctx = ctx
	a.mu.Unlock()

	slog.SetDefault(logx.New(os.Getenv("MIAPP_DEV") != ""))

	emisor := func(evento string, data any) {
		runtime.EventsEmit(ctx, evento, data)
	}
	if err := a.core.Arrancar(emisor); err != nil {
		slog.Warn("la app sigue sin proxy local de streaming", "err", err)
	}
}

// shutdown se llama al cerrar la app (OnShutdown de main.go): cancela el
// stream activo y detiene el proxy. Sin este hook el listener y las
// goroutines de los streams vivirían hasta que el proceso muera.
func (a *App) shutdown(_ context.Context) {
	if err := a.core.Cerrar(); err != nil {
		slog.Warn("error al cerrar el proxy local de streaming", "err", err)
	}
}

// contexto devuelve el contexto de Wails; antes de startup no lo hay y se
// usa context.Background() (el frontend no puede llamar antes de arrancar,
// pero así nil nunca llega a los proveedores).
func (a *App) contexto() context.Context {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.ctx == nil {
		return context.Background()
	}
	return a.ctx
}

// SearchAnime busca anime y conserva la firma que ya usa App.svelte: la
// búsqueda es COMBINADA (T34) —JKAnime y AnimeAV1 en paralelo, con los
// resultados del primero por delante— y solo falla si fallan los dos.
// No hay método Search: no cambies este nombre sin avisar a T25.
func (a *App) SearchAnime(query string) ([]models.Anime, error) {
	return a.core.Buscar(a.contexto(), query)
}

// GetAnimeDetails devuelve el detalle y la primera tanda de episodios. Si el
// provider emite episodios por lotes (jkanime y animeav1), los siguientes
// llegan por los eventos "episodes:update" y "episodes:complete". Un
// proveedor sin página de detalle (scraper.ErrNoDetails) devuelve
// ErrDetalleNoDisponible; un nombre inexistente, un error claro con los
// proveedores disponibles.
func (a *App) GetAnimeDetails(provider string, id string) (DetalleResultado, error) {
	r, err := a.core.Detalle(a.contexto(), provider, id)
	if err != nil {
		return DetalleResultado{}, err
	}
	return DetalleResultado{Detail: r.Detail, Episodes: r.Episodes}, nil
}

// GetVideoSources devuelve las fuentes de un episodio con la mejor PRIMERO.
// Las HLS/MP4 vienen con la URL apuntando al proxy local (127.0.0.1); los
// iframes pasan sin proxy. noCache se acepta, se reenvía al proveedor y se
// sigue ignorando: la caché local (T21) guarda detalle y episodios, nunca
// fuentes de vídeo (los enlaces son temporales, regla 9).
func (a *App) GetVideoSources(provider string, episodeID string, noCache bool) ([]models.VideoSource, error) {
	return a.core.Fuentes(a.contexto(), provider, episodeID, noCache)
}

// SaveProgress guarda el progreso de un episodio (lo llamará el reproductor
// cada ~5 s): el almacén escribe a disco de forma atómica y calcula aquí el
// is_watched (CurrentTime/TotalDuration >= 0.90; el que traiga el llamador
// se ignora). Falla con ErrHistorialNoDisponible antes de arrancar o si el
// almacén no pudo abrirse, y con db.ErrCerrado tras el shutdown.
func (a *App) SaveProgress(progress models.WatchProgress) error {
	return a.core.GuardarProgreso(progress)
}

// GetProgress devuelve el historial guardado de un anime, en orden de
// primera guardada; animeID vacío devuelve el historial entero. Cada
// registro trae is_watched ya calculado por el backend.
func (a *App) GetProgress(animeID string) ([]models.WatchProgress, error) {
	return a.core.VerProgreso(animeID)
}

// GetHomeSection devuelve las secciones del Home del proveedor (T45): "En
// emisión", "Recién agregados"… lo que ofrezca cada sitio. noCache salta la
// caché local de 10 min y refresca el resultado. Un proveedor sin
// scraper.HomeProvider devuelve ErrHomeNoDisponible; uno inexistente, un
// error claro con los proveedores disponibles.
func (a *App) GetHomeSection(provider string, noCache bool) ([]models.HomeSection, error) {
	return a.core.Home(a.contexto(), provider, noCache)
}

// AddFavorite marca un anime con la estrella (T45): idempotente, nunca
// toggle. Falla si el proveedor no existe o si el almacén no está abierto
// (ErrFavoritosNoDisponible, antes de arrancar o si su apertura falló).
func (a *App) AddFavorite(f models.Favorite) error {
	return a.core.AgregarFavorito(f)
}

// RemoveFavorite quita la estrella; quitar un favorito que no estaba no es
// un error (el estado ya es el pedido).
func (a *App) RemoveFavorite(provider string, animeID string) error {
	return a.core.QuitarFavorito(provider, animeID)
}

// ListFavorites devuelve los favoritos en orden de añadido (más recientes
// primero); cada uno trae proveedor, anime, título y portada.
func (a *App) ListFavorites() ([]models.Favorite, error) {
	return a.core.ListarFavoritos()
}

// IsFavorite dice si ese anime está marcado. Sin almacén de favoritos
// abierto devuelve error en lugar de una estrella apagada falsa.
func (a *App) IsFavorite(provider string, animeID string) (bool, error) {
	return a.core.EsFavorito(provider, animeID)
}

// GetRecentProgress devuelve el último registro de cada anime (lo que pinta
// «Continuar viendo»): ordenado por recencia, un entry por proveedor+anime y
// SIN las series descartadas (T105), salvo que tengan progreso nuevo.
func (a *App) GetRecentProgress() ([]models.WatchProgress, error) {
	return a.core.HistorialReciente()
}

// GetHistorialCompleto devuelve TODOS los episodios guardados, incluidas las
// series descartadas de «Continuar viendo» (T105): es la fuente de la vista
// Historial, que agrupa por serie. Sin almacén abierto falla con
// ErrHistorialNoDisponible y tras el shutdown con db.ErrCerrado.
func (a *App) GetHistorialCompleto() ([]models.WatchProgress, error) {
	return a.core.HistorialCompleto()
}

// DescartarContinuarClaves quita de «Continuar viendo» las series indicadas
// (T105) y devuelve cuántas claves eran nuevas. Es la única operación de
// descarte: el frontend compone la lista (una serie, un proveedor o todo).
// Sin almacén de descartes falla con ErrDescartadosNoDisponible.
func (a *App) DescartarContinuarClaves(claves []models.ContinuarClave) (int, error) {
	return a.core.DescartarContinuarClaves(claves)
}

// RestaurarContinuarClaves deshace un descarte de «Continuar viendo» (T105):
// quita las entradas indicadas y devuelve cuántas había.
func (a *App) RestaurarContinuarClaves(claves []models.ContinuarClave) (int, error) {
	return a.core.RestaurarContinuarClaves(claves)
}

// ResumeAnime resuelve el clic de "Retomar" sobre una tarjeta del historial
// (T46): resume, salta al siguiente, o abre el detalle porque no hay
// siguiente (completed si terminó o es película, up_to_date si sigue en
// emisión). Sin registro para ese (proveedor, anime) ⇒ ErrSinHistorial; sin
// almacén abierto ⇒ ErrHistorialNoDisponible.
func (a *App) ResumeAnime(provider string, animeID string) (models.ResumeInfo, error) {
	return a.core.Retomar(a.contexto(), provider, animeID)
}

// GetNextEpisode devuelve el episodio siguiente al dado (T46/T55): el de
// menor número estrictamente mayor (tolera huecos). Una película no tiene
// siguiente (found=false). Si la lista completa de episodios no pudo
// completarse, o el proveedor es desconocido, se devuelve el error (la UI
// oculta el botón "Siguiente").
func (a *App) GetNextEpisode(provider string, animeID string, episodeID string) (models.NextEpisode, error) {
	return a.core.SiguienteEpisodio(a.contexto(), provider, animeID, episodeID)
}

// BorrarProgresoEpisodio borra un episodio concreto del historial (T105) y
// devuelve cuántos registros quitó (0 si no estaba). Es el borrado real de la
// vista Historial; no toca los descartes de «Continuar viendo».
func (a *App) BorrarProgresoEpisodio(provider string, animeID string, episodeID string) (int, error) {
	return a.core.BorrarProgresoEpisodio(provider, animeID, episodeID)
}

// DeleteProgressAnime borra todo el progreso guardado de un anime y
// devuelve el nº de registros eliminados (0 si no había).
func (a *App) DeleteProgressAnime(provider string, animeID string) (int, error) {
	return a.core.BorrarHistorialAnime(provider, animeID)
}

// DeleteProviderProgress borra todos los registros de un proveedor
// (papelera del encabezado de la barra lateral).
func (a *App) DeleteProviderProgress(provider string) (int, error) {
	return a.core.BorrarHistorialProveedor(provider)
}

// ClearProgress vacía el historial entero y devuelve el nº de registros
// eliminados; el frontend pide doble confirmación antes de llamarlo.
func (a *App) ClearProgress() (int, error) {
	return a.core.BorrarHistorialTodo()
}
