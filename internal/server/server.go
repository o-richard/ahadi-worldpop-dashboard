package server

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"sync"

	"github.com/a-h/templ"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/o-richard/ahadi/internal/data"
	"github.com/o-richard/ahadi/internal/ui"
)

type Config struct {
	DataDir string
}

type App struct {
	mu      sync.Mutex
	DataDir string
	Store   *data.Store
	DataErr error
}

func New(config Config) (*echo.Echo, *App) {
	if config.DataDir == "" {
		config.DataDir = "data"
	}
	store, err := data.Load(config.DataDir)
	if err != nil && data.Missing(err) {
		err = errors.New("processed dashboard data is missing")
	}
	app := &App{
		DataDir: config.DataDir,
		Store:   store,
		DataErr: err,
	}

	e := echo.New()
	e.Use(middleware.Recover())
	e.Use(middleware.RequestLogger())
	e.Static("/static", "static")
	e.GET("/", app.page)
	e.GET("/dashboard", app.dashboard)
	e.GET("/api/options", app.options)
	e.GET("/api/summary", app.summary)
	e.GET("/api/age-sex", app.ageSex)
	e.GET("/api/districts", app.districts)
	e.GET("/assets/maps/:country", app.mapAsset)
	return e, app
}

func (a *App) page(c *echo.Context) error {
	props := ui.PageProps{
		Title:     "Ahadi population dashboard",
		Dashboard: a.dashboardProps(c),
	}
	return render(c, ui.Page(props))
}

func (a *App) dashboard(c *echo.Context) error {
	return render(c, ui.DashboardFragment(a.dashboardProps(c)))
}

func (a *App) options(c *echo.Context) error {
	store := a.currentStore()
	if store == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": a.dataErrorMessage()})
	}
	return c.JSON(http.StatusOK, store.Options())
}

func (a *App) summary(c *echo.Context) error {
	store := a.currentStore()
	if store == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": a.dataErrorMessage()})
	}
	filters := store.FiltersFromQuery(c.Request().URL.Query())
	return c.JSON(http.StatusOK, store.Summary(filters))
}

func (a *App) ageSex(c *echo.Context) error {
	store := a.currentStore()
	if store == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": a.dataErrorMessage()})
	}
	filters := store.FiltersFromQuery(c.Request().URL.Query())
	return c.JSON(http.StatusOK, store.AgeSex(filters))
}

func (a *App) districts(c *echo.Context) error {
	store := a.currentStore()
	if store == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": a.dataErrorMessage()})
	}
	filters := store.FiltersFromQuery(c.Request().URL.Query())
	return c.JSON(http.StatusOK, store.Districts(filters))
}

func (a *App) mapAsset(c *echo.Context) error {
	country := strings.TrimSuffix(strings.ToLower(c.Param("country")), ".geojson")
	if country != "ken" && country != "uga" {
		return echo.NewHTTPError(http.StatusNotFound, "map not found")
	}
	return c.File(filepath.Join(a.DataDir, "processed", "maps", country+".geojson"))
}

func (a *App) dashboardProps(c *echo.Context) ui.DashboardProps {
	store := a.currentStore()
	if store == nil {
		props := ui.DefaultDashboardProps()
		if props.Filters.Country == "" {
			props.Filters.Country = "KEN"
		}
		query := c.Request().URL.Query()
		if country := query.Get("country"); country != "" {
			props.Filters.Country = strings.ToUpper(country)
		}
		if sex := query.Get("sex"); sex != "" {
			props.Filters.Sex = sex
		}
		if age := query.Get("age"); age != "" {
			props.Filters.Age = age
		}
		props.DataError = a.dataErrorMessage()
		return props
	}
	return ui.BuildDashboardProps(store, store.FiltersFromQuery(c.Request().URL.Query()), nil)
}

func (a *App) currentStore() *data.Store {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.Store != nil {
		return a.Store
	}
	store, err := data.Load(a.DataDir)
	if err != nil {
		if data.Missing(err) {
			err = errors.New("processed dashboard data is missing")
		}
		a.DataErr = err
		return nil
	}
	a.Store = store
	a.DataErr = nil
	return store
}

func (a *App) dataErrorMessage() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.DataErr == nil {
		return "processed dashboard data is not loaded"
	}
	return a.DataErr.Error()
}

func render(c *echo.Context, component templ.Component) error {
	c.Response().Header().Set(echo.HeaderContentType, echo.MIMETextHTMLCharsetUTF8)
	return component.Render(context.Background(), c.Response())
}
