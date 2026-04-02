package entity

import "time"

type Config struct {
	ID        int64      `json:"id"`
	DeviceID  int64      `json:"device_id"`
	Version   string     `json:"version"`
	Content   string     `json:"content"`
	CreatedAt time.Time  `json:"created_at"`
	AppliedAt *time.Time `json:"applied_at,omitempty"`
}

type CreateConfigRequest struct {
	Version string `json:"version" validate:"required"`
	Content string `json:"content" validate:"required"`
}
