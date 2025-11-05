package api

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/review"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/pb"
)

type reviewHandleApi struct {
	pb.UnimplementedReviewServiceServer
	client pb.ReviewServiceClient
}

func NewReviewHandleApi(client pb.ReviewServiceClient, router *fiber.App) {
	api := &reviewHandleApi{
		client: client,
	}

	routerReview := router.Group("/api/review")

	routerReview.Get("/", api.handleReviews)
	routerReview.Get("/:id", api.handleReview)
	routerReview.Post("/", api.handleReviewCreate)
}

func (h *reviewHandleApi) handleReviews(c *fiber.Ctx) error {
	res, err := h.client.GetReviews(c.Context(), &pb.GetReviewsRequest{})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.JSON(response.Response{
		Message:    "Retrieve reviews successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Reviews,
	})
}

func (h *reviewHandleApi) handleReview(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	res, err := h.client.GetReview(c.Context(), &pb.ReviewRequest{
		Id: int32(id),
	})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.JSON(response.Response{
		Message:    "Retrieve review successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Review,
	})
}

func (h *reviewHandleApi) handleReviewCreate(c *fiber.Ctx) error {
	var body review.CreateReviewRequest

	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	if err := body.Validate(); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Messages:   err,
			StatusCode: fiber.StatusBadRequest,
		})
	}

	res, err := h.client.CreateReview(c.Context(), &pb.CreateReviewRequest{
		UserId:    int32(body.UserID),
		ProductId: int32(body.ProductID),
		Rating:    int32(body.Rating),
		Comment:   body.Comment,
	})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.Status(fiber.StatusOK).JSON(response.Response{
		Message:    "Create review successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Review,
	})
}
