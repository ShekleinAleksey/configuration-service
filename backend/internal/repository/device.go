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
	GetDeviceByFilter(isActive *bool, search string) ([]entity.Device, error)
}

func NewDeviceRepository(db *sqlx.DB) DeviceRepository {
	return &deviceRepository{db: db}
}

func (r *deviceRepository) Create(device entity.CreateDeviceRequest) (int, error) {
	var id int
	err := r.db.QueryRow("INSERT INTO device (host, ip, location, is_active) VALUES ($1, $2, $3, $4) RETURNING id", device.Hostname, device.IP, device.Location, device.IsActive).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (r *deviceRepository) GetDeviceByFilter(isActive *bool, search string) ([]entity.Device, error) {
	query := `SELECT * FROM devices WHERE 1=1`
	args := []interface{}{}

	if isActive != nil {
		query += " AND is_active = ?"
		args = append(args, *isActive)
	}

	if search != "" {
		query += " AND hostname LIKE ?"
		args = append(args, "%"+search+"%")
	}

	query += " ORDER BY created_at DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var devices []entity.Device
	for rows.Next() {
		var d entity.Device
		err := rows.Scan(&d.ID, &d.Hostname, &d.IP, &d.Location, &d.IsActive, &d.CreatedAt)
		if err != nil {
			return nil, err
		}
		devices = append(devices, d)
	}

	return devices, nil
}
