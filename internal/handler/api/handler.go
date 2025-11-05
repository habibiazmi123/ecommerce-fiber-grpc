package api

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/pb"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/auth"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/minio"
	"google.golang.org/grpc"
)

type HandlerApi struct {
	tokenManager auth.TokenManager
	minio        minio.MyMinio
	auth         pb.AuthServiceClient
	user         pb.UserServiceClient
	category     pb.CategoryServiceClient
	product      pb.ProductServiceClient
	order        pb.OrderServiceClient
	midtrans     pb.MidtransServiceClient
	// rajaongkir   pb.RajaOngkirServiceClient
	review pb.ReviewServiceClient
	// slider       pb.SliderServiceClient
}

func NewHandlerApi(conn *grpc.ClientConn, token auth.TokenManager) *HandlerApi {
	clientAuth := pb.NewAuthServiceClient(conn)
	clientUser := pb.NewUserServiceClient(conn)
	clientCategory := pb.NewCategoryServiceClient(conn)
	clientProduct := pb.NewProductServiceClient(conn)
	clientOrder := pb.NewOrderServiceClient(conn)
	clientMidtrans := pb.NewMidtransServiceClient(conn)
	// clientRajaongkir := pb.NewRajaOngkirServiceClient(conn)
	clientReview := pb.NewReviewServiceClient(conn)
	// clientSlider := pb.NewSliderServiceClient(conn)

	myMinio := minio.NewMyMinio()

	return &HandlerApi{
		tokenManager: token,
		auth:         clientAuth,
		user:         clientUser,
		category:     clientCategory,
		product:      clientProduct,
		order:        clientOrder,
		minio:        *myMinio,
		midtrans:     clientMidtrans,
		// rajaongkir:   clientRajaongkir,
		review: clientReview,
		// slider:       clientSlider,
	}
}

func (h *HandlerApi) Init() *fiber.App {
	router := fiber.New(fiber.Config{
		AppName: "E-Commerce Fiber GRPC",
	})

	router.Use(requestid.New())
	router.Use(logger.New(
		logger.Config{
			Format: "${cyan}[${time}] " +
				"${white}${pid} " +
				"${magenta}${ip} " +
				"${blue}[${method}] ${white}${path} " +
				"→ ${yellow}${status} " +
				"${red}${latency} " +
				"UA:${white}${ua} " +
				"ReqID:${green}${locals:requestid}\n",
			TimeFormat: "2006-01-02 15:04:05",
			TimeZone:   "Asia/Jakarta",
		},
	))
	router.Use(cors.New())

	router.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello World")
	})

	h.initApi(router)

	return router
}

func (h *HandlerApi) initApi(router *fiber.App) {
	NewAuthHandleApi(h.auth, router)
	NewUserHandleApi(h.user, router)
	NewCategoryHandleApi(h.category, h.minio, router)
	NewProductHandleApi(h.product, h.minio, router)
	NewOrderHandleApi(h.order, h.tokenManager, router)
	NewMidtransHandleApi(h.midtrans, router)
	// NewRajaOngkirHandleApi(h.rajaongkir, router)
	NewReviewHandleApi(h.review, router)
	// NewSliderHandleApi(h.slider, h.cloudinary, router)
}
