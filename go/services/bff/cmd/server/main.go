package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"

	"github.com/kajirita2002/sns/go/services/bff/config"
	"github.com/kajirita2002/sns/go/services/bff/graph/generated"
	"github.com/kajirita2002/sns/go/services/bff/graph/resolver"
	grpcclient "github.com/kajirita2002/sns/go/services/bff/infrastructure/grpc"
	"github.com/kajirita2002/sns/go/services/bff/infrastructure/middleware"
	"github.com/kajirita2002/sns/go/services/bff/interface/dataloader"
	"github.com/kajirita2002/sns/go/services/bff/usecase"
	postpb "github.com/kajirita2002/sns/protogo/post/v1"
	userpb "github.com/kajirita2002/sns/protogo/user/v1"
)

func main() {
	// Initialize logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize gRPC clients
	tlsConfig := &tls.Config{
		// Configure TLS settings
		// In production, load proper certificates
		InsecureSkipVerify: cfg.Environment == "development",
	}

	clientFactory, err := grpcclient.NewClientFactory(
		ctx,
		cfg.UserServiceAddr,
		cfg.PostServiceAddr,
		tlsConfig,
	)
	if err != nil {
		logger.Error("Failed to create gRPC client factory", "error", err)
		os.Exit(1)
	}
	defer clientFactory.Close()

	// Create service clients
	userClient := userpb.NewUserServiceClient(clientFactory.GetUserConnection())
	postClient := postpb.NewPostServiceClient(clientFactory.GetPostConnection())

	// Initialize DataLoader factory
	loaderFactory := dataloader.NewLoaderFactory(userClient, postClient)

	// Initialize use cases
	userUsecase := usecase.NewUserUsecase(userClient)
	postUsecase := usecase.NewPostUsecase(postClient)

	// Initialize GraphQL resolver
	graphResolver := resolver.NewResolver(
		userUsecase,
		postUsecase,
		userClient,
		postClient,
		loaderFactory,
	)

	// Create GraphQL server
	srv := createGraphQLServer(cfg, graphResolver, logger)

	// Setup HTTP server
	mux := http.NewServeMux()

	// GraphQL playground (only in development)
	if cfg.Environment == "development" {
		mux.Handle("/", playground.Handler("GraphQL Playground", "/query"))
	}

	// GraphQL endpoint with middlewares
	mux.Handle("/query", applyMiddlewares(srv, loaderFactory, logger))

	// Health check endpoint
	mux.HandleFunc("/health", healthCheckHandler)

	// Create HTTP server
	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in goroutine
	go func() {
		logger.Info("Starting BFF server",
			"port", cfg.Port,
			"environment", cfg.Environment,
		)

		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Failed to start server", "error", err)
			cancel()
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	// Graceful shutdown
	logger.Info("Shutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("Failed to gracefully shutdown server", "error", err)
	}

	logger.Info("Server stopped")
}

func createGraphQLServer(cfg *config.Config, resolver *resolver.Resolver, logger *slog.Logger) *handler.Server {
	graphConfig := generated.Config{
		Resolvers: resolver,
		Directives: generated.DirectiveRoot{
			Auth:    middleware.NewAuthDirective(),
			HasRole: middleware.NewHasRoleDirective(),
		},
	}

	srv := handler.NewDefaultServer(generated.NewExecutableSchema(graphConfig))

	// Configure transports
	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})
	srv.AddTransport(transport.MultipartForm{
		MaxUploadSize: 10 * 1024 * 1024, // 10MB
		MaxMemory:     20 * 1024 * 1024, // 20MB
	})

	// WebSocket support for subscriptions
	srv.AddTransport(transport.Websocket{
		KeepAlivePingInterval: 10 * time.Second,
		InitFunc: func(ctx context.Context, initPayload transport.InitPayload) (context.Context, error) {
			// Extract auth token from init payload
			if token, ok := initPayload["authToken"].(string); ok {
				// Validate token and add user info to context
				// For now, just add the token to context
				ctx = context.WithValue(ctx, "authToken", token)
			}
			return ctx, nil
		},
	})

	// Server-Sent Events support
	srv.AddTransport(transport.SSE{})

	// Query complexity limit
	srv.Use(extension.FixedComplexityLimit(cfg.MaxQueryComplexity))

	// Automatic Persisted Queries
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New(100),
	})

	// Query cache
	srv.SetQueryCache(lru.New(1000))

	// Error presenter
	srv.SetErrorPresenter(middleware.ErrorPresenter(logger))

	// Panic recovery
	srv.SetRecoverFunc(middleware.PanicRecoverer(logger))

	// Introspection (only in development)
	if cfg.Environment == "development" {
		srv.Use(extension.Introspection{})
	}

	// Add observability
	obs, err := middleware.NewObservabilityMiddleware(logger)
	if err != nil {
		logger.Error("Failed to create observability middleware", "error", err)
	} else {
		obs.AroundOperations(srv)
		obs.AroundFields(srv)
	}

	return srv
}

func applyMiddlewares(handler http.Handler, loaderFactory *dataloader.LoaderFactory, logger *slog.Logger) http.Handler {
	// Apply middlewares in reverse order (last applied is executed first)

	// DataLoader middleware (must be per-request)
	handler = dataLoaderMiddleware(loaderFactory, handler)

	// Authentication middleware
	handler = middleware.AuthMiddleware(handler)

	// Correlation ID middleware
	handler = middleware.CorrelationIDMiddleware(handler)

	// Request ID middleware
	handler = middleware.RequestIDMiddleware(handler)

	// Timeout middleware
	handler = middleware.TimeoutMiddleware(30 * time.Second)(handler)

	// Logging middleware
	handler = middleware.LoggingMiddleware(logger)(handler)

	// CORS middleware (configure based on environment)
	handler = corsMiddleware(handler)

	return handler
}

func dataLoaderMiddleware(factory *dataloader.LoaderFactory, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Create new loaders for this request
		loaders := factory.NewLoaders()
		ctx := dataloader.WithLoaders(r.Context(), loaders)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Configure CORS based on environment
		// In production, be more restrictive
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID, X-Correlation-ID")
		w.Header().Set("Access-Control-Max-Age", "3600")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy"}`))
}
