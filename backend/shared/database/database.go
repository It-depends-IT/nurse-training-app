package database

import (
	"backend/shared/resilience"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type Options struct {
	StatementTimeout         time.Duration
	LockTimeout              time.Duration
	IdleInTransactionTimeout time.Duration
	ConnectTimeout           time.Duration
	StartupTimeout           time.Duration
	Host                     string
	ReadHost                 string
}

var ServiceOptions = Options{
	StatementTimeout:         15 * time.Second,
	LockTimeout:              5 * time.Second,
	IdleInTransactionTimeout: 60 * time.Second,
	ConnectTimeout:           5 * time.Second,
	StartupTimeout:           2 * time.Minute,
}

var MigrationOptions = Options{
	LockTimeout:    time.Minute,
	ConnectTimeout: 5 * time.Second,
	StartupTimeout: 2 * time.Minute,
}

func Connect(ctx context.Context, url string, logger *slog.Logger, opts Options) (*gorm.DB, error) {
	connConfig, err := pgx.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	applyOptions(connConfig, opts)
	if opts.Host != "" {
		connConfig = withHost(connConfig, opts.Host)
	}

	sqlDB := stdlib.OpenDB(*connConfig)
	configurePool(sqlDB)
	registerPool(sqlDB, "primary")

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		TranslateError:       true,
		DisableAutomaticPing: true,
		NowFunc:              func() time.Time { return time.Now().UTC() },
		Logger: gormlogger.NewSlogLogger(logger, gormlogger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  gormlogger.Warn,
			IgnoreRecordNotFoundError: true,
		}),
	})
	if err != nil {
		_ = sqlDB.Close()
		return nil, err
	}

	err = resilience.RetryStartup(ctx, logger, "database", opts.StartupTimeout, func(ctx context.Context) error {
		pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		return sqlDB.PingContext(pingCtx)
	})
	if err != nil {
		_ = sqlDB.Close()
		return nil, err
	}

	if opts.ReadHost != "" {
		if err := useReplica(ctx, db, sqlDB, connConfig, opts.ReadHost, logger); err != nil {
			_ = sqlDB.Close()
			return nil, fmt.Errorf("configure read replica: %w", err)
		}
	}

	return db, nil
}

const maxConns = 10

func configurePool(sqlDB *sql.DB) {
	sqlDB.SetMaxOpenConns(maxConns)
	sqlDB.SetMaxIdleConns(maxConns)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
}

func applyOptions(config *pgx.ConnConfig, opts Options) {
	if config.ConnectTimeout == 0 {
		config.ConnectTimeout = opts.ConnectTimeout
	}

	for name, value := range timeoutParams(opts) {
		if _, set := config.RuntimeParams[name]; set {
			continue
		}
		config.RuntimeParams[name] = value
	}
}

func timeoutParams(opts Options) map[string]string {
	return map[string]string{
		"statement_timeout":                   milliseconds(opts.StatementTimeout),
		"lock_timeout":                        milliseconds(opts.LockTimeout),
		"idle_in_transaction_session_timeout": milliseconds(opts.IdleInTransactionTimeout),
	}
}

func milliseconds(d time.Duration) string {
	return strconv.FormatInt(max(d.Milliseconds(), 0), 10)
}

func SetRoleDefaults(ctx context.Context, db *gorm.DB, opts Options) error {
	params := timeoutParams(opts)
	names := make([]string, 0, len(params))
	for name := range params {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		query := fmt.Sprintf("ALTER ROLE CURRENT_USER SET %s = %s", name, params[name])
		if err := db.WithContext(ctx).Exec(query).Error; err != nil {
			return fmt.Errorf("set %s: %w", name, err)
		}
	}
	return nil
}

func Close(db *gorm.DB) error {
	var replicaErr error
	if r, ok := db.Config.Plugins[replicaPluginName].(*replica); ok {
		replicaErr = r.close()
	}
	sqlDB, err := db.DB()
	if err != nil {
		return errors.Join(replicaErr, err)
	}
	return errors.Join(replicaErr, sqlDB.Close())
}

func Ping(ctx context.Context, db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}
