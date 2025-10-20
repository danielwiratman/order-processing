package models

type CreateOrderRequest struct {
	ItemId string `json:"item_id" validate:"required"`
}
