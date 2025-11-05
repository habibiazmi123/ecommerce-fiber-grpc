package service

import (
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/review"
	reviewRes "github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/review"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/mapper"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/repository"
)

type reviewService struct {
	mapper     mapper.ReviewMapping
	repository repository.ReviewRepository
}

func NewReviewService(repository repository.ReviewRepository, mapper mapper.ReviewMapping) *reviewService {
	return &reviewService{
		repository: repository,
		mapper:     mapper,
	}
}

func (s *reviewService) GetReviews() ([]*reviewRes.ReviewResponse, error) {
	res, err := s.repository.FindAll()
	if err != nil {
		return nil, err
	}

	responses := s.mapper.ToReviewsResponse(res)

	return responses, nil
}

func (s *reviewService) CreateReview(request *review.CreateReviewRequest) (*reviewRes.ReviewResponse, error) {
	res, err := s.repository.Create(request)
	if err != nil {
		return nil, err
	}

	response := s.mapper.ToReviewResponse(res)

	return response, nil
}

func (s *reviewService) GetReview(id uint) (*reviewRes.ReviewResponse, error) {
	res, err := s.repository.FindById(id)
	if err != nil {
		return nil, err
	}

	response := s.mapper.ToReviewResponse(res)

	return response, nil
}
