package gapi

import (
	"context"

	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/review"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/pb"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type reviewHandleGrpc struct {
	pb.UnimplementedReviewServiceServer
	review service.ReviewService
}

func NewReviewHandleGrpc(review service.ReviewService) *reviewHandleGrpc {
	return &reviewHandleGrpc{
		review: review,
	}
}

func (h *reviewHandleGrpc) GetReviews(ctx context.Context, request *pb.GetReviewsRequest) (*pb.ReviewsResponse, error) {
	res, err := h.review.GetReviews()
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	var reviews []*pb.Review

	for _, review := range res {
		reviews = append(reviews, &pb.Review{
			Id:      int32(review.ID),
			Name:    review.Name,
			Comment: review.Comment,
			Rating:  int32(review.Rating),
			User: &pb.User{
				Id:        int64(review.User.ID),
				Name:      review.User.Name,
				Email:     review.User.Email,
				CreatedAt: review.User.CreatedAt,
				UpdatedAt: review.User.UpdatedAt,
			},
		})
	}

	return &pb.ReviewsResponse{
		Reviews: reviews,
	}, nil
}

func (h *reviewHandleGrpc) GetReview(ctx context.Context, request *pb.ReviewRequest) (*pb.ReviewResponse, error) {
	res, err := h.review.GetReview(uint(request.GetId()))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	return &pb.ReviewResponse{
		Review: &pb.Review{
			Id:      int32(res.ID),
			Name:    res.Name,
			Comment: res.Comment,
			Rating:  int32(res.Rating),
			User: &pb.User{
				Id:        int64(res.User.ID),
				Name:      res.User.Name,
				Email:     res.User.Email,
				CreatedAt: res.User.CreatedAt,
				UpdatedAt: res.User.UpdatedAt,
			},
		},
	}, nil
}

func (h *reviewHandleGrpc) CreateReview(ctx context.Context, req *pb.CreateReviewRequest) (*pb.ReviewResponse, error) {
	newReview := review.CreateReviewRequest{
		UserID:    uint(req.UserId),
		ProductID: uint(req.ProductId),
		Rating:    int(req.Rating),
		Comment:   req.Comment,
	}

	if err := newReview.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Validation error: %s", err)
	}

	res, err := h.review.CreateReview(&newReview)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Internal error: %s", err.Error())
	}

	return &pb.ReviewResponse{
		Review: &pb.Review{
			Id:      int32(res.ID),
			Name:    res.Name,
			Comment: res.Comment,
			Rating:  int32(res.Rating),
			User: &pb.User{
				Id:        int64(res.User.ID),
				Name:      res.User.Name,
				Email:     res.User.Email,
				CreatedAt: res.User.CreatedAt,
				UpdatedAt: res.User.UpdatedAt,
			},
			ProductId: int32(res.ProductID),
			Sentiment: res.Sentiment,
		},
	}, nil
}
