package dto

type EventDto struct {
	Id     int32
	Name   string `json:"name" validate:"required,gte=1,lte=32"`
	Status int8
}
