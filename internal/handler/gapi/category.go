package gapi

import (
	"context"

	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/category"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/pb"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type categoryHandleGrpc struct {
	pb.UnimplementedCategoryServiceServer
	category service.CategoryService
}

func NewCategoryHandleGrpc(category service.CategoryService) *categoryHandleGrpc {
	return &categoryHandleGrpc{
		category: category,
	}
}

func (h *categoryHandleGrpc) GetCategories(ctx context.Context, req *pb.GetCategoriesRequest) (*pb.CategoriesResponse, error) {
	res, err := h.category.GetCategories()
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	var categories []*pb.Category

	for _, category := range res {
		categories = append(categories, &pb.Category{
			Id:        int64(category.ID),
			Name:      category.Name,
			ImageUrl:  category.ImageURL,
			CreatedAt: category.CreatedAt,
			UpdatedAt: category.UpdatedAt,
		})
	}

	return &pb.CategoriesResponse{
		Categories: categories,
	}, nil
}

func (h *categoryHandleGrpc) CreateCategory(ctx context.Context, req *pb.CreateCategoryRequest) (*pb.CategoryResponse, error) {
	newCategory := &category.CreateCategoryRequest{
		Name:     req.Name,
		FilePath: req.FilePath,
	}

	if err := newCategory.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Validation error: %s", err)
	}

	res, err := h.category.CreateCategory(newCategory)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	return &pb.CategoryResponse{
		Category: &pb.Category{
			Id:        int64(res.ID),
			Name:      res.Name,
			ImageUrl:  res.ImageURL,
			CreatedAt: res.CreatedAt,
			UpdatedAt: res.UpdatedAt,
		},
	}, nil
}

func (h *categoryHandleGrpc) GetCategory(ctx context.Context, req *pb.CategoryRequest) (*pb.CategoryResponse, error) {
	res, err := h.category.GetCategory(uint(req.GetId()))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	return &pb.CategoryResponse{
		Category: &pb.Category{
			Id:        int64(res.ID),
			Name:      res.Name,
			ImageUrl:  res.ImageURL,
			CreatedAt: res.CreatedAt,
			UpdatedAt: res.UpdatedAt,
		},
	}, nil
}

func (h *categoryHandleGrpc) GetCategorySlug(ctx context.Context, req *pb.CategorySlugRequest) (*pb.CategoryResponse, error) {
	res, err := h.category.GetCategoryBySlug(req.Slug)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	return &pb.CategoryResponse{
		Category: &pb.Category{
			Id:        int64(res.ID),
			Name:      res.Name,
			ImageUrl:  res.ImageURL,
			CreatedAt: res.CreatedAt,
			UpdatedAt: res.UpdatedAt,
		},
	}, nil
}

func (h *categoryHandleGrpc) UpdateCategory(ctx context.Context, req *pb.UpdateCategoryRequest) (*pb.CategoryResponse, error) {
	reqCategory := &category.UpdateCategoryRequest{
		ID:       uint(req.Id),
		Name:     req.Name,
		FilePath: req.FilePath,
	}
	if err := reqCategory.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Validation error: %s", err)
	}

	res, err := h.category.UpdateCategory(reqCategory)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	return &pb.CategoryResponse{
		Category: &pb.Category{
			Id:        int64(res.ID),
			Name:      res.Name,
			ImageUrl:  res.ImageURL,
			CreatedAt: res.CreatedAt,
			UpdatedAt: res.UpdatedAt,
		},
	}, nil
}

func (h *categoryHandleGrpc) DeleteCategory(ctx context.Context, req *pb.CategoryRequest) (*pb.DeleteCategoryResponse, error) {
	_, err := h.category.DeleteCategory(uint(req.GetId()))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	return &pb.DeleteCategoryResponse{
		Success: true,
	}, nil
}
