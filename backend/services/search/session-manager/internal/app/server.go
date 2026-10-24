package app

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/config"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/domain/apperror"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/domain/models"
	parsersregistry "github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/parsers-registry"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/storage"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/usecase"
	smpb "github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/pkg/pb/session-manager"
)

type sessionsUseCase interface {
	Ensure(ctx context.Context, input usecase.EnsureSessionInput) (*models.Session, error)
}

type Server struct {
	smpb.UnimplementedSessionManagerServer

	sessionsUseCase sessionsUseCase
}

func NewServer(ctx context.Context, cfg config.Config) (*Server, error) {
	parsersRegistry := parsersregistry.NewRegistry()
	cookiesStorage := storage.NewCookiesStorage(storage.Params{
		CookieTTL: cfg.Storage.CookieTTL,
	})
	sessionsUseCase := usecase.NewSessionsUseCase(cookiesStorage, parsersRegistry, usecase.Params{
		MaxAttempts: cfg.Ensure.MaxAttempts,
		LoginBudget: cfg.Ensure.LoginBudget,
	})

	return &Server{sessionsUseCase: sessionsUseCase}, nil
}

func (s *Server) Ensure(ctx context.Context, req *smpb.EnsureRequest) (*smpb.EnsureResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user ID: %v", err)
	}
	siteID := sites.ID(req.GetSiteId())
	invalidCookiesGeneration := models.GenerationFromInt64(req.GetInvalidCookiesGeneration())

	// TODO: resolve credentials via credentials-keeper
	session, err := s.sessionsUseCase.Ensure(ctx, usecase.EnsureSessionInput{
		UserID:                   userID,
		SiteID:                   siteID,
		InvalidCookiesGeneration: invalidCookiesGeneration,
	})
	if err != nil {
		return nil, errToGRPC(err)
	}
	return &smpb.EnsureResponse{Session: sessionToProto(session)}, nil
}

func errToGRPC(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, err.Error())

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, err.Error())

	case errors.Is(err, apperror.ErrInvalidArgument):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, apperror.ErrInvalidCredentials):
		return status.Error(codes.Unauthenticated, err.Error())

	case errors.Is(err, apperror.ErrUnsupportedSite):
		return status.Error(codes.NotFound, err.Error())

	case errors.Is(err, apperror.ErrSiteChanged):
		return status.Error(codes.FailedPrecondition, err.Error())

	case errors.Is(err, apperror.ErrUnexpectedStatusCode), errors.Is(err, apperror.ErrUpstreamUnavailable):
		return status.Error(codes.Unavailable, err.Error())

	default:
		return status.Error(codes.Internal, err.Error())
	}
}

func sessionToProto(session *models.Session) *smpb.Session {
	if session == nil {
		return nil
	}

	cookies := make([]*smpb.Cookie, 0, len(session.Cookies.Cookies))
	for _, cookie := range session.Cookies.Cookies {
		if cookie == nil {
			continue
		}
		cookies = append(cookies, &smpb.Cookie{
			Name:   cookie.Name,
			Value:  cookie.Value,
			Path:   cookie.Path,
			Domain: cookie.Domain,
			Secure: cookie.Secure,
		})
	}

	return &smpb.Session{
		UserId: session.UserID.String(),
		SiteId: uint32(session.SiteID),
		Cookies: &smpb.Cookies{
			Cookies:    cookies,
			Generation: session.Cookies.Generation.Int64(),
		},
	}
}
