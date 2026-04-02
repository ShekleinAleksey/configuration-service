package entity

import "time"

type Device struct {
	ID        int64     `json:"id"`
	Hostname  string    `json:"hostname"`
	IP        string    `json:"ip"`
	Location  string    `json:"location"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateDeviceRequest struct {
	Hostname string `json:"hostname" validate:"required"`
	IP       string `json:"ip" validate:"required"`
	Location string `json:"location"`
	IsActive bool   `json:"is_active"`
}
