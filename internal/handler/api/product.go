package api

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/product"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/middleware"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/pb"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/minio"
)

type productHandleApi struct {
	pb.UnimplementedProductServiceServer
	client pb.ProductServiceClient
	minio  minio.MyMinio
}

func NewProductHandleApi(client pb.ProductServiceClient, minio minio.MyMinio, router *fiber.App) {
	api := &productHandleApi{
		client: client,
		minio:  minio,
	}

	routerProduct := router.Group("/api/product")

	routerProduct.Get("/", api.handleProducts)
	routerProduct.Get("/s/:slug", api.handleProductSlug)
	routerProduct.Get("/:id", api.handleProduct)

	routerProduct.Use(middleware.Protector())

	routerProduct.Post("/", api.handleProductCreate)
	routerProduct.Put("/:id", api.handleProductUpdate)
	routerProduct.Delete("/:id", api.handleProductDelete)

}

func (h *productHandleApi) handleProducts(c *fiber.Ctx) error {
	res, err := h.client.GetProducts(c.Context(), &pb.GetProductsRequest{})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.JSON(response.Response{
		Message:    "Retrieve products successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Products,
	})
}

func (h *productHandleApi) handleProduct(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	res, err := h.client.GetProduct(c.Context(), &pb.ProductRequest{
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
		Message:    "Retrieve product successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Product,
	})
}

func (h *productHandleApi) handleProductSlug(c *fiber.Ctx) error {
	slug := c.Params("slug")

	res, err := h.client.GetProductSlug(c.Context(), &pb.ProductSlugRequest{
		Slug: slug,
	})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.JSON(response.Response{
		Message:    "Retrieve product successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Product,
	})
}

func (h *productHandleApi) handleProductCreate(c *fiber.Ctx) error {
	var body product.CreateProductRequest

	body.Name = c.FormValue("name")
	body.CategoryID, _ = strconv.Atoi(c.FormValue("category_id"))
	body.Description = c.FormValue("description")
	body.Brand = c.FormValue("brand")
	body.Price, _ = strconv.Atoi(c.FormValue("price"))
	body.CountInStock, _ = strconv.Atoi(c.FormValue("count_in_stock"))
	body.Weight, _ = strconv.Atoi(c.FormValue("weight"))
	body.Rating, _ = strconv.Atoi(c.FormValue("rating"))

	file, err := c.FormFile("image_product")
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

	filePath, err := h.minio.UploadToMinio(uploadedFile, file, file.Filename, "products")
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

	res, err := h.client.CreateProduct(c.Context(), &pb.CreateProductRequest{
		Name:         body.Name,
		CategoryId:   int32(body.CategoryID),
		Description:  body.Description,
		Brand:        body.Brand,
		Price:        int32(body.Price),
		CountInStock: int32(body.CountInStock),
		Weight:       int32(body.Weight),
		Rating:       int32(body.Rating),
		FilePath:     body.FilePath,
	})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.Status(fiber.StatusOK).JSON(response.Response{
		Message:    "Create product successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Product,
	})
}

func (h *productHandleApi) handleProductUpdate(c *fiber.Ctx) error {
	var body product.UpdateProductRequest

	body.Name = c.FormValue("name")
	body.CategoryID, _ = strconv.Atoi(c.FormValue("category_id"))
	body.Description = c.FormValue("description")
	body.Brand = c.FormValue("brand")
	body.Price, _ = strconv.Atoi(c.FormValue("price"))
	body.CountInStock, _ = strconv.Atoi(c.FormValue("count_in_stock"))
	body.Weight, _ = strconv.Atoi(c.FormValue("weight"))
	body.Rating, _ = strconv.Atoi(c.FormValue("rating"))

	if err := body.Validate(); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Messages:   err,
			StatusCode: fiber.StatusBadRequest,
		})
	}

	file, err := c.FormFile("image_product")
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

	filePath, err := h.minio.UploadToMinio(uploadedFile, file, file.Filename, "products")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(
			response.ErrorMessage{
				Error:      true,
				Message:    "Failed to upload file to Minio " + err.Error(),
				StatusCode: fiber.StatusInternalServerError,
			},
		)
	}

	res, err := h.client.UpdateProduct(c.Context(), &pb.UpdateProductRequest{
		Name:         body.Name,
		CategoryId:   int32(body.CategoryID),
		Description:  body.Description,
		Brand:        body.Brand,
		Price:        int32(body.Price),
		CountInStock: int32(body.CountInStock),
		Weight:       int32(body.Weight),
		Rating:       int32(body.Rating),
		FilePath:     filePath,
	})
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	return c.Status(fiber.StatusOK).JSON(response.Response{
		Message:    "Update product successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Product,
	})
}

func (h *productHandleApi) handleProductDelete(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorMessage{
			Error:      true,
			Message:    err.Error(),
			StatusCode: fiber.StatusBadRequest,
		})
	}

	res, err := h.client.DeleteProduct(c.Context(), &pb.ProductRequest{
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
		Message:    "Delete product successfully",
		StatusCode: fiber.StatusOK,
		Data:       res.Success,
	})
}
