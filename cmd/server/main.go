package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fidelis27/secretaria-backend/internal/adapters/cronjob"
	"github.com/fidelis27/secretaria-backend/internal/adapters/httpserver"
	"github.com/fidelis27/secretaria-backend/internal/adapters/memoryjob"
	oidcverifier "github.com/fidelis27/secretaria-backend/internal/adapters/oidc"
	"github.com/fidelis27/secretaria-backend/internal/adapters/postgres"
	applicationbootstrap "github.com/fidelis27/secretaria-backend/internal/application/bootstrap"
	applicationenrollment "github.com/fidelis27/secretaria-backend/internal/application/enrollment"
	applicationevent "github.com/fidelis27/secretaria-backend/internal/application/event"
	applicationgroup "github.com/fidelis27/secretaria-backend/internal/application/group"
	"github.com/fidelis27/secretaria-backend/internal/application/health"
	applicationinstitution "github.com/fidelis27/secretaria-backend/internal/application/institution"
	applicationjob "github.com/fidelis27/secretaria-backend/internal/application/job"
	applicationstudent "github.com/fidelis27/secretaria-backend/internal/application/student"
	applicationuser "github.com/fidelis27/secretaria-backend/internal/application/user"
	"github.com/fidelis27/secretaria-backend/internal/domain/authorization"
	"github.com/fidelis27/secretaria-backend/internal/platform/config"
	"github.com/fidelis27/secretaria-backend/migrations"
)

func main() {
	appConfig, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}
	database, err := postgres.Open(appConfig)
	if err != nil {
		slog.Error("failed to open database", "error", err)
		os.Exit(1)
	}
	defer database.Close()
	if err := migrations.Apply(context.Background(), database.SQLDB()); err != nil {
		slog.Error("failed to apply database migrations", "error", err)
		os.Exit(1)
	}
	bootstrapService := applicationbootstrap.NewService(postgres.NewBootstrapRepository(database))
	if _, err := bootstrapService.EnsureFirstSuperAdmin(context.Background(), appConfig.BootstrapSuperAdminEmail); err != nil {
		slog.Error("failed to bootstrap first superadmin", "error", err)
		os.Exit(1)
	}

	address := fmt.Sprintf("0.0.0.0:%d", appConfig.Port)
	identityVerifier, err := oidcverifier.NewVerifier(context.Background(), appConfig.OIDCIssuer, appConfig.OIDCAudience)
	if err != nil {
		slog.Error("failed to initialize OIDC verifier", "error", err)
		os.Exit(1)
	}
	institutionRepository := postgres.NewInstitutionRepository(database)
	institutionService := applicationinstitution.NewService(institutionRepository)
	userRepository := postgres.NewUserRepository(database)
	userService := applicationuser.NewService(userRepository)
	studentRepository := postgres.NewStudentRepository(database)
	studentService := applicationstudent.NewService(studentRepository)
	enrollmentRepository := postgres.NewEnrollmentRepository(database)
	enrollmentService := applicationenrollment.NewService(enrollmentRepository)
	eventBus := applicationevent.NewBus()
	eventRepository := postgres.NewEventRepository(database)
	eventService := applicationevent.NewService(eventRepository, eventBus)
	membershipRepository := postgres.NewMemberGroupRepository(database)
	policy := authorization.NewPolicy(membershipRepository)
	groupRepository := postgres.NewGroupRepository(database)
	groupService := applicationgroup.NewService(groupRepository)
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	var jobQueue *memoryjob.Queue
	var jobScheduler *cronjob.Scheduler
	if appConfig.JobQueueEnabled {
		jobQueue = memoryjob.New(appConfig.JobQueueBuffer, appConfig.JobQueueWorkers)
		jobQueue.Register("demo.log", applicationjob.LogProcessor{})
		jobQueue.Start(context.Background())

		var err error
		jobScheduler, err = cronjob.New(appConfig.JobCronTimezone)
		if err != nil {
			jobQueue.Stop()
			slog.Error("failed to load job cron timezone", "timezone", appConfig.JobCronTimezone, "error", err)
			os.Exit(1)
		}
		if err := jobScheduler.Start(appConfig.JobCronSchedule, jobQueue); err != nil {
			jobQueue.Stop()
			slog.Error("failed to start job cron schedule", "schedule", appConfig.JobCronSchedule, "error", err)
			os.Exit(1)
		}
		slog.Info("memory job queue and cron scheduler started",
			"workers", appConfig.JobQueueWorkers,
			"buffer", appConfig.JobQueueBuffer,
			"schedule", appConfig.JobCronSchedule,
			"timezone", appConfig.JobCronTimezone,
		)
	}
	server := httpserver.New(address, health.NewService(database), institutionService, userService, studentService, enrollmentService, eventService, eventBus, groupService, policy, identityVerifier, appConfig.AuthRequireVerifiedEmail, appConfig.RateLimitPerMinute)
	slog.Info("server listening", "address", address)
	shutdownSignal, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if err != nil {
			slog.Error("server stopped unexpectedly", "error", err)
			if jobScheduler != nil {
				<-jobScheduler.Stop().Done()
			}
			if jobQueue != nil {
				jobQueue.Stop()
			}
			os.Exit(1)
		}
	case <-shutdownSignal.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil {
			slog.Error("graceful shutdown failed", "error", err)
			os.Exit(1)
		}
		if jobScheduler != nil {
			<-jobScheduler.Stop().Done()
		}
		if jobQueue != nil {
			jobQueue.Stop()
		}
		if err := <-serverErrors; err != nil {
			slog.Error("server stopped during shutdown", "error", err)
		}
	}
}
