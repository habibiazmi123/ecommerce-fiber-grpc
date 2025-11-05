package mapper

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/review"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/user"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/models"
)

type reviewMapper struct {
}

func NewReviewMapper() *reviewMapper {
	return &reviewMapper{}
}

func (m *reviewMapper) ToReviewResponse(request *models.Review) *review.ReviewResponse {
	response := &review.ReviewResponse{
		ID:      int(request.ID),
		Name:    request.Name,
		Comment: request.Comment,
		Rating:  request.Rating,
		User: user.UserResponse{
			ID:        uint(request.User.ID),
			Name:      request.User.Name,
			Email:     request.User.Email,
			IsStaff:   request.User.IsStaff,
			CreatedAt: request.User.CreatedAt.String(),
			UpdatedAt: request.User.UpdatedAt.String(),
		},
		Sentiment: request.Sentiment,
		ProductID: int(request.ProductID),
	}

	return response
}

func (m *reviewMapper) ToReviewsResponse(requests *[]models.Review) []*review.ReviewResponse {
	var responses []*review.ReviewResponse
	for _, request := range *requests {
		responses = append(responses, m.ToReviewResponse(&request))
	}
	return responses
}
