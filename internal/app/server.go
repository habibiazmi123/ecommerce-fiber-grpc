package app

import (
	"flag"
	"fmt"
	"net"

	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/handler/gapi"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/mapper"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/pb"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/repository"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/service"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/database/postgres"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/dotenv"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/logger"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/minio"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

var (
	port = flag.Int("port", 50051, "gRPC server port")
)

func RunServer() {
	flag.Parse()

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		logger.Fatal("Failed to listen", zap.Error(err))
	}

	err = dotenv.Viper()
	if err != nil {
		logger.Fatal("Failed to load .env file", zap.Error(err))
	}

	conn, err := postgres.NewClient()
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}

	repository := repository.NewRepository(conn)

	minioClient := minio.NewMyMinio()
	mapper := mapper.NewMapper(mapper.Deps{
		Minio: minioClient,
	})

	server := service.NewService(service.Deps{
		Repository: repository,
		Mapper:     *mapper,
		Minio:      *minioClient,
	})

	grpcServer := grpc.NewServer()

	handleCategory := gapi.NewCategoryHandleGrpc(server.Category)

	pb.RegisterCategoryServiceServer(grpcServer, handleCategory)

	logger.Info(fmt.Sprintf("Server running on port %d", *port))

	if err := grpcServer.Serve(lis); err != nil {
		logger.Fatal("Failed to serve", zap.Error(err))
	}
}
