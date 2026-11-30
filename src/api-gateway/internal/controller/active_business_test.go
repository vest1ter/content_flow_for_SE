package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
	"pp2/internal/clients/business"
	"pp2/internal/models"
)

type activeBusinessStub struct {
	business.BusinessClient
	token string
	calls int
}

func (stub *activeBusinessStub) GetActiveBusiness(req *models.GetActiveBusinessRequest) (*models.GetActiveBusinessResponse, error) {
	stub.calls++
	stub.token = req.AccessToken
	return &models.GetActiveBusinessResponse{Business: &models.Business{
		ID: "cde59fb4-8340-4f4a-b8f9-a45868c7be49", Name: "Кофейня Acme", IsActive: true,
	}}, nil
}

func requestActiveBusiness(t *testing.T, stub *activeBusinessStub, authorization string) *httptest.ResponseRecorder {
	t.Helper()
	ctrl, err := NewController(zap.NewNop(), nil, nil, stub, nil)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/business/active", nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	ctrl.serv.ServeHTTP(rec, req)
	return rec
}

func TestActiveBusinessReturnsSelectedProfile(t *testing.T) {
	stub := &activeBusinessStub{}
	rec := requestActiveBusiness(t, stub, "Bearer demo-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body struct {
		Business struct {
			ID     string
			Name   string
			Active bool `json:"is_active"`
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Business.ID != "cde59fb4-8340-4f4a-b8f9-a45868c7be49" || body.Business.Name != "Кофейня Acme" || !body.Business.Active {
		t.Fatalf("unexpected business: %+v", body.Business)
	}
	if stub.calls != 1 || stub.token != "demo-token" {
		t.Fatalf("unexpected business request: %+v", stub)
	}
}

func TestActiveBusinessRequiresAuthorization(t *testing.T) {
	stub := &activeBusinessStub{}
	rec := requestActiveBusiness(t, stub, "")
	const wantStatus = http.StatusUnauthorized
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d", rec.Code, wantStatus)
	}
	var body struct{ Error string }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error != "missing Authorization header" || stub.calls != 0 {
		t.Fatalf("error = %q, business calls = %d", body.Error, stub.calls)
	}
}
