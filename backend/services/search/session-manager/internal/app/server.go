package app

import (
	"context"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/domain/models"
	parsersregistry "github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/parsers-registry"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/storage"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/usecase"
	smpb "github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/pkg/pb/session-manager"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type sessionsUseCase interface {
	Get(ctx context.Context, userID uuid.UUID, siteID sites.ID, username, password string) (*models.Session, error)
	Refresh(ctx context.Context, userID uuid.UUID, siteID sites.ID, username, password string) (*models.Session, error)
	Delete(ctx context.Context, userID uuid.UUID, siteID sites.ID) error
	Clear(ctx context.Context, userID uuid.UUID) error
}

type Server struct {
	smpb.UnimplementedSessionManagerServer

	sessionsUseCase sessionsUseCase
}

func NewServer(ctx context.Context) (*Server, error) {
	parsersRegistry := parsersregistry.NewRegistry()
	cookiesStorage := storage.NewCookiesStorage()
	sessionsUseCase := usecase.NewSessionsUseCase(cookiesStorage, parsersRegistry)

	return &Server{sessionsUseCase: sessionsUseCase}, nil
}

func (s *Server) Get(ctx context.Context, req *smpb.GetRequest) (*smpb.GetResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user ID: %v", err)
	}

	// TODO: resolve credentials via credentials-keeper
	session, err := s.sessionsUseCase.Get(ctx, userID, sites.ID(req.GetSiteId()), "", "")
	if err != nil {
		return nil, err
	}
	return &smpb.GetResponse{Session: sessionToProto(session)}, nil
}

func (s *Server) Refresh(ctx context.Context, req *smpb.RefreshRequest) (*smpb.RefreshResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user ID: %v", err)
	}

	// TODO: resolve credentials via credentials-keeper
	session, err := s.sessionsUseCase.Refresh(ctx, userID, sites.ID(req.GetSiteId()), "", "")
	if err != nil {
		return nil, err
	}
	return &smpb.RefreshResponse{Session: sessionToProto(session)}, nil
}

func (s *Server) Delete(ctx context.Context, req *smpb.DeleteRequest) (*smpb.DeleteResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user ID: %v", err)
	}

	if err := s.sessionsUseCase.Delete(ctx, userID, sites.ID(req.GetSiteId())); err != nil {
		return nil, err
	}
	return &smpb.DeleteResponse{}, nil
}

func (s *Server) Clear(ctx context.Context, req *smpb.ClearRequest) (*smpb.ClearResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user ID: %v", err)
	}

	if err := s.sessionsUseCase.Clear(ctx, userID); err != nil {
		return nil, err
	}
	return &smpb.ClearResponse{}, nil
}

func sessionToProto(session *models.Session) *smpb.Session {
	if session == nil {
		return nil
	}

	cookies := make([]*smpb.Cookie, 0, len(session.Cookies))
	for _, cookie := range session.Cookies {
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
		UserId:  session.UserID.String(),
		SiteId:  uint32(session.SiteID),
		Cookies: cookies,
	}
}
