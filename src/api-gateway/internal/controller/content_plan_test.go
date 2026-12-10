package controller

import (
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"net/http"
	"net/http/httptest"
	"pp2/internal/clients/content"
	"pp2/internal/models"
	"strings"
	"testing"
)

type planStub struct {
	content.ContentClient
	request *models.UpdateContentPlanRequest
	calls   int
	err     error
}

func (s *planStub) UpdateContentPlan(req *models.UpdateContentPlanRequest) (*models.GetContentPlanResponse, error) {
	s.calls++
	s.request = req
	return &models.GetContentPlanResponse{PlanId: req.PlanID, Items: req.Items}, s.err
}

func (s *planStub) GetContentPlan(req *models.GetContentPlanRequest) (*models.GetContentPlanResponse, error) {
	return &models.GetContentPlanResponse{PlanId: req.PlanID, Items: s.request.Items}, nil
}

// T-13..T-19 / FR-9 / US-10: public API validation and ownership errors.
func TestUpdateContentPlan(t *testing.T) {
	const valid = `{"content_plan_item":[{"title":"Меню","idea":"Новое меню","format":"пост","goal":0,"planned_date":1800000000}]}`
	for _, tc := range []struct {
		name, body, token     string
		err                   error
		wantStatus, wantCalls int
	}{
		{"T-13 save", valid, "Bearer demo", nil, 200, 1},
		{"T-14 empty", `{"content_plan_item":[]}`, "Bearer demo", nil, 400, 0},
		{"T-15 null item", `{"content_plan_item":[null]}`, "Bearer demo", nil, 400, 0},
		{"T-16 malformed", `{`, "Bearer demo", nil, 400, 0},
		{"T-17 unauthorized", valid, "", nil, 401, 0},
		{"T-18 foreign plan", valid, "Bearer demo", status.Error(codes.NotFound, "not found"), 404, 1},
		{"T-19 invalid date", valid, "Bearer demo", status.Error(codes.InvalidArgument, "date out of range"), 400, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stub := &planStub{err: tc.err}
			ctrl, err := NewController(zap.NewNop(), nil, nil, nil, stub)
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPut, "/api/v1/content/plan/plan-1", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", tc.token)
			rec := httptest.NewRecorder()
			ctrl.serv.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus || stub.calls != tc.wantCalls {
				t.Fatalf("status=%d calls=%d body=%s", rec.Code, stub.calls, rec.Body.String())
			}
			if tc.wantStatus == 200 {
				item := stub.request.Items[0]
				if stub.request.PlanID != "plan-1" || stub.request.AccessToken != "demo" || item.Title != "Меню" || item.Goal != 0 || *item.PlannedDate != 1800000000 || !strings.Contains(rec.Body.String(), `"title":"Меню"`) {
					t.Fatalf("incorrect saved payload: %+v", stub.request)
				}
			}
		})
	}
}
