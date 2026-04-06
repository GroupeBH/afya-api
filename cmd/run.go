package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/afya/afya-api/config"
	authmodule "github.com/afya/afya-api/internal/auth"
	"github.com/afya/afya-api/internal/chat"
	"github.com/afya/afya-api/internal/doctors"
	"github.com/afya/afya-api/internal/medical"
	"github.com/afya/afya-api/internal/notifications"
	"github.com/afya/afya-api/internal/patients"
	"github.com/afya/afya-api/internal/prescriptions"
	"github.com/afya/afya-api/internal/users"
	"github.com/afya/afya-api/middleware"
	"github.com/afya/afya-api/pkg/cache"
	"github.com/afya/afya-api/pkg/database"
	"github.com/afya/afya-api/pkg/response"
	"github.com/afya/afya-api/pkg/token"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger, err := buildLogger(cfg.App.Env)
	if err != nil {
		return fmt.Errorf("build logger: %w", err)
	}
	defer func() {
		_ = logger.Sync()
	}()

	setGinMode(cfg.App.Env)

	connectCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mongoClient, err := database.NewMongoClient(connectCtx, cfg.Mongo)
	if err != nil {
		return err
	}
	defer disconnectMongo(mongoClient, logger)

	redisClient, err := cache.NewRedisClient(cfg.Redis)
	if err != nil {
		return fmt.Errorf("create redis client: %w", err)
	}
	if err := redisClient.Ping(connectCtx).Err(); err != nil {
		return fmt.Errorf("ping redis: %w", err)
	}
	defer func() {
		_ = redisClient.Close()
	}()

	db := mongoClient.Database(cfg.Mongo.Database)

	userRepo, err := users.NewRepository(db)
	if err != nil {
		return err
	}

	patientRepo, err := patients.NewRepository(db)
	if err != nil {
		return err
	}

	doctorRepo, err := doctors.NewRepository(db)
	if err != nil {
		return err
	}

	medicalRepo, err := medical.NewRepository(db)
	if err != nil {
		return err
	}

	prescriptionRepo, err := prescriptions.NewRepository(db)
	if err != nil {
		return err
	}

	chatRepo, err := chat.NewRepository(db)
	if err != nil {
		return err
	}

	notificationRepo, err := notifications.NewRepository(db)
	if err != nil {
		return err
	}

	tokenManager := token.NewManager(cfg.JWT)
	notificationProvider, err := notifications.NewProvider(context.Background(), cfg.Notifications.FCM)
	if err != nil {
		return fmt.Errorf("initialize notifications provider: %w", err)
	}

	authService := authmodule.NewService(userRepo, tokenManager, redisClient)
	userService := users.NewService(userRepo)
	patientService := patients.NewService(patientRepo, userRepo, doctorRepo, redisClient, cfg.Cache.PatientTTL)
	doctorService := doctors.NewService(doctorRepo, userRepo, patientRepo)
	medicalService := medical.NewService(medicalRepo, patientRepo, doctorRepo)
	notificationService := notifications.NewService(notificationRepo, notificationProvider)
	prescriptionService := prescriptions.NewService(prescriptionRepo, patientRepo, doctorRepo, notificationService)
	chatService := chat.NewService(chatRepo, userRepo, patientRepo, doctorRepo, notificationService)

	authHandler := authmodule.NewHandler(authService)
	userHandler := users.NewHandler(userService)
	patientHandler := patients.NewHandler(patientService)
	doctorHandler := doctors.NewHandler(doctorService)
	medicalHandler := medical.NewHandler(medicalService)
	notificationHandler := notifications.NewHandler(notificationService)
	prescriptionHandler := prescriptions.NewHandler(prescriptionService)
	chatHandler := chat.NewHandler(chatService)

	authGuard := middleware.NewAuth(tokenManager, redisClient)
	authenticate := authGuard.Authenticate()

	router := gin.New()
	router.Use(
		gin.Recovery(),
		middleware.RequestID(),
		middleware.Logging(logger),
		middleware.RateLimit(redisClient, cfg.RateLimit.Requests, cfg.RateLimit.Window),
	)

	router.GET("/health", func(c *gin.Context) {
		response.Success(c, http.StatusOK, gin.H{
			"service": cfg.App.Name,
			"status":  "ok",
		})
	})

	api := router.Group("/api/v1")
	authmodule.RegisterRoutes(api, authHandler, authenticate)
	users.RegisterRoutes(api, userHandler, authenticate)
	patients.RegisterRoutes(api, patientHandler, authenticate)
	doctors.RegisterRoutes(api, doctorHandler, authenticate)
	medical.RegisterRoutes(api, medicalHandler, authenticate)
	notifications.RegisterRoutes(api, notificationHandler, authenticate)
	prescriptions.RegisterRoutes(api, prescriptionHandler, authenticate)
	chat.RegisterRoutes(api, chatHandler, authenticate)

	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("starting http server", zap.String("addr", server.Addr), zap.String("env", cfg.App.Env))
		errCh <- server.ListenAndServe()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("http server: %w", err)
		}
		return nil
	case sig := <-sigCh:
		logger.Info("shutdown signal received", zap.String("signal", sig.String()))
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown http server: %w", err)
	}

	logger.Info("server stopped gracefully")

	return nil
}

func setGinMode(env string) {
	if strings.EqualFold(env, "production") {
		gin.SetMode(gin.ReleaseMode)
		return
	}

	gin.SetMode(gin.DebugMode)
}

func buildLogger(env string) (*zap.Logger, error) {
	if strings.EqualFold(env, "production") {
		cfg := zap.NewProductionConfig()
		return cfg.Build()
	}

	cfg := zap.NewDevelopmentConfig()
	return cfg.Build()
}

func disconnectMongo(client *mongo.Client, logger *zap.Logger) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Disconnect(ctx); err != nil {
		logger.Error("failed to disconnect mongo", zap.Error(err))
	}
}
