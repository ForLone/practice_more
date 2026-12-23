package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	core_config "github.com/ForLone/practice_more/internal/core/config"
	core_logger "github.com/ForLone/practice_more/internal/core/logger"
	core_pgx_pool "github.com/ForLone/practice_more/internal/core/repository/postgres/pool/pgx"
	core_http_middleware "github.com/ForLone/practice_more/internal/core/transport/http/middleware"
	core_http_server "github.com/ForLone/practice_more/internal/core/transport/http/server"
	statistics_postgres_repository "github.com/ForLone/practice_more/internal/features/statistics/repository/postgres"
	statistics_service "github.com/ForLone/practice_more/internal/features/statistics/service"
	statistics_transport_http "github.com/ForLone/practice_more/internal/features/statistics/transport/http"
	postgres_tasks_repository "github.com/ForLone/practice_more/internal/features/tasks/repository/postgres"
	tasks_service "github.com/ForLone/practice_more/internal/features/tasks/service"
	tasks_transport_http "github.com/ForLone/practice_more/internal/features/tasks/transport/http"
	users_postgres_repository "github.com/ForLone/practice_more/internal/features/users/repository/postgres"
	users_service "github.com/ForLone/practice_more/internal/features/users/service"
	users_transport_http "github.com/ForLone/practice_more/internal/features/users/transport/http"
	"go.uber.org/zap"
)


func main() {
	cfg := core_config.NewConfigMust()
	time.Local = cfg.Timezone

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	logger, err := core_logger.NewLogger(
		core_logger.NewConfigMust(),
	)
	if err != nil{
		fmt.Println("failed to init application logger: ", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Debug("application time zone", zap.Any("zone", cfg.Timezone))
	logger.Debug("initializing postgres connection pool")

	pool, err := core_pgx_pool.NewConnPool(
		core_pgx_pool.NewConfigMust(), 
		ctx,
	)
	if err != nil{
		logger.Fatal("failed to init postgres conn pool", zap.Error(err))
	}
	defer pool.Close()

	logger.Debug("initializing feature", zap.String("feature", "users"))

	usersRepository := users_postgres_repository.NewUsersRepository(pool)
	usersService := users_service.NewUsersService(usersRepository)
	usersTransportHTTP := users_transport_http.NewUsersHttpHandler(usersService)

	logger.Debug("initializing feature", zap.String("feature", "tasks"))
	tasksRepository := postgres_tasks_repository.NewTasksRepository(pool)
	tasksService := tasks_service.NewTasksService(tasksRepository)
	tasksTransportHTTP := tasks_transport_http.NewTasksHTTPHandler(&tasksService)
	logger.Debug("initializing feature", zap.String("feature", "statistics"))
	statisticsRepository := statistics_postgres_repository.NewStatisticsRepository(pool)
	statisticsService := statistics_service.NewStattisticsService(statisticsRepository)
	statisticsTransportHTTP := statistics_transport_http.NewStatisticsHTTPHandler(statisticsService)

	logger.Debug("initializing HTTP server")

	httpServer := core_http_server.NewHTTPServer(
		core_http_server.NewConfigMust(),
		logger,
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Trace(),
		core_http_middleware.Panic(),
	)
	apiVersionRouterV1 := core_http_server.NewApiVersion(core_http_server.ApiVersion1)
	apiVersionRouterV1.RegisterRoutes(usersTransportHTTP.Routes()...)
	apiVersionRouterV1.RegisterRoutes(tasksTransportHTTP.Routes()...)
	apiVersionRouterV1.RegisterRoutes(statisticsTransportHTTP.Routes()...)
	
	httpServer.RegisterAPIRouters(apiVersionRouterV1)

	if err := httpServer.Run(ctx); err != nil{
		logger.Error("HTTP server run err: %w", zap.Error(err))
	}

	
}
