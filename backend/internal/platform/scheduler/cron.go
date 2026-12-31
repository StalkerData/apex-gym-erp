package scheduler

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	cron *cron.Cron
	pool *pgxpool.Pool
}

func NewScheduler(pool *pgxpool.Pool) (*Scheduler, error) {
	loc, err := time.LoadLocation("America/Bogota")
	if err != nil {
		loc = time.FixedZone("America/Bogota", -5*3600)
	}

	c := cron.New(cron.WithLocation(loc))
	return &Scheduler{cron: c, pool: pool}, nil
}

func (s *Scheduler) Start() {
	_, _ = s.cron.AddFunc("1 0 * * *", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		_, err := s.pool.Exec(ctx, "SELECT procesar_tareas_diarias()")
		if err != nil {
			slog.Error("error_ejecutando_tareas_diarias_cron", slog.String("error", err.Error()))
		} else {
			slog.Info("tareas_diarias_cron_ejecutadas_exitosamente")
		}
	})

	s.cron.Start()
	slog.Info("scheduler_cron_iniciado")
}

func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
	slog.Info("scheduler_cron_detenido")
}
