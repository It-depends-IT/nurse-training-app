package database

import (
	"context"
	"database/sql"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

const (
	replicaPluginName    = "database:replica"
	replicaCheckInterval = 2 * time.Second
	replicaCheckTimeout  = time.Second
)

type replica struct {
	db     *sql.DB
	up     atomic.Bool
	cancel context.CancelFunc
	done   chan struct{}
	logger *slog.Logger
}

func (r *replica) Name() string { return replicaPluginName }

func (r *replica) Initialize(*gorm.DB) error { return nil }

func useReplica(ctx context.Context, db *gorm.DB, primary *sql.DB, primaryConfig *pgx.ConnConfig, host string, logger *slog.Logger) error {
	r := &replica{
		db:     stdlib.OpenDB(*replicaConfig(primaryConfig, host)),
		done:   make(chan struct{}),
		logger: logger.With("replica", host),
	}
	configurePool(r.db)

	err := db.Use(dbresolver.Register(dbresolver.Config{
		Replicas: []gorm.Dialector{
			postgres.New(postgres.Config{Conn: r.db}),
			postgres.New(postgres.Config{Conn: primary}),
		},
		Policy: dbresolver.PolicyFunc(r.resolve),
	}))
	if err == nil {
		err = db.Use(r)
	}
	if err != nil {
		_ = r.db.Close()
		return err
	}

	r.up.Store(r.check(ctx) == nil)
	setReplicaUp(r.up.Load())
	registerPool(r.db, "replica")
	if r.up.Load() {
		r.logger.Info("database replica connection established")
	} else {
		r.logger.Warn("database replica unavailable, reading from the primary")
	}

	monitorCtx, cancel := context.WithCancel(ctx)
	r.cancel = cancel
	go r.monitor(monitorCtx)

	return nil
}

func (r *replica) resolve(pools []gorm.ConnPool) gorm.ConnPool {
	if r.up.Load() {
		return pools[0]
	}
	return pools[1]
}

func (r *replica) monitor(ctx context.Context) {
	defer close(r.done)

	ticker := time.NewTicker(replicaCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}

		err := r.check(ctx)
		if ctx.Err() != nil {
			return
		}
		up := err == nil
		if r.up.Swap(up) == up {
			continue
		}
		setReplicaUp(up)
		if up {
			r.logger.Info("database replica available again, reading from it")
		} else {
			r.logger.Warn("database replica unavailable, reading from the primary", "error", err)
		}
	}
}

func (r *replica) check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, replicaCheckTimeout)
	defer cancel()
	return r.db.PingContext(ctx)
}

func (r *replica) close() error {
	r.cancel()
	<-r.done
	return r.db.Close()
}

func replicaConfig(primary *pgx.ConnConfig, host string) *pgx.ConnConfig {
	config := primary.Copy()
	config.Host = host
	if config.TLSConfig != nil && config.TLSConfig.ServerName != "" {
		config.TLSConfig.ServerName = host
	}
	for _, fallback := range config.Fallbacks {
		fallback.Host = host
		if fallback.TLSConfig != nil && fallback.TLSConfig.ServerName != "" {
			fallback.TLSConfig.ServerName = host
		}
	}
	return config
}

func Primary(db *gorm.DB) *gorm.DB {
	return db.Clauses(dbresolver.Write)
}
