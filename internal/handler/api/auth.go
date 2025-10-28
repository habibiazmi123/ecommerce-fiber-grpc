package api

import (
	"github.com/gofiber/fiber/v2"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/auth"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/pb"
)

type authHandlerApi struct {
	pb.UnimplementedAuthServiceServer
	client pb.AuthServiceClient
}

func NewAuthHandleApi(client pb.AuthServiceClient, router *fiber.App) {
	api := &authHandlerApi{
		client: client,
	}

	routerAuth := router.Group("/api/auth")

	routerAuth.Post("/login", api.handleLogin)
	routerAuth.Post("/register", api.handleRegister)
	routerAuth.Post("/refresh-token", api.handleRefreshToken)
}

func (h *authHandlerApi) handleRegister(c *fiber.Ctx) error {
	var body auth.RegisterRequest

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

	res, err := h.client.RegisterUser(c.Context(), &pb.RegisterRequest{
		Name:            body.Name,
		Email:           body.Email,
		Password:        body.Password,
		ConfirmPassword: body.ConfirmPassword,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusInternalServerError,
		})
	}

	return c.JSON(response.Response{
		Message:    "Success",
		StatusCode: fiber.StatusOK,
		Data:       res.User,
	})
}

func (h *authHandlerApi) handleLogin(c *fiber.Ctx) error {
	var body auth.LoginRequest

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

	res, err := h.client.LoginUser(c.Context(), &pb.LoginRequest{
		Email:    body.Email,
		Password: body.Password,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusInternalServerError,
		})
	}

	return c.JSON(response.Response{
		Message:    "Success",
		StatusCode: fiber.StatusOK,
		Data:       res,
	})
}

func (h *authHandlerApi) handleRefreshToken(c *fiber.Ctx) error {
	var body auth.RefreshTokenRequest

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

	res, err := h.client.RefreshToken(c.Context(), &pb.RefreshTokenRequest{
		RefreshToken: body.RefreshToken,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusInternalServerError,
		})
	}

	return c.JSON(response.Response{
		Message:    "Success",
		StatusCode: fiber.StatusOK,
		Data:       res,
	})
}
