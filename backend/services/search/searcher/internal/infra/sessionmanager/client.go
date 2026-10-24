package sessionmanager

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/apperror"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/models"
	smpb "github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/pkg/pb/session-manager"
)

// Client adapts the public session-manager gRPC contract to the searcher SessionProvider port.
type Client struct {
	rpc smpb.SessionManagerClient
}

func NewClient(conn grpc.ClientConnInterface) *Client {
	return &Client{rpc: smpb.NewSessionManagerClient(conn)}
}

func (c *Client) Ensure(
	ctx context.Context,
	userID uuid.UUID,
	siteID sites.ID,
	invalidGeneration int64,
) (*models.Session, error) {
	resp, err := c.rpc.Ensure(ctx, &smpb.EnsureRequest{
		UserId:                   userID.String(),
		SiteId:                   uint32(siteID),
		InvalidCookiesGeneration: invalidGeneration,
	})
	if err != nil {
		return nil, mapRPCError(siteID, err)
	}

	session := resp.GetSession()
	if session == nil {
		return nil, invalidResponseError(siteID, fmt.Errorf("session-manager returned empty session"))
	}

	cookiesPB := session.GetCookies()
	cookies := make(models.Cookies, 0, len(cookiesPB.GetCookies()))
	for _, c := range cookiesPB.GetCookies() {
		if c == nil {
			continue
		}
		cookies = append(cookies, models.Cookie{
			Name:   c.GetName(),
			Value:  c.GetValue(),
			Path:   c.GetPath(),
			Domain: c.GetDomain(),
			Secure: c.GetSecure(),
		})
	}

	return &models.Session{
		UserID:     userID,
		SiteID:     siteID,
		Cookies:    cookies,
		Generation: cookiesPB.GetGeneration(),
	}, nil
}

func mapRPCError(siteID sites.ID, err error) error {
	kind := apperror.ErrInternal
	switch status.Code(err) {
	case codes.Canceled:
		kind = context.Canceled
	case codes.DeadlineExceeded:
		kind = context.DeadlineExceeded
	case codes.Unauthenticated, codes.PermissionDenied:
		kind = apperror.ErrUnauthorized
	case codes.InvalidArgument:
		kind = apperror.ErrInvalidTask
	case codes.NotFound:
		kind = apperror.ErrUnsupportedSite
	case codes.FailedPrecondition:
		kind = apperror.ErrSiteChanged
	case codes.Unavailable, codes.ResourceExhausted, codes.Aborted:
		kind = apperror.ErrUnavailable
	}

	return &apperror.Error{
		Kind:      kind,
		Operation: apperror.OperationEnsureSession,
		SiteID:    siteID,
		Cause:     err,
	}
}

func invalidResponseError(siteID sites.ID, cause error) error {
	return &apperror.Error{
		Kind:      apperror.ErrInternal,
		Operation: apperror.OperationEnsureSession,
		SiteID:    siteID,
		Cause:     cause,
	}
}
