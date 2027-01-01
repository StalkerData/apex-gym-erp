package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/apex-gym-erp/backend/internal/config"
	"github.com/apex-gym-erp/backend/internal/modules/catalogo"
	"github.com/apex-gym-erp/backend/internal/modules/clientes"
	"github.com/apex-gym-erp/backend/internal/modules/configuracion"
	"github.com/apex-gym-erp/backend/internal/modules/informes"
	"github.com/apex-gym-erp/backend/internal/modules/inventario"
	"github.com/apex-gym-erp/backend/internal/modules/pagos"
	"github.com/apex-gym-erp/backend/internal/modules/seguridad"
	"github.com/apex-gym-erp/backend/internal/modules/suscripciones"
	"github.com/apex-gym-erp/backend/internal/platform/database"
	"github.com/apex-gym-erp/backend/internal/platform/database/sqlc"
	"github.com/apex-gym-erp/backend/internal/platform/httputil"
	"github.com/apex-gym-erp/backend/internal/platform/middleware"
	"github.com/apex-gym-erp/backend/internal/platform/scheduler"
	"github.com/apex-gym-erp/backend/internal/platform/storage"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("error_cargando_configuracion", slog.String("error", err.Error()))
		os.Exit(1)
	}

	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		loc = time.FixedZone("America/Bogota", -5*3600)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("error_conectando_postgres", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	fileStorage, err := storage.NewLocalStorage("/app/uploads")
	if err != nil {
		logger.Error("error_inicializando_storage", slog.String("error", err.Error()))
		os.Exit(1)
	}

	queries := sqlc.New(pool)
	seguridadSvc := seguridad.NewService(queries, pool, cfg.JWTSecret)
	seguridadHandler := seguridad.NewHandler(seguridadSvc, cfg.AppEnv)

	configSvc := configuracion.NewService(queries, pool, fileStorage)
	configHandler := configuracion.NewHandler(configSvc)

	catalogoSvc := catalogo.NewService(queries, pool)
	catalogoHandler := catalogo.NewHandler(catalogoSvc)

	clientesSvc := clientes.NewService(queries, pool, fileStorage)
	clientesHandler := clientes.NewHandler(clientesSvc)

	suscripcionesSvc := suscripciones.NewService(queries, pool)
	suscripcionesHandler := suscripciones.NewHandler(suscripcionesSvc)

	sched, err := scheduler.NewScheduler(pool)
	if err != nil {
		logger.Error("error_inicializando_scheduler", slog.String("error", err.Error()))
		os.Exit(1)
	}
	sched.Start()
	defer sched.Stop()

	informesSvc := informes.NewService(queries)
	informesHandler := informes.NewHandler(informesSvc)

	inventarioSvc := inventario.NewService(queries, pool)
	inventarioHandler := inventario.NewHandler(inventarioSvc)

	pagosSvc := pagos.NewService(queries, pool)
	pagosHandler := pagos.NewHandler(pagosSvc)

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(middleware.RequestIDHeader)
	r.Use(middleware.SlogLogger(logger))
	r.Use(middleware.Recoverer(logger))
	r.Use(middleware.CORS(cfg.CORSAllowedOrigins))

	// Servir archivos estáticos seguros bajo /uploads/*
	fs := http.StripPrefix("/uploads", http.FileServer(http.Dir("/app/uploads")))
	r.Handle("/uploads/*", fs)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			pingCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()

			if err := pool.Ping(pingCtx); err != nil {
				logger.Error("health_check_postgres_error",
					slog.String("error", err.Error()),
					slog.String("request_id", chimw.GetReqID(r.Context())),
				)
				httputil.WriteError(w, r, httputil.ServiceUnavailable("Base de datos no disponible", err))
				return
			}

			httputil.JSON(w, r, http.StatusOK, map[string]any{
				"status":    "ok",
				"database":  "up",
				"timestamp": time.Now().In(loc).Format(time.RFC3339),
			})
		})

		r.Route("/auth", func(r chi.Router) {
			r.Post("/login", seguridadHandler.Login)
			r.Post("/logout", seguridadHandler.Logout)
			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireAuth(cfg.JWTSecret))
				r.Get("/me", seguridadHandler.GetMe)
			})
		})

		r.Route("/configuracion", func(r chi.Router) {
			r.Get("/negocio", configHandler.GetNegocio)
			r.Get("/parametros", configHandler.ListParametros)

			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireAuth(cfg.JWTSecret))
				r.With(middleware.RequireRole("ADMIN")).Put("/negocio", configHandler.UpdateNegocio)
				r.With(middleware.RequireRole("ADMIN")).Post("/negocio/logo", configHandler.UploadLogo)
				r.With(middleware.RequireRole("ADMIN")).Post("/parametros", configHandler.UpsertParametro)
			})
		})

		r.Route("/dashboard", func(r chi.Router) {
			r.Use(middleware.RequireAuth(cfg.JWTSecret))
			r.Get("/resumen", informesHandler.GetResumen)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireAuth(cfg.JWTSecret))

			// Usuarios
			r.Route("/usuarios", func(r chi.Router) {
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Get("/", seguridadHandler.ListUsers)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Post("/", seguridadHandler.CreateUser)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Patch("/{id}", seguridadHandler.UpdateUser)
			})

			// Roles
			r.Route("/roles", func(r chi.Router) {
				r.Get("/", seguridadHandler.ListRoles)
				r.With(middleware.RequireRole("ADMIN")).Put("/{id}/permisos", seguridadHandler.UpdateRolePermissions)
			})

			// Auditoría
			r.With(middleware.RequireRole("ADMIN")).Get("/auditoria", seguridadHandler.ListAuditLogs)

			// Catálogo
			r.Route("/disciplinas", func(r chi.Router) {
				r.Get("/", catalogoHandler.ListDisciplinas)
				r.With(middleware.RequireRole("ADMIN")).Post("/", catalogoHandler.CreateDisciplina)
				r.With(middleware.RequireRole("ADMIN")).Patch("/{id}", catalogoHandler.UpdateDisciplina)
			})

			r.Route("/planes", func(r chi.Router) {
				r.Get("/", catalogoHandler.ListPlanes)
				r.With(middleware.RequireRole("ADMIN")).Post("/", catalogoHandler.CreatePlan)
				r.With(middleware.RequireRole("ADMIN")).Patch("/{id}", catalogoHandler.UpdatePlan)
				r.Get("/{id}/precios-programados", catalogoHandler.ListPriceHistory)
				r.With(middleware.RequireRole("ADMIN")).Post("/{id}/precios-programados", catalogoHandler.SchedulePriceHike)
			})

			// Clientes (Socios)
			r.Route("/clientes", func(r chi.Router) {
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Get("/", clientesHandler.ListClients)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Post("/", clientesHandler.CreateClient)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Get("/{id}", clientesHandler.GetClientByID)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Patch("/{id}", clientesHandler.UpdateClient)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Patch("/{id}/estado", clientesHandler.ToggleClientStatus)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Post("/{id}/foto", clientesHandler.UploadPhoto)
			})

			// Suscripciones
			r.Route("/suscripciones", func(r chi.Router) {
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Get("/", suscripcionesHandler.ListSuscripciones)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Post("/", suscripcionesHandler.CreateSuscripcion)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Get("/{id}", suscripcionesHandler.GetSuscripcionByID)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Post("/{id}/renovar", suscripcionesHandler.RenovarSuscripcion)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Patch("/{id}/estado", suscripcionesHandler.UpdateEstado)
			})

			// Inventario de Activos
			r.Route("/inventario", func(r chi.Router) {
				r.Get("/categorias-activos", inventarioHandler.ListCategoriasActivos)
				r.With(middleware.RequireRole("ADMIN")).Post("/categorias-activos", inventarioHandler.CreateCategoriaActivo)

				r.Get("/ubicaciones", inventarioHandler.ListUbicaciones)
				r.With(middleware.RequireRole("ADMIN")).Post("/ubicaciones", inventarioHandler.CreateUbicacion)

				r.Get("/activos", inventarioHandler.ListActivos)
				r.With(middleware.RequireRole("ADMIN")).Post("/activos", inventarioHandler.CreateActivo)
				r.Get("/activos/{id}", inventarioHandler.GetActivoByID)
				r.With(middleware.RequireRole("ADMIN")).Patch("/activos/{id}", inventarioHandler.UpdateActivo)

				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Get("/activos/{id}/novedades", inventarioHandler.ListActivosNovedades)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Post("/activos/{id}/novedades", inventarioHandler.CreateActivoNovedad)

				// Categorías de productos (Tienda)
				r.Get("/categorias-productos", inventarioHandler.ListCategoriasProductos)
				r.With(middleware.RequireRole("ADMIN")).Post("/categorias-productos", inventarioHandler.CreateCategoriaProducto)

				// Productos (Tienda)
				r.Get("/productos", inventarioHandler.ListProductos)
				r.With(middleware.RequireRole("ADMIN")).Post("/productos", inventarioHandler.CreateProducto)
				r.Get("/productos/{id}", inventarioHandler.GetProductoByID)
				r.With(middleware.RequireRole("ADMIN")).Patch("/productos/{id}", inventarioHandler.UpdateProducto)

				// Movimientos de inventario (Tienda)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Get("/productos/{id}/movimientos", inventarioHandler.ListInventarioMovimientos)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Post("/productos/{id}/movimientos", inventarioHandler.CreateInventarioMovimiento)
			})

			// Control de Caja Diaria
			r.Route("/cajas", func(r chi.Router) {
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Get("/actual", pagosHandler.GetCajaActual)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Post("/apertura", pagosHandler.AbrirCaja)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Get("/{id}/arqueo", pagosHandler.GetArqueo)
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Post("/{id}/cierre", pagosHandler.CerrarCaja)
			})

			// Métodos de Pago
			r.Get("/metodos-pago", pagosHandler.ListMetodosPago)

			// Pagos y POS Mostrador
			r.Route("/pagos", func(r chi.Router) {
				r.With(middleware.RequireRole("ADMIN", "RECEPCION")).Post("/", pagosHandler.CobroMostrador)
				r.Get("/{id}", pagosHandler.GetPagoRecibo)
				r.Get("/{id}/pdf", pagosHandler.GetPagoPDF)
				r.With(middleware.RequireRole("ADMIN")).Post("/{id}/anular", pagosHandler.AnularPago)
			})
		})
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("servidor_iniciado",
			slog.String("port", cfg.Port),
			slog.String("env", cfg.AppEnv),
			slog.String("tz", loc.String()),
		)
		if serveErr := srv.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
		close(errCh)
	}()

	select {
	case serveErr := <-errCh:
		if serveErr != nil {
			logger.Error("error_servidor_http", slog.String("error", serveErr.Error()))
			os.Exit(1)
		}
	case <-ctx.Done():
		logger.Info("apagado_iniciado", slog.String("signal", "SIGINT/SIGTERM"))
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if shutdownErr := srv.Shutdown(shutdownCtx); shutdownErr != nil {
			logger.Error("error_en_graceful_shutdown", slog.String("error", shutdownErr.Error()))
			os.Exit(1)
		}
		logger.Info("servidor_detenido_correctamente")
	}
}
