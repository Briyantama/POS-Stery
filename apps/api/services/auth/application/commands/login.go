package commands

import (
	"context"
	"errors"
	"fmt"

	"github.com/Briyantama/POS-Stery/services/auth/domain"
	"github.com/Briyantama/stery-kit/go/session"
	"golang.org/x/crypto/bcrypt"
	"uuid"
)

type LoginCommand struct {
	TenantID  string
	Email     string
	Password  string
	StoreID   string // required for cashier role; empty for admin
	UserAgent string
	IPAddress string
}

// SessionIssuer creates the opaque session behind the stery_session cookie (implemented by session.Store).
type SessionIssuer interface {
	Create(ctx context.Context, d session.Data) (token string, err error)
}

// Identity is who the new session belongs to.
type Identity struct {
	UserID   string
	TenantID string
	StoreID  string // empty for admin sessions
	Role     string
	Email    string
}

type LoginResult struct {
	SessionToken string
	Identity     Identity
}

type LoginHandler struct {
	users    domain.UserRepository
	stores   domain.StoreRepository
	sessions SessionIssuer
}

func NewLoginHandler(users domain.UserRepository, stores domain.StoreRepository, sessions SessionIssuer) *LoginHandler {
	return &LoginHandler{users: users, stores: stores, sessions: sessions}
}

func (h *LoginHandler) Handle(ctx context.Context, cmd LoginCommand) (*LoginResult, error) {
	if cmd.Email == "" || cmd.Password == "" {
		return nil, fmt.Errorf("%w: email and password required", domain.ErrInvalidArgument)
	}

	tenantID, err := h.resolveTenantID(ctx, cmd)
	if err != nil {
		return nil, err
	}

	user, err := h.users.FindByEmail(ctx, tenantID, cmd.Email)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, fmt.Errorf("%w: invalid credentials", domain.ErrUnauthenticated)
	}
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}

	if !user.IsActive {
		return nil, fmt.Errorf("%w: account disabled", domain.ErrUnauthenticated)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(cmd.Password)); err != nil {
		return nil, fmt.Errorf("%w: invalid credentials", domain.ErrUnauthenticated)
	}

	role, storeIDPtr := user.PrimaryRole()

	// Cashiers must log into a specific store
	if role == "cashier" {
		if cmd.StoreID == "" {
			return nil, domain.ErrStoreRequired
		}
		// The role must be store-scoped and the requested store must be the assigned one
		if storeIDPtr == nil || storeIDPtr.String() != cmd.StoreID {
			return nil, fmt.Errorf("%w: store not assigned to this user", domain.ErrPermissionDenied)
		}
	}

	storeID := ""
	if cmd.StoreID != "" && role == "cashier" {
		storeID = cmd.StoreID
	}

	id := Identity{UserID: user.ID.String(), TenantID: user.TenantID.String(), StoreID: storeID, Role: role, Email: user.Email}
	token, err := h.sessions.Create(ctx, session.Data{
		UserID: id.UserID, TenantID: id.TenantID, StoreID: id.StoreID, Email: id.Email,
		Roles: []string{role}, UserAgent: cmd.UserAgent, IP: cmd.IPAddress,
	})
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	return &LoginResult{SessionToken: token, Identity: id}, nil
}

// resolveTenantID determines the tenant for a login. An explicit tenant_id
// (service-to-service callers) is honored as-is and stays backwards-compatible.
// For public login the gateway cannot know the tenant pre-auth, so it is
// resolved from the email; unknown or ambiguous emails fail closed as invalid
// credentials to avoid tenant/user enumeration.
func (h *LoginHandler) resolveTenantID(ctx context.Context, cmd LoginCommand) (uuid.UUID, error) {
	if cmd.TenantID != "" {
		parsed, err := uuid.Parse(cmd.TenantID)
		if err != nil {
			return uuid.Nil(), fmt.Errorf("%w: invalid tenant_id", domain.ErrInvalidArgument)
		}
		return parsed, nil
	}

	tenantID, err := h.users.ResolveTenantByEmail(ctx, cmd.Email)
	if err != nil {
		return uuid.Nil(), fmt.Errorf("%w: invalid credentials", domain.ErrUnauthenticated)
	}
	return tenantID, nil
}
