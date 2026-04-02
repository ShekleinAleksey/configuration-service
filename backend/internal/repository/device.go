package repository

import (
	"github.com/ShekleinAleksey/configuration-service/internal/entity"
	"github.com/jmoiron/sqlx"
)

type deviceRepository struct {
	db *sqlx.DB
}

type DeviceRepository interface {
	Create(device entity.CreateDeviceRequest) (int, error)
	GetDeviceByFilter(device entity.CreateDeviceRequest) ([]entity.Device, error)
}

func NewDeviceRepository(db *sqlx.DB) DeviceRepository {
	return &deviceRepository{db: db}
}

func (r *deviceRepository) Create(device entity.CreateDeviceRequest) (int, error) {
}

func (r *deviceRepository) GetDeviceByFilter(device entity.CreateDeviceRequest) ([]entity.Device, error) {
}
