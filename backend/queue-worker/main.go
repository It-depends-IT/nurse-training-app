package main

import (
	"backend/queue-worker/consumers"
	"backend/queue-worker/mailer"
	"backend/queue-worker/repositories"
	"backend/queue-worker/services"
	"backend/shared/audit"
	"backend/shared/cache"
	"backend/shared/config"
	"backend/shared/database"
	"backend/shared/logging"
	"backend/shared/metrics"
	"backend/shared/queue"
	"backend/shared/resilience"
	"backend/shared/storage"
	"context"
	"errors"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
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

	metrics.Serve(ctx, serviceName, cfg.MetricsPort, logger)

	db, err := database.Connect(ctx, cfg.DatabaseURL, logger, database.ServiceOptions)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer database.Close(db)
	logger.Info("database connection established")

	if err := audit.Register(db, serviceName); err != nil {
		logger.Error("failed to register audit logs", "error", err)
		os.Exit(1)
	}

	shared, err := cache.New(cfg.ValkeyURL, logger)
	if err != nil {
		logger.Error("failed to configure cache", "error", err)
		os.Exit(1)
	}
	defer shared.Close()

	mail, err := mailer.New(cfg.SMTP, logger)
	if err != nil {
		logger.Error("failed to configure mailer", "error", err)
		os.Exit(1)
	}

	files, err := storage.New(ctx, cfg.S3, logger)
	if err != nil {
		logger.Error("failed to configure storage", "error", err)
		os.Exit(1)
	}
	err = resilience.RetryStartup(ctx, logger, "s3", time.Minute, files.EnsureBucket)
	if err != nil {
		logger.Warn("failed to ensure storage bucket exists", "bucket", files.Bucket, "error", err)
	}

	logos, err := storage.NewCDNReader(ctx, cfg.CDN, logger)
	if err != nil {
		logger.Error("failed to configure cdn", "error", err)
		os.Exit(1)
	}

	publisher := queue.NewPublisher(cfg.RabbitMQURL, logger)
	defer publisher.Close()

	databaseGuard := services.NewDatabaseGuard(logger)

	certificateRepo := repositories.NewCertificateRepository(db)
	brandingRepo := repositories.NewCompanyBrandingRepository(db)
	branding := services.NewBrandingLoader(brandingRepo, logos, logger, databaseGuard)
	certificateService := services.NewCertificateService(certificateRepo, branding, files, mail, logger, databaseGuard)
	certificateService.Cache = shared
	certificateConsumer := consumers.NewCertificateConsumer(certificateService, logger)

	userCaseProgressRepo := repositories.NewUserCaseProgressRepository(db)
	certificateExpirer := services.NewCertificateExpirer(userCaseProgressRepo, shared, databaseGuard, logger)

	passwordResetRepo := repositories.NewPasswordResetRepository(db)
	passwordResetService := services.NewPasswordResetService(passwordResetRepo, mail, branding, databaseGuard)
	passwordResetConsumer := consumers.NewPasswordResetConsumer(passwordResetService, logger)

	emailVerificationRepo := repositories.NewEmailVerificationRepository(db)
	emailVerificationService := services.NewEmailVerificationService(emailVerificationRepo, mail, branding, databaseGuard)
	emailVerificationConsumer := consumers.NewEmailVerificationConsumer(emailVerificationService, logger)

	courseReminderRepo := repositories.NewCourseReminderRepository(db)
	courseReminderService := services.NewCourseReminderService(courseReminderRepo, mail, branding, cfg.FrontendURL, databaseGuard)
	courseReminderConsumer := consumers.NewCourseReminderConsumer(courseReminderService, logger)
	courseReminderOutbox := services.CourseReminderOutbox{Repo: courseReminderRepo, Publisher: publisher}
	courseReminderScheduler := services.NewCourseReminderScheduler(
		courseReminderRepo, courseReminderOutbox, cfg.CourseReminderCheckInterval, databaseGuard, logger)

	auditLogRepo := repositories.NewAuditLogRepository(db)
	auditLogPruner := services.NewAuditLogPruner(auditLogRepo, cfg.AuditLogRetentionMonths, databaseGuard, logger)

	reconciler := services.NewReconciler(logger)
	services.Watch(reconciler, queue.CertificateQueue, services.CertificateOutbox{Repo: certificateRepo, Publisher: publisher})
	services.Watch(reconciler, queue.PasswordResetQueue, services.PasswordResetOutbox{Repo: passwordResetRepo, Publisher: publisher})
	services.Watch(reconciler, queue.EmailVerificationQueue, services.EmailVerificationOutbox{Repo: emailVerificationRepo, Publisher: publisher})
	services.Watch(reconciler, queue.CourseReminderQueue, courseReminderOutbox)

	var workers sync.WaitGroup
	workers.Go(func() { reconciler.Run(ctx) })
	workers.Go(func() { courseReminderScheduler.Run(ctx) })
	workers.Go(func() { auditLogPruner.Run(ctx) })
	workers.Go(func() { certificateExpirer.Run(ctx) })
	workers.Go(func() {
		queue.Consume(ctx, cfg.RabbitMQURL, queue.CertificateQueue, certificateConsumer.HandleCertificate, logger)
	})
	workers.Go(func() {
		queue.Consume(ctx, cfg.RabbitMQURL, queue.PasswordResetQueue, passwordResetConsumer.HandlePasswordReset, logger)
	})
	workers.Go(func() {
		queue.Consume(ctx, cfg.RabbitMQURL, queue.EmailVerificationQueue, emailVerificationConsumer.HandleEmailVerification, logger)
	})
	workers.Go(func() {
		queue.Consume(ctx, cfg.RabbitMQURL, queue.CourseReminderQueue, courseReminderConsumer.HandleCourseReminder, logger)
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
