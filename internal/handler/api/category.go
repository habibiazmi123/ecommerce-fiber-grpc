package api

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/category"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/middleware"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/pb"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/minio"
)

type categoryHandleApi struct {
	pb.UnimplementedCategoryServiceServer
	client pb.CategoryServiceClient
	minio  minio.MyMinio
}

func NewCategoryHandleApi(client pb.CategoryServiceClient, minio minio.MyMinio, router *fiber.App) {
	api := &categoryHandleApi{
		client: client,
		minio:  minio,
	}

	routerCategory := router.Group("/api/category")

	routerCategory.Get("/", api.handleCategories)
	routerCategory.Get("/:id", api.handleCategory)
	routerCategory.Get("/slug/:slug", api.handleCategorySlug)

	routerCategory.Use(middleware.Protector())

	routerCategory.Post("/", api.handleCategoryCreate)
	routerCategory.Put("/:id", api.handleCategoryUpdate)
	routerCategory.Delete("/:id", api.handleCategoryDelete)

}

func (h *categoryHandleApi) handleCategories(c *fiber.Ctx) error {
	res, err := h.client.GetCategories(c.Context(), &pb.GetCategoriesRequest{})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.JSON(response.Response{
		Message:    "Retrieve categories successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Categories,
	})
}

func (h *categoryHandleApi) handleCategory(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	res, err := h.client.GetCategory(c.Context(), &pb.CategoryRequest{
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
		Message:    "Retrieve category successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Category,
	})
}

func (h *categoryHandleApi) handleCategorySlug(c *fiber.Ctx) error {
	slug := c.Params("slug")

	res, err := h.client.GetCategorySlug(c.Context(), &pb.CategorySlugRequest{
		Slug: slug,
	})

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.Status(fiber.StatusOK).JSON(response.Response{
		Message:    "Retrieve category successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Category,
	})
}

func (h *categoryHandleApi) handleCategoryCreate(c *fiber.Ctx) error {
	var body category.CreateCategoryRequest

	body.Name = c.FormValue("name")

	file, err := c.FormFile("image_category")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    "File not found " + err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	uploadedFile, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorMessage{
			Error:      true,
			Message:    "Failed to open uploaded file " + err.Error(),
			StatusCode: fiber.StatusInternalServerError,
		})
	}
	defer uploadedFile.Close()

	filePath, err := h.minio.UploadToMinio(uploadedFile, file, file.Filename, "categories")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(
			response.ErrorMessage{
				Error:      true,
				Message:    "Failed to upload file to Minio " + err.Error(),
				StatusCode: fiber.StatusInternalServerError,
			},
		)
	}
	body.FilePath = filePath

	if err := body.Validate(); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Messages:   err,
			StatusCode: fiber.StatusBadRequest,
		})
	}

	res, err := h.client.CreateCategory(c.Context(), &pb.CreateCategoryRequest{
		Name:     body.Name,
		FilePath: body.FilePath,
	})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.Status(fiber.StatusOK).JSON(response.Response{
		Message:    "Create category successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Category,
	})
}

func (h *categoryHandleApi) handleCategoryUpdate(c *fiber.Ctx) error {
	var body category.UpdateCategoryRequest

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

	file, err := c.FormFile("file")
	if err == nil && file != nil {
		uploadedFile, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorMessage{
				Error:      true,
				Message:    "Failed to open uploaded file " + err.Error(),
				StatusCode: fiber.StatusInternalServerError,
			})
		}
		defer uploadedFile.Close()

		filePath, err := h.minio.UploadToMinio(uploadedFile, file, file.Filename, "categories")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorMessage{
				Error:      true,
				Message:    "Failed to upload file to Minio " + err.Error(),
				StatusCode: fiber.StatusInternalServerError,
			})
		}

		body.FilePath = filePath
	}

	res, err := h.client.UpdateCategory(c.Context(), &pb.UpdateCategoryRequest{
		Id:       int64(id),
		Name:     body.Name,
		FilePath: body.FilePath,
	})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.Status(fiber.StatusOK).JSON(response.Response{
		Message:    "Update category successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Category,
	})
}

func (h *categoryHandleApi) handleCategoryDelete(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	res, err := h.client.DeleteCategory(c.Context(), &pb.CategoryRequest{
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
		Message:    "Delete category successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Success,
	})
}
