package app

import (
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/handler/api"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/dotenv"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	addr = flag.String("addr", "localhost:50051", "the address tot connect to")
)

func RunClient() {
	flag.Parse()

	err := dotenv.Viper()
	if err != nil {
		logger.Error("Failed to load .env")
	}

	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Error("Failed to connect to server", zap.Error(err))
	}

	handler := api.NewHandlerApi(conn)

	go func() {
		if err := handler.Init().Listen(":3000"); err != nil {
			logger.Error("Failed server error", zap.Error(err))
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	logger.Info("Shutting down the server..")
	logger.Info("Server has been shut down gracefully")
}
