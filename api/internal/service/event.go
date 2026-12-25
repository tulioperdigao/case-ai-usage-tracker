package service

import (
	"context"

	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/model"
)

type EventRepository interface {
	Save(ctx context.Context, event model.Event) error
}

type EventService struct {
	repository EventRepository
}

func NewEventService(repository EventRepository) *EventService {
	return &EventService{
		repository: repository,
	}
}

func (s *EventService) Create(
	ctx context.Context,
	event model.Event,
) ([]ValidationError, error) {

	validationErrors := ValidateEvent(event)

	if len(validationErrors) > 0 {
		return validationErrors, nil
	}

	err := s.repository.Save(ctx, event)

	return nil, err
}
