package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pp2/internal/clients/business"
	"pp2/internal/clients/content"
	"pp2/internal/models"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type postBusinessStub struct {
	business.BusinessClient
	calls int
	err   error
}

func (s *postBusinessStub) GetBusiness(req *models.GetBusinessRequest) (*models.GetBusinessResponse, error) {
	s.calls++
	if s.err != nil {
		return nil, s.err
	}
	return &models.GetBusinessResponse{Business: &models.Business{ID: req.BusinessID, Name: "Кофейня Acme"}}, nil
}

type postContentStub struct {
	content.ContentClient
	calls int
	req   *models.GenerateBusinessPostRequest
	err   error
}

func (s *postContentStub) GenerateBusinessPost(req *models.GenerateBusinessPostRequest) (*models.GenerateBusinessPostResponse, error) {
	s.calls++
	s.req = req
	if s.err != nil {
		return nil, s.err
	}
	return &models.GenerateBusinessPostResponse{GeneratedPost: "Новое осеннее меню", Message: "saved"}, nil
}

// T-3..T-12 / CR-1 / FR-8 / US-9: exercise the public HTTP route.
func TestGenerateBusinessPost(t *testing.T) {
	for _, tc := range []struct {
		name, body, token, wantError                    string
		businessErr, contentErr                         error
		wantStatus, wantBusinessCalls, wantContentCalls int
	}{
		{name: "T-3 success", body: `{"description":"  Осеннее меню  ","goal":1,"tone":"friendly"}`, token: "Bearer demo-token", wantStatus: 200, wantBusinessCalls: 1, wantContentCalls: 1},
		{name: "T-4 empty", body: `{"description":""}`, token: "Bearer demo-token", wantStatus: 400, wantError: "Описание поста обязательно"},
		{name: "T-5 whitespace", body: `{"description":" \t\n "}`, token: "Bearer demo-token", wantStatus: 400, wantError: "Описание поста обязательно"},
		{name: "T-6 missing", body: `{}`, token: "Bearer demo-token", wantStatus: 400, wantError: "Описание поста обязательно"},
		{name: "T-7 invalid JSON", body: `{"description":`, token: "Bearer demo-token", wantStatus: 400, wantError: "invalid request payload"},
		{name: "T-8 no token", body: `{"description":"Меню"}`, wantStatus: 401, wantError: "missing Authorization header"},
		{name: "T-9 foreign business", body: `{"description":"Меню"}`, token: "Bearer demo-token", businessErr: status.Error(codes.PermissionDenied, "access denied"), wantStatus: 403, wantError: "access denied", wantBusinessCalls: 1},
		{name: "T-10 service validation", body: `{"description":"Меню"}`, token: "Bearer demo-token", contentErr: status.Error(codes.InvalidArgument, "invalid goal"), wantStatus: 400, wantError: "invalid goal", wantBusinessCalls: 1, wantContentCalls: 1},
		{name: "T-11 expired token", body: `{"description":"Меню"}`, token: "Bearer demo-token", contentErr: status.Error(codes.Unauthenticated, "expired token"), wantStatus: 401, wantError: "expired token", wantBusinessCalls: 1, wantContentCalls: 1},
		{name: "T-12 unavailable", body: `{"description":"Меню"}`, token: "Bearer demo-token", contentErr: status.Error(codes.Unavailable, "provider down"), wantStatus: 502, wantError: "Не удалось сгенерировать пост, попробуйте позже", wantBusinessCalls: 1, wantContentCalls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bus := &postBusinessStub{err: tc.businessErr}
			gen := &postContentStub{err: tc.contentErr}
			ctrl, err := NewController(zap.NewNop(), nil, nil, bus, gen)
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/content/generate_post/business-1", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			if tc.token != "" {
				req.Header.Set("Authorization", tc.token)
			}
			rec := httptest.NewRecorder()
			ctrl.serv.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status=%d, want=%d, body=%s", rec.Code, tc.wantStatus, rec.Body.String())
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body["error"] != tc.wantError {
				t.Fatalf("error=%q, want=%q", body["error"], tc.wantError)
			}
			if bus.calls != tc.wantBusinessCalls || gen.calls != tc.wantContentCalls {
				t.Fatalf("downstream calls: business=%d content=%d", bus.calls, gen.calls)
			}
			if tc.wantStatus == 200 {
				if body["generated_post"] != "Новое осеннее меню" || gen.req.Description != "Осеннее меню" || gen.req.Goal != 1 || *gen.req.Tone != "friendly" || gen.req.AccessToken != "demo-token" || gen.req.BusinessInfo.ID != "business-1" {
					t.Fatalf("unexpected result or forwarded request: %v %+v", body, gen.req)
				}
			}
		})
	}
}
