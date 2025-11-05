package api

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/order"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/middleware"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/pb"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/auth"
	"google.golang.org/protobuf/types/known/emptypb"
)

type orderHandleApi struct {
	pb.UnimplementedOrderServiceServer
	client       pb.OrderServiceClient
	tokenManager auth.TokenManager
}

func NewOrderHandleApi(client pb.OrderServiceClient, tokenManager auth.TokenManager, router *fiber.App) {
	api := &orderHandleApi{
		client:       client,
		tokenManager: tokenManager,
	}

	routerOrder := router.Group("/api/order")

	routerOrder.Use(middleware.Protector())

	routerOrder.Get("/", api.handleOrders)
	routerOrder.Post("/", api.handleOrderCreate)
	routerOrder.Get("/order-by-user", api.handleOrdersByUserId)
	routerOrder.Get("/:id", api.handleOrder)
}

func (h *orderHandleApi) handleOrders(c *fiber.Ctx) error {
	res, err := h.client.GetOrders(c.Context(), &emptypb.Empty{})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.JSON(response.Response{
		Message:    "Orders retrieved successfully",
		StatusCode: fiber.StatusOK,
		Data:       res,
	})
}

func (h *orderHandleApi) handleOrderCreate(c *fiber.Ctx) error {
	authorization := c.Get("Authorization")

	us := authorization[7:]

	id, err := h.tokenManager.ValidateToken(us)

	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusUnauthorized,
		})
	}

	userId, err := strconv.Atoi(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	var req order.CreateOrderRequest

	req.UserID = uint(userId)
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	var cartItems []*pb.CartItemRequest

	for _, item := range req.CartItems {
		cartItems = append(cartItems, &pb.CartItemRequest{
			Name:     item.Name,
			Quantity: int32(item.Quantity),
			Price:    int32(item.Price),
		})
	}

	shippingAddressRequest := &pb.ShippingAddressRequest{
		Address:  req.ShippingAddress.Address,
		City:     req.ShippingAddress.City,
		Country:  req.ShippingAddress.Country,
		Province: req.ShippingAddress.Province,
	}

	res, err := h.client.CreateOrder(c.Context(), &pb.CreateOrderRequest{
		UserId:          int64(req.UserID),
		Name:            req.Name,
		Phone:           req.Phone,
		Courier:         req.Courier,
		ShippingMethod:  req.ShippingMethod,
		ShippingCost:    int32(req.ShippingCost),
		TotalProduct:    req.TotalProduct,
		TotalPrice:      req.TotalPrice,
		CartItems:       cartItems,
		ShippingAddress: shippingAddressRequest,
	})

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.JSON(response.Response{
		Message:    "Orders created successfully",
		StatusCode: fiber.StatusOK,
		Data:       res,
	})
}

func (h *orderHandleApi) handleOrdersByUserId(c *fiber.Ctx) error {
	authorization := c.Get("Authorization")

	us := authorization[7:]
	id, err := h.tokenManager.ValidateToken(us)

	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusUnauthorized,
		})
	}

	userId, err := strconv.Atoi(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	res, err := h.client.GetOrderUsers(c.Context(), &pb.OrderRequest{
		Id: int64(userId),
	})

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.JSON(response.Response{
		Message:    "Orders retrieved successfully",
		StatusCode: fiber.StatusOK,
		Data:       res,
	})
}

func (h *orderHandleApi) handleOrder(c *fiber.Ctx) error {
	orderIdStr := c.Params("id")
	orderId, err := strconv.Atoi(orderIdStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	res, err := h.client.GetOrder(c.Context(), &pb.OrderRequest{
		Id: int64(orderId),
	})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.JSON(response.Response{
		Message:    "Order retrieved successfully",
		StatusCode: fiber.StatusOK,
		Data:       res,
	})
}
