package controller

import (
	"github.com/labstack/echo/v4"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"net/http"
	"pp2/internal/domain"
	"pp2/internal/models"
	"strings"
)

func rpcError(c echo.Context, err error) error {
	st := status.Convert(err)
	code := http.StatusInternalServerError
	switch st.Code() {
	case codes.InvalidArgument:
		code = http.StatusBadRequest
	case codes.Unauthenticated:
		code = http.StatusUnauthorized
	case codes.PermissionDenied:
		code = http.StatusForbidden
	case codes.NotFound:
		code = http.StatusNotFound
	case codes.ResourceExhausted:
		code = http.StatusConflict
	case codes.Unavailable, codes.DeadlineExceeded:
		code = http.StatusBadGateway
	}
	message := st.Message()
	if code >= 500 {
		message = "Сервис временно недоступен, попробуйте позже"
	}
	return c.JSON(code, map[string]string{"error": message})
}

func (ctrl *Controller) handleUpdateContentPlan(c echo.Context) error {
	parts := strings.SplitN(c.Request().Header.Get("Authorization"), " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing or invalid Authorization header"})
	}
	var body struct {
		Items []*domain.ContentPlanItem `json:"content_plan_item"`
	}
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request payload"})
	}
	if len(body.Items) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "В плане должна остаться хотя бы одна идея"})
	}
	items := make([]*models.ContentPlanItem, 0, len(body.Items))
	for _, item := range body.Items {
		if item == nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid plan item"})
		}
		date := item.PlannedDate
		items = append(items, &models.ContentPlanItem{Title: item.Title, Idea: item.Idea, Format: item.Format, Goal: models.PostGoal(item.Goal), PlannedDate: &date})
	}
	response, err := ctrl.content.UpdateContentPlan(&models.UpdateContentPlanRequest{PlanID: c.Param("id"), AccessToken: parts[1], Items: items})
	if err != nil {
		return rpcError(c, err)
	}
	return writeContentPlan(c, response)
}
