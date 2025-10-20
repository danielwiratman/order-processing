package order

import (
	"log/slog"
	"net/http"

	"order-processing/internal/models"
	"order-processing/pkg/betools"
)

type Controller struct {
	svc *Service
}

func NewController(svc *Service) *Controller {
	return &Controller{svc: svc}
}

func (c *Controller) GetRoutes() []betools.Route {
	return []betools.Route{
		{
			Method:      "POST",
			Pattern:     "/orders",
			HandlerFunc: c.handleCreate,
			Middlewares: []betools.Middleware{
				betools.BodyParser[models.CreateOrderRequest](),
			},
		},
	}
}

func (c *Controller) handleCreate(w http.ResponseWriter, r *http.Request) {
	req := betools.GetBodyCtx[models.CreateOrderRequest](r)

	if err := c.svc.CreateOrder(req); err != nil {
		slog.Error("failed to create order", "error", err)
		betools.SendErrorResponse(w, http.StatusBadRequest, "failed to create order")
		return
	}

	slog.Info("order created")
	betools.SendCreatedResponse(w, "order created")
}
