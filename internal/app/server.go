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
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/auth"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/database/postgres"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/dotenv"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/hashing"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/logger"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/midtrans"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/minio"
	"github.com/spf13/viper"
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

	token, err := auth.NewManager(viper.GetString("JWT_SECRET"))
	if err != nil {
		logger.Fatal("Failed to create a token", zap.Error(err))
	}

	hash := hashing.NewHashingPassword()

	repository := repository.NewRepository(conn)

	minioClient := minio.NewMyMinio()
	mapper := mapper.NewMapper(mapper.Deps{
		Minio: minioClient,
	})

	snapClient := midtrans.NewSnapClient()

	server := service.NewService(service.Deps{
		Repository: repository,
		Mapper:     *mapper,
		Minio:      *minioClient,
		Hashing:    *hash,
		Token:      token,
		Snap:       snapClient,
	})

	grpcServer := grpc.NewServer()

	handleCategory := gapi.NewCategoryHandleGrpc(server.Category)
	handleAuth := gapi.NewAuthHandlerGrpc(server.Auth)
	handleUser := gapi.NewUserHandleGrpc(server.User)
	handleProduct := gapi.NewProductHandleGrpc(server.Product)
	handleReview := gapi.NewReviewHandleGrpc(server.Review)
	handleOrder := gapi.NewOrderHandleGrpc(server.Order)
	handleMidtrans := gapi.NewMidtransHandleGrpc(server.Midtrans)

	pb.RegisterCategoryServiceServer(grpcServer, handleCategory)
	pb.RegisterAuthServiceServer(grpcServer, handleAuth)
	pb.RegisterUserServiceServer(grpcServer, handleUser)
	pb.RegisterProductServiceServer(grpcServer, handleProduct)
	pb.RegisterReviewServiceServer(grpcServer, handleReview)
	pb.RegisterOrderServiceServer(grpcServer, handleOrder)
	pb.RegisterMidtransServiceServer(grpcServer, handleMidtrans)

	logger.Info(fmt.Sprintf("Server running on port %d", *port))

	if err := grpcServer.Serve(lis); err != nil {
		logger.Fatal("Failed to serve", zap.Error(err))
	}
}
