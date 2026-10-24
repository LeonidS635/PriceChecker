package pipeline

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/apperror"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/models"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/usecase"
)

type (
	// Message is one inbound queue delivery with a decoded task and completion signals.
	Message interface {
		Task() models.Task
		Ack() error
		Nak() error
	}

	// Consumer yields decoded inbound messages.
	Consumer interface {
		Start(ctx context.Context) error
		Next(ctx context.Context) (Message, error)
	}

	// Searcher runs the search use case.
	Searcher interface {
		Search(ctx context.Context, input usecase.SearchInput) ([]models.Offer, error)
	}

	// Publisher sends a terminal search result downstream.
	Publisher interface {
		Publish(ctx context.Context, result models.Result) error
	}
)

// Pipeline is the application runtime: pull → search → publish → ack/nak.
type Pipeline struct {
	consumer  Consumer
	publisher Publisher
	searcher  Searcher
	log       *slog.Logger
}

func New(
	consumer Consumer,
	publisher Publisher,
	searcher Searcher,
	log *slog.Logger,
) *Pipeline {
	return &Pipeline{
		consumer:  consumer,
		publisher: publisher,
		searcher:  searcher,
		log:       log,
	}
}

// Run processes messages until ctx is cancelled or Consumer.Next fails.
func (p *Pipeline) Run(ctx context.Context) error {
	if err := p.consumer.Start(ctx); err != nil {
		return err
	}

	for {
		msg, err := p.consumer.Next(ctx)
		if err != nil {
			return err
		}

		p.handle(ctx, msg)
	}
}

func (p *Pipeline) handle(ctx context.Context, msg Message) {
	task := msg.Task()

	log := p.log.With(
		"task_id", task.TaskID,
		"request_id", task.RequestID,
		"site_id", task.SiteID,
		"part_number", task.PartNumber,
	)

	if err := p.process(ctx, task); err != nil {
		log.Error("process task", "err", err)
		_ = msg.Nak()
		return
	}

	if err := msg.Ack(); err != nil {
		log.Error("ack message", "err", err)
	}
}

func (p *Pipeline) process(ctx context.Context, task models.Task) error {
	offers, searchErr := p.searcher.Search(ctx, usecase.SearchInput{
		UserID:     task.UserID,
		SiteID:     task.SiteID,
		PartNumber: task.PartNumber,
	})

	result := models.Result{
		TaskID:     task.TaskID,
		RequestID:  task.RequestID,
		SiteID:     task.SiteID,
		PartNumber: task.PartNumber,
		Offers:     offers,
		Error:      toResultError(searchErr),
	}

	if err := p.publisher.Publish(ctx, result); err != nil {
		return fmt.Errorf("publish result: %w", err)
	}
	return nil
}

func toResultError(err error) *models.ResultError {
	if err == nil {
		return nil
	}

	var (
		code    models.ResultErrorCode
		message string
	)
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		code, message = models.ResultErrorTimeout, "search timed out"
	case errors.Is(err, apperror.ErrInvalidTask):
		code, message = models.ResultErrorInvalidTask, "search task is invalid"
	case errors.Is(err, apperror.ErrUnauthorized):
		code, message = models.ResultErrorUnauthorized, "not authenticated for site access"
	case errors.Is(err, apperror.ErrUnavailable), errors.Is(err, apperror.ErrUnexpectedStatusCode):
		code, message = models.ResultErrorUnavailable, "site is unavailable"
	case errors.Is(err, apperror.ErrSiteChanged):
		code, message = models.ResultErrorSiteChanged, "site response format has changed"
	case errors.Is(err, apperror.ErrUnsupportedSite):
		code, message = models.ResultErrorUnsupportedSite, "site is not supported"
	default:
		code, message = models.ResultErrorInternal, "search failed due to an internal error"
	}

	return &models.ResultError{
		Code:    code,
		Message: message,
		Details: err.Error(),
	}
}
