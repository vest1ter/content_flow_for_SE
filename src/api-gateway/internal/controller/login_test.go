package controller

import (
	"go.uber.org/zap"
	"net/http"
	"net/http/httptest"
	"pp2/internal/clients/auth"
	"pp2/internal/models"
	"strings"
	"testing"
)

type loginStub struct {
	auth.AuthClient
	calls int
	email string
}

func (s *loginStub) LoginUser(req *models.AuthLoginUserRequest) (*models.AuthLoginUserResponse, error) {
	s.calls++
	s.email = req.Username
	return &models.AuthLoginUserResponse{Confirmed: true, AccessToken: "demo-access", RefreshToken: "demo-refresh"}, nil
}

// T-20..T-22 / FR-2: the username JSON field accepts email only.
func TestEmailOnlyLogin(t *testing.T) {
	for _, tc := range []struct {
		name, body    string
		status, calls int
	}{
		{"T-20 email", `{"username":" owner@example.com ","password":"Coffee2026"}`, 200, 1},
		{"T-21 nickname", `{"username":"owner","password":"Coffee2026"}`, 400, 0},
		{"T-22 missing email", `{"password":"Coffee2026"}`, 400, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stub := &loginStub{}
			ctrl, err := NewController(zap.NewNop(), nil, stub, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			ctrl.serv.ServeHTTP(rec, req)
			if rec.Code != tc.status || stub.calls != tc.calls {
				t.Fatalf("status=%d calls=%d body=%s", rec.Code, stub.calls, rec.Body.String())
			}
			if tc.calls == 1 && stub.email != "owner@example.com" {
				t.Fatalf("email=%q", stub.email)
			}
			if tc.status == 400 && !strings.Contains(rec.Body.String(), "Вход возможен только по email") {
				t.Fatalf("body=%s", rec.Body.String())
			}
		})
	}
}
