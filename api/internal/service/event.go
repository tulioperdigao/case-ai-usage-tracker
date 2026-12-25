package service

import (
	"context"
	"errors"

	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/model"
)

var ErrDeveloperNotFound = errors.New("desenvolvedor sem registros")

type EventRepository interface {
	Save(
		ctx context.Context,
		event model.Event,
	) error

	ListByDeveloper(
		ctx context.Context,
		developerID string,
		limit int32,
	) ([]model.Event, error)

	ListByMonth(
		ctx context.Context,
		developerID string,
		month string,
	) ([]model.Event, error)
}

type EventService struct {
	repository EventRepository
}

func NewEventService(repository EventRepository) *EventService {
	return &EventService{
		repository: repository,
	}
}

func (svc *EventService) Create(
	ctx context.Context,
	event model.Event,
) ([]ValidationError, error) {

	validationErrors := ValidateEvent(event)

	if len(validationErrors) > 0 {
		return validationErrors, nil
	}

	err := svc.repository.Save(ctx, event)

	return nil, err
}

func (svc *EventService) ListByDeveloper(
	ctx context.Context,
	developerID string,
	limit int32,
) ([]model.Event, error) {

	return svc.repository.ListByDeveloper(ctx, developerID, limit)
}

func (svc *EventService) GetSummary(
	ctx context.Context,
	developerID string,
	month string,
) (model.Summary, error) {
	events, err := svc.repository.ListByMonth(ctx, developerID, month)

	if err != nil {
		return model.Summary{}, err
	}

	if len(events) == 0 {
		developerEvents, err := svc.repository.ListByDeveloper(ctx, developerID, 1)

		if err != nil {
			return model.Summary{}, err
		}

		if len(developerEvents) == 0 {
			return model.Summary{}, ErrDeveloperNotFound
		}
	}

	return CalculateSummary(developerID, month, events), nil
}
