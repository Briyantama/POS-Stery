package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/Briyantama/POS-Stery/services/auth/domain"
	"github.com/Briyantama/stery-kit/go/session"
)

// SessionManager revokes and lists sessions (implemented by session.Store).
type SessionManager interface {
	Revoke(ctx context.Context, token string) error
	RevokeAll(ctx context.Context, tenantID, userID string) error
	List(ctx context.Context, tenantID, userID string) ([]session.Info, error)
}

// Logout ends the session behind the presented token.
type Logout struct{ sessions SessionManager }

func NewLogout(sessions SessionManager) *Logout { return &Logout{sessions: sessions} }

func (h *Logout) Handle(ctx context.Context, token string) error {
	if token == "" {
		return fmt.Errorf("%w: session required", domain.ErrUnauthenticated)
	}
	return h.sessions.Revoke(ctx, token)
}

// LogoutAll ends every session of the caller.
type LogoutAll struct{ sessions SessionManager }

func NewLogoutAll(sessions SessionManager) *LogoutAll { return &LogoutAll{sessions: sessions} }

func (h *LogoutAll) Handle(ctx context.Context, tenantID, userID string) error {
	return h.sessions.RevokeAll(ctx, tenantID, userID)
}

// ListSessions lists the caller's live sessions with the IP masked (the last IPv4 octet or IPv6 group).
type ListSessions struct{ sessions SessionManager }

func NewListSessions(sessions SessionManager) *ListSessions { return &ListSessions{sessions: sessions} }

func (h *ListSessions) Handle(ctx context.Context, tenantID, userID string) ([]session.Info, error) {
	list, err := h.sessions.List(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	for i := range list {
		list[i].IP = maskIP(list[i].IP)
	}
	return list, nil
}

// maskIP obscures the last octet of an IPv4 address or the last group of an IPv6 address so the
// session listing does not leak full addresses.
func maskIP(ip string) string {
	if parts := strings.Split(ip, "."); len(parts) == 4 {
		return parts[0] + "." + parts[1] + "." + parts[2] + ".xxx"
	}
	if idx := strings.LastIndex(ip, ":"); idx > 0 {
		return ip[:idx] + ":****"
	}
	return ip
}
