package dto

import "time"

type EnrollmentDto struct {
	PlayerName     string    `json:"playerName"`
	EventName      string    `json:"eventName"`
	PlayerId       int32     `json:"playerId"`
	EventId        int32     `json:"eventId"`
	GroupId        int32     `json:"groupId"`
	Message        string    `json:"message"`
	EnrollmentDate time.Time `json:"enrollmentDate"`
}
