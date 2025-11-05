package api

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/auth"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/user"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/middleware"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/pb"
)

type userHandleApi struct {
	pb.UnimplementedUserServiceServer
	client pb.UserServiceClient
}

func NewUserHandleApi(client pb.UserServiceClient, router *fiber.App) {
	api := &userHandleApi{
		client: client,
	}

	routerUser := router.Group("/api/user")

	routerUser.Use(middleware.Protector())

	routerUser.Get("/", api.handleUsers)
	routerUser.Get("/:id", api.handleUser)
	routerUser.Post("/", api.handleUserCreate)
	routerUser.Put("/:id", api.handleUserUpdate)
	routerUser.Delete("/:id", api.handleUserDelete)

}

func (h *userHandleApi) handleUsers(c *fiber.Ctx) error {
	res, err := h.client.GetUsers(c.Context(), &pb.GetUsersRequest{})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.JSON(response.Response{
		Message:    "Retrieve users successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Users,
	})
}

func (h *userHandleApi) handleUser(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	res, err := h.client.GetUser(c.Context(), &pb.UserRequest{
		Id: int64(id),
	})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.JSON(response.Response{
		Message:    "Retrieve user successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.User,
	})
}

func (h *userHandleApi) handleUserCreate(c *fiber.Ctx) error {
	var body auth.RegisterRequest

	if err := body.Validate(); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Messages:   err,
			StatusCode: fiber.StatusBadRequest,
		})
	}

	res, err := h.client.CreateUser(c.Context(), &pb.CreateUserRequest{
		Name:     body.Name,
		Email:    body.Email,
		Password: body.Password,
	})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.Status(fiber.StatusOK).JSON(response.Response{
		Message:    "Create user successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.User,
	})
}

func (h *userHandleApi) handleUserUpdate(c *fiber.Ctx) error {
	var body user.UpdateUserRequest

	if err := body.Validate(); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Messages:   err,
			StatusCode: fiber.StatusBadRequest,
		})
	}

	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	res, err := h.client.UpdateUser(c.Context(), &pb.UpdateUserRequest{
		Id:       int64(id),
		Name:     body.Name,
		Email:    body.Email,
		Password: body.Password,
	})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.Status(fiber.StatusOK).JSON(response.Response{
		Message:    "Update user successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.User,
	})
}

func (h *userHandleApi) handleUserDelete(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	res, err := h.client.DeleteUser(c.Context(), &pb.UserRequest{
		Id: int64(id),
	})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.Status(fiber.StatusOK).JSON(response.Response{
		Message:    "Delete user successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Success,
	})
}
