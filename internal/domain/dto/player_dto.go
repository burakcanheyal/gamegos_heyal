package dto

type PlayerDto struct {
	Id       int32
	Username string `json:"username" validate:"required,gte=1,lte=32"`
	Email    string `json:"email" validate:"required,email"`
	Level    int8   `json:"level" validate:"required,gte=1,lte=99,number"`
}
