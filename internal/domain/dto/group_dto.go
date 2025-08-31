package dto

type GroupDto struct {
	Id           int32       `json:"id"`
	EventId      int32       `json:"eventId"`
	EventName    string      `json:"eventName"`
	Category     string      `json:"category"`
	CapacityLeft int8        `json:"capacity_left"`
	Players      []PlayerDto `json:"players"`
}
