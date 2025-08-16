package dto

type CreateParcelDTO struct {
	Name      string `json:"name" binding:"required"`
	Sender    string `json:"sender" binding:"required"`
	ArrivalAt string `json:"arrival_at" binding:"required"`
}

type UpdateParcelDTO struct {
	Name       string `json:"name" binding:"required"`
	Sender     string `json:"sender" binding:"required"`
	ArrivalAt  string `json:"arrival_at" binding:"required"`
	PickedUpAt string `json:"picked_up_at"`
	Status     bool   `json:"status" binding:"required"`
}