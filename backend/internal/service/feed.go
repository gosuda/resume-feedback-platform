package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/resume-feedback-platform/backend/internal/models"
	"github.com/resume-feedback-platform/backend/internal/repository"
)

const DefaultFeedLimit = 20

type FeedItem struct {
	Package        *models.ApplicationPackage
	HasResume      bool
	HasCoverLetter bool
	HasPortfolio   bool
}

type FeedResult struct {
	Items      []FeedItem
	NextCursor string
}

type FeedService struct {
	packageRepo *repository.PackageRepository
}

func NewFeedService(packageRepo *repository.PackageRepository) *FeedService {
	return &FeedService{
		packageRepo: packageRepo,
	}
}

func (s *FeedService) GetFeed(ctx context.Context, userID uuid.UUID, limit int, cursor string) (*FeedResult, error) {
	if limit <= 0 || limit > 50 {
		limit = DefaultFeedLimit
	}

	packages, err := s.packageRepo.FindForFeed(ctx, userID, limit+1, cursor)
	if err != nil {
		return nil, err
	}

	var nextCursor string
	if len(packages) > limit {
		nextCursor = packages[limit-1].ID.String()
		packages = packages[:limit]
	}

	items := make([]FeedItem, len(packages))
	for i, pkg := range packages {
		items[i] = FeedItem{
			Package:        &packages[i],
			HasResume:      pkg.Resume != nil,
			HasCoverLetter: pkg.CoverLetter != nil,
			HasPortfolio:   pkg.Portfolio != nil,
		}
	}

	return &FeedResult{
		Items:      items,
		NextCursor: nextCursor,
	}, nil
}
