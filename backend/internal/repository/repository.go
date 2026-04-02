package repository

import "github.com/jmoiron/sqlx"

type Repository struct {
	DeviceRepository DeviceRepository
	ConfigRepository ConfigRepository
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		DeviceRepository: NewDeviceRepository(db),
		ConfigRepository: NewConfigRepository(db),
	}
}
