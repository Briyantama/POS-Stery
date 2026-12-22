package commands_test

import (
	"context"
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"
	"uuid"

	"github.com/Briyantama/POS-Stery/services/auth/application/commands"
	"github.com/Briyantama/POS-Stery/services/auth/domain"
	"github.com/Briyantama/stery-kit/go/session"
)

// ---- stubs ----

type stubUserRepo struct {
	user           *domain.User
	err            error
	resolvedTenant domain.TenantID
	resolveErr     error
}

func (s *stubUserRepo) FindByEmail(_ context.Context, _ domain.TenantID, _ string) (*domain.User, error) {
	return s.user, s.err
}

func (s *stubUserRepo) FindByID(_ context.Context, _ domain.TenantID, _ domain.UserID) (*domain.User, error) {
	return s.user, s.err
}

func (s *stubUserRepo) ResolveTenantByEmail(_ context.Context, _ string) (domain.TenantID, error) {
	return s.resolvedTenant, s.resolveErr
}

type stubStoreRepo struct{}

func (s *stubStoreRepo) FindByID(_ context.Context, _ domain.TenantID, _ domain.StoreID) (*domain.Store, error) {
	return nil, nil
}

func (s *stubStoreRepo) ExistsInTenant(_ context.Context, _ domain.TenantID, _ domain.StoreID) (bool, error) {
	return true, nil
}

func (s *stubStoreRepo) ListByTenant(_ context.Context, _ domain.TenantID) ([]*domain.Store, error) {
	return nil, nil
}

type stubSessions struct {
	created []session.Data
	err     error
}

func (s *stubSessions) Create(_ context.Context, d session.Data) (string, error) {
	if s.err != nil {
		return "", s.err
	}
	s.created = append(s.created, d)
	return "opaque-token", nil
}

// ---- helpers ----

func hashPassword(t *testing.T, pw string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	return string(hash)
}

func validTenant() string { return uuid.NewV7().String() }

func adminUser(t *testing.T) *domain.User {
	t.Helper()
	return &domain.User{
		ID:           uuid.NewV7(),
		TenantID:     uuid.NewV7(),
		Email:        "admin@example.com",
		PasswordHash: hashPassword(t, "secret"),
		IsActive:     true,
		Roles:        []domain.UserRole{{RoleID: uuid.NewV7(), Role: "admin", StoreID: nil}},
	}
}

func cashierUser(t *testing.T, storeID uuid.UUID) *domain.User {
	t.Helper()
	return &domain.User{
		ID:           uuid.NewV7(),
		TenantID:     uuid.NewV7(),
		Email:        "cashier@example.com",
		PasswordHash: hashPassword(t, "secret"),
		IsActive:     true,
		Roles:        []domain.UserRole{{RoleID: uuid.NewV7(), Role: "cashier", StoreID: &storeID}},
	}
}

func newLoginHandler(users domain.UserRepository, stores domain.StoreRepository, sessions commands.SessionIssuer) *commands.LoginHandler {
	return commands.NewLoginHandler(users, stores, sessions)
}

// ---- tests ----

func TestLoginHandler_EmptyCredentials(t *testing.T) {
	h := newLoginHandler(&stubUserRepo{}, &stubStoreRepo{}, &stubSessions{})

	_, err := h.Handle(context.Background(), commands.LoginCommand{
		TenantID: validTenant(),
		Email:    "",
		Password: "secret",
	})
	if !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("want ErrInvalidArgument, got %v", err)
	}
}

func TestLoginHandler_InvalidTenantID(t *testing.T) {
	h := newLoginHandler(&stubUserRepo{}, &stubStoreRepo{}, &stubSessions{})

	_, err := h.Handle(context.Background(), commands.LoginCommand{
		TenantID: "not-a-uuid",
		Email:    "a@b.com",
		Password: "secret",
	})
	if !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("want ErrInvalidArgument, got %v", err)
	}
}

func TestLoginHandler_UserNotFound(t *testing.T) {
	h := newLoginHandler(
		&stubUserRepo{err: domain.ErrNotFound},
		&stubStoreRepo{},
		&stubSessions{},
	)

	_, err := h.Handle(context.Background(), commands.LoginCommand{
		TenantID: validTenant(),
		Email:    "nobody@example.com",
		Password: "secret",
	})
	if !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("want ErrUnauthenticated, got %v", err)
	}
}

func TestLoginHandler_RepoInfraError(t *testing.T) {
	dbErr := errors.New("connection refused")
	h := newLoginHandler(
		&stubUserRepo{err: dbErr},
		&stubStoreRepo{},
		&stubSessions{},
	)

	_, err := h.Handle(context.Background(), commands.LoginCommand{
		TenantID: validTenant(),
		Email:    "a@b.com",
		Password: "secret",
	})
	if errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatal("infra error must not be mapped to ErrUnauthenticated")
	}
	if !errors.Is(err, dbErr) {
		t.Fatalf("want wrapped dbErr, got %v", err)
	}
}

func TestLoginHandler_WrongPassword(t *testing.T) {
	user := adminUser(t)
	h := newLoginHandler(&stubUserRepo{user: user}, &stubStoreRepo{}, &stubSessions{})

	_, err := h.Handle(context.Background(), commands.LoginCommand{
		TenantID: validTenant(),
		Email:    user.Email,
		Password: "wrong",
	})
	if !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("want ErrUnauthenticated, got %v", err)
	}
}

func TestLoginHandler_InactiveUser(t *testing.T) {
	user := adminUser(t)
	user.IsActive = false
	h := newLoginHandler(&stubUserRepo{user: user}, &stubStoreRepo{}, &stubSessions{})

	_, err := h.Handle(context.Background(), commands.LoginCommand{
		TenantID: validTenant(),
		Email:    user.Email,
		Password: "secret",
	})
	if !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("want ErrUnauthenticated, got %v", err)
	}
}

func TestLoginHandler_CashierMissingStoreID(t *testing.T) {
	storeID := uuid.NewV7()
	user := cashierUser(t, storeID)
	h := newLoginHandler(&stubUserRepo{user: user}, &stubStoreRepo{}, &stubSessions{})

	_, err := h.Handle(context.Background(), commands.LoginCommand{
		TenantID: validTenant(),
		Email:    user.Email,
		Password: "secret",
		StoreID:  "",
	})
	if !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("want ErrInvalidArgument, got %v", err)
	}
}

func TestLoginHandler_CashierWrongStore(t *testing.T) {
	storeID := uuid.NewV7()
	user := cashierUser(t, storeID)
	h := newLoginHandler(&stubUserRepo{user: user}, &stubStoreRepo{}, &stubSessions{})

	_, err := h.Handle(context.Background(), commands.LoginCommand{
		TenantID: validTenant(),
		Email:    user.Email,
		Password: "secret",
		StoreID:  uuid.NewV7().String(), // different store
	})
	if !errors.Is(err, domain.ErrPermissionDenied) {
		t.Fatalf("want ErrPermissionDenied, got %v", err)
	}
}

func TestLoginHandler_CashierWithoutAssignedStoreRejected(t *testing.T) {
	user := cashierUser(t, uuid.NewV7())
	user.Roles[0].StoreID = nil // role carries no store
	h := newLoginHandler(&stubUserRepo{user: user}, &stubStoreRepo{}, &stubSessions{})

	_, err := h.Handle(context.Background(), commands.LoginCommand{
		TenantID: validTenant(),
		Email:    user.Email,
		Password: "secret",
		StoreID:  uuid.NewV7().String(), // attacker-chosen
	})
	if !errors.Is(err, domain.ErrPermissionDenied) {
		t.Fatalf("want ErrPermissionDenied, got %v", err)
	}
}

func TestLoginHandler_AdminSuccess(t *testing.T) {
	user := adminUser(t)
	signer := &stubSessions{}
	h := newLoginHandler(&stubUserRepo{user: user}, &stubStoreRepo{}, signer)

	res, err := h.Handle(context.Background(), commands.LoginCommand{
		TenantID: validTenant(),
		Email:    user.Email,
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Identity.Role != "admin" {
		t.Errorf("want role=admin, got %q", res.Identity.Role)
	}
	if res.Identity.StoreID != "" {
		t.Errorf("admin token must not carry store_id, got %q", res.Identity.StoreID)
	}
	if res.SessionToken != "opaque-token" || len(signer.created) != 1 || signer.created[0].Roles[0] != "admin" {
		t.Errorf("session not created from the login: token=%q created=%+v", res.SessionToken, signer.created)
	}
}

func TestLoginHandler_CashierSuccess(t *testing.T) {
	storeID := uuid.NewV7()
	user := cashierUser(t, storeID)
	signer := &stubSessions{}
	h := newLoginHandler(&stubUserRepo{user: user}, &stubStoreRepo{}, signer)

	res, err := h.Handle(context.Background(), commands.LoginCommand{
		TenantID: validTenant(),
		Email:    user.Email,
		Password: "secret",
		StoreID:  storeID.String(),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Identity.Role != "cashier" {
		t.Errorf("want role=cashier, got %q", res.Identity.Role)
	}
	if res.Identity.StoreID != storeID.String() {
		t.Errorf("want store_id=%s, got %q", storeID, res.Identity.StoreID)
	}
	if len(signer.created) != 1 || signer.created[0].StoreID != storeID.String() {
		t.Errorf("cashier session must carry the store: %+v", signer.created)
	}
}

// Public login (no tenant_id supplied) must resolve the tenant from the email
// instead of hard-failing on an empty tenant_id.
func TestLoginHandler_PublicLoginResolvesTenant(t *testing.T) {
	user := adminUser(t)
	repo := &stubUserRepo{user: user, resolvedTenant: user.TenantID}
	h := newLoginHandler(repo, &stubStoreRepo{}, &stubSessions{})

	res, err := h.Handle(context.Background(), commands.LoginCommand{
		// No TenantID — exercises the public-login resolution path.
		Email:    user.Email,
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("public login should succeed via email tenant resolution, got %v", err)
	}
	if res.Identity.Role != "admin" {
		t.Errorf("want role=admin, got %q", res.Identity.Role)
	}
}

// Public login with an unknown/ambiguous email (resolver returns ErrNotFound)
// must fail closed as invalid credentials, never leaking enumeration signal.
func TestLoginHandler_PublicLoginUnknownEmail(t *testing.T) {
	repo := &stubUserRepo{resolveErr: domain.ErrNotFound}
	h := newLoginHandler(repo, &stubStoreRepo{}, &stubSessions{})

	_, err := h.Handle(context.Background(), commands.LoginCommand{
		Email:    "ghost@example.com",
		Password: "secret",
	})
	if !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("unknown email on public login must map to ErrUnauthenticated, got %v", err)
	}
}
