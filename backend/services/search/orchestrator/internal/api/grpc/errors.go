package grpc

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain/apperror"
)

func (h *Handler) errToGRPC(err error, operation string, userID uuid.UUID, searchID *uuid.UUID) error {
	if err == nil {
		return nil
	}

	log := h.log.With("operation", operation, "user_id", userID)
	if searchID != nil {
		log = log.With("search_id", *searchID)
	}

	log.Error("RPC failed", "error", err)

	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, context.Canceled.Error())

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, context.DeadlineExceeded.Error())

	case errors.Is(err, apperror.ErrInvalidArgument):
		return status.Error(codes.InvalidArgument, apperror.ErrInvalidArgument.Error())

	case errors.Is(err, apperror.ErrSearchNotFound):
		return status.Error(codes.NotFound, apperror.ErrSearchNotFound.Error())

	case errors.Is(err, apperror.ErrSearchOwnerMismatch):
		return status.Error(codes.PermissionDenied, apperror.ErrSearchOwnerMismatch.Error())

	case errors.Is(err, apperror.ErrIncorrectTask):
		return status.Error(codes.Internal, err.Error())

	default:
		if _, ok := status.FromError(err); ok {
			return err
		}

		return status.Error(codes.Internal, err.Error())
	}
}
