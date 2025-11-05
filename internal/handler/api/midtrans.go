package api

import (
	"github.com/gofiber/fiber/v2"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/midtrans"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/pb"
)

type midtransHandleApi struct {
	pb.UnimplementedMidtransServiceServer
	client pb.MidtransServiceClient
}

func NewMidtransHandleApi(client pb.MidtransServiceClient, router *fiber.App) {
	api := &midtransHandleApi{
		client: client,
	}

	routerMidtrans := router.Group("/api/midtrans")

	routerMidtrans.Post("/", api.createTransaction)
}

func (h *midtransHandleApi) createTransaction(c *fiber.Ctx) error {
	var body midtrans.CreateMidtransRequest

	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	res, err := h.client.CreateTransaction(c.Context(), &pb.CreateMidtransRequest{
		GrossAmount: int32(body.GrossAmount),
		Name:        body.Name,
		Email:       body.Email,
		Phone:       body.Phone,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusInternalServerError,
		})
	}

	return c.Status(fiber.StatusOK).JSON(response.Response{
		Message:    "Transaction created successfully",
		StatusCode: fiber.StatusOK,
		Data:       res,
	})
}
