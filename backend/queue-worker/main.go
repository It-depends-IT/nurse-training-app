package main

import (
	"backend/queue-worker/consumers"
	"backend/queue-worker/mailer"
	"backend/queue-worker/repositories"
	"backend/queue-worker/services"
	"backend/shared/config"
	"backend/shared/database"
	"backend/shared/logging"
	"backend/shared/queue"
	"backend/shared/storage"
	"context"
	"errors"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

const serviceName = "queue-worker"

func main() {
	logger := logging.New(serviceName)

	cfg, err := config.Load()
	if err == nil {
		err = validate(cfg)
	}
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Connect(ctx, cfg.DatabaseURL, logger)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer database.Close(db)
	logger.Info("database connection established")

	mail, err := mailer.New(cfg.SMTP)
	if err != nil {
		logger.Error("failed to configure mailer", "error", err)
		os.Exit(1)
	}

	files, err := storage.New(ctx, cfg.S3)
	if err != nil {
		logger.Error("failed to configure storage", "error", err)
		os.Exit(1)
	}
	if err := files.EnsureBucket(ctx); err != nil {
		logger.Warn("failed to ensure storage bucket exists", "bucket", files.Bucket, "error", err)
	}

	certificateRepo := repositories.NewCertificateRepository(db)
	certificateService := services.NewCertificateService(certificateRepo, files, mail)
	certificateConsumer := consumers.NewCertificateConsumer(certificateService, logger)

	passwordResetRepo := repositories.NewPasswordResetRepository(db)
	passwordResetService := services.NewPasswordResetService(passwordResetRepo, mail)
	passwordResetConsumer := consumers.NewPasswordResetConsumer(passwordResetService, logger)

	// Each queue has its own consumer, so slow certificate PDFs don't delay password reset emails.
	var workers sync.WaitGroup
	workers.Go(func() {
		queue.Consume(ctx, cfg.RabbitMQURL, queue.CertificateQueue, certificateConsumer.HandleCertificate, logger)
	})
	workers.Go(func() {
		queue.Consume(ctx, cfg.RabbitMQURL, queue.PasswordResetQueue, passwordResetConsumer.HandlePasswordReset, logger)
	})
	workers.Wait()

	logger.Info("queue worker stopped")
}

func validate(cfg config.Config) error {
	switch {
	case cfg.RabbitMQURL == "":
		return errors.New("RABBITMQ_URL is not set")
	case cfg.SMTP.Host == "":
		return errors.New("SMTP_HOST is not set")
	case cfg.SMTP.From == "":
		return errors.New("SMTP_FROM is not set")
	}
	return nil
}
