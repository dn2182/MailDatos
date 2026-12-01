package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/dn2182/MailDatos/api/internal/usecase/panel"
)

type panelFixture struct {
	panel.Repository
	scope      uuid.UUID
	sessionErr error
	listScope  *uuid.UUID
}

func (f *panelFixture) SessionValidate(_ context.Context, hash string) (*domain.SessionRow, error) {
	if f.sessionErr != nil {
		return nil, f.sessionErr
	}
	if hash != auth.HashToken("test-session") {
		return nil, domain.ErrNotFound
	}
	return &domain.SessionRow{IsActive: true, IsAdmin: true, AdminDomainID: &f.scope}, nil
}

func (f *panelFixture) AccountList(_ context.Context, scope *uuid.UUID, adminsOnly bool) ([]domain.AccountRow, error) {
	f.listScope = scope
	return []domain.AccountRow{{Email: "user@example.test", DomainID: &f.scope}, {Email: "admin@example.test", IsAdmin: true}}, nil
}

func TestMailboxListUsesSessionScopeAndWireFields(t *testing.T) {
	fixture := &panelFixture{scope: uuid.New()}
	router := NewRouter(panel.New(fixture, panel.Options{}), auth.NewBanCache(), "")
	req := httptest.NewRequest(http.MethodGet, "/api/v1/mailboxes?domain_id="+uuid.NewString(), nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "test-session"})
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	var accounts []map[string]any
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &accounts) != nil || len(accounts) != 1 {
		t.Fatalf("mailboxes: %d %s", w.Code, w.Body.String())
	}
	if fixture.listScope == nil || *fixture.listScope != fixture.scope {
		t.Fatal("query escaped session domain")
	}
	if accounts[0]["email"] != "user@example.test" || accounts[0]["domain_id"] != fixture.scope.String() || accounts[0]["is_admin"] != false {
		t.Fatalf("mailbox wire fields: %+v", accounts[0])
	}
}

func TestSessionFailureResponses(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{"expired", domain.ErrNotFound, http.StatusUnauthorized},
		{"inactive", domain.ErrCredentials, http.StatusUnauthorized},
		{"database unavailable", errors.New("database unavailable"), http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := &panelFixture{sessionErr: tc.err}
			router := NewRouter(panel.New(fixture, panel.Options{}), auth.NewBanCache(), "")
			req := httptest.NewRequest(http.MethodGet, "/api/v1/mailboxes", nil)
			req.Header.Set("Authorization", "Bearer test-session")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			if w.Code != tc.want || w.Header().Get("Set-Cookie") != "" {
				t.Fatalf("status %d, cookies %v", w.Code, w.Result().Cookies())
			}
		})
	}
}
