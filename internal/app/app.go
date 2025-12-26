// Package app configures and runs application.
package app

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/evrone/go-clean-template/config"
	"github.com/evrone/go-clean-template/internal/controller/restapi"
	"github.com/evrone/go-clean-template/internal/repo/persistent"
	"github.com/evrone/go-clean-template/internal/repo/webapi"
	"github.com/evrone/go-clean-template/internal/usecase/translation"
	"github.com/evrone/go-clean-template/pkg/httpserver"
	"github.com/evrone/go-clean-template/pkg/logger"
	"github.com/evrone/go-clean-template/pkg/mysql"
)

// Run creates objects via constructors.
func Run(cfg *config.Config) { //nolint: gocyclo,cyclop,funlen,gocritic,nolintlint
	l := logger.New(cfg.Log.Level)

	// Repository
	ms, err := mysql.New(cfg.MySql.URL, mysql.MaxPoolSize(cfg.MySql.PoolMax))
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - mysql.New: %w", err))
	}
	defer ms.Close()

	// Use-Case
	translationUseCase := translation.New(
		persistent.New(ms),
		webapi.New(),
	)

	// RabbitMQ RPC Server
	//rmqRouter := amqprpc.NewRouter(translationUseCase, l)
	//
	//rmqServer, err := rmqRPCServer.New(cfg.RMQ.URL, cfg.RMQ.ServerExchange, rmqRouter, l)
	//if err != nil {
	//	l.Fatal(fmt.Errorf("app - Run - rmqServer - server.New: %w", err))
	//}

	// NATS RPC Server
	//natsRouter := natsrpc.NewRouter(translationUseCase, l)
	//
	//natsServer, err := natsRPCServer.New(cfg.NATS.URL, cfg.NATS.ServerExchange, natsRouter, l)
	//if err != nil {
	//	l.Fatal(fmt.Errorf("app - Run - natsServer - server.New: %w", err))
	//}
	//
	//// gRPC Server
	//grpcServer := grpcserver.New(l, grpcserver.Port(cfg.GRPC.Port))
	//grpc.NewRouter(grpcServer.App, translationUseCase, l)

	// HTTP Server
	httpServer := httpserver.New(l,
		httpserver.Port(cfg.HTTP.Port),
		httpserver.MetricsPort(cfg.HTTP.MetricsPort),
		httpserver.Prefork(cfg.HTTP.UsePreforkMode))
	restapi.NewRouter(httpServer.App, cfg, translationUseCase, l)

	// Start servers
	// rmqServer.Start()
	// natsServer.Start()
	// grpcServer.Start()
	httpServer.Start()

	// Waiting signal
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	select {
	case s := <-interrupt:
		l.Info("app - Run - signal: %s", s.String())
	case err = <-httpServer.Notify():
		l.Error(fmt.Errorf("app - Run - httpServer.Notify: %w", err))
		// case err = <-grpcServer.Notify():
		//	 l.Error(fmt.Errorf("app - Run - grpcServer.Notify: %w", err))
		// case err = <-rmqServer.Notify():
		//	 l.Error(fmt.Errorf("app - Run - rmqServer.Notify: %w", err))
		// case err = <-natsServer.Notify():
		// 	l.Error(fmt.Errorf("app - Run - natsServer.Notify: %w", err))
	}

	// Shutdown
	err = httpServer.Shutdown()
	if err != nil {
		l.Error(fmt.Errorf("app - Run - httpServer.Shutdown: %w", err))
	}

	// err = grpcServer.Shutdown()
	// if err != nil {
	// 	 l.Error(fmt.Errorf("app - Run - grpcServer.Shutdown: %w", err))
	// }
	//
	// err = rmqServer.Shutdown()
	// if err != nil {
	//	 l.Error(fmt.Errorf("app - Run - rmqServer.Shutdown: %w", err))
	// }
	//
	// err = natsServer.Shutdown()
	// if err != nil {
	//	 l.Error(fmt.Errorf("app - Run - natsServer.Shutdown: %w", err))
	// }
}
