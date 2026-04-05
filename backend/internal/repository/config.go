package repository

import (
	"database/sql"
	"time"

	"github.com/ShekleinAleksey/configuration-service/internal/entity"
	"github.com/jmoiron/sqlx"
)

type configRepository struct {
	db *sqlx.DB
}

type ConfigRepository interface {
	Create(config entity.CreateConfigRequest) (int, error)
	GetConfigByFilter(deviceID int64, limit, offset int) ([]entity.Config, error)
	MarkAsApplied(id int64) error
}

func NewConfigRepository(db *sqlx.DB) ConfigRepository {
	return &configRepository{db: db}
}

func (r *configRepository) Create(config *entity.CreateConfigRequest) error {
	query := `INSERT INTO configs (device_id, version, content) 
              VALUES (?, ?, ?) RETURNING id, created_at`

	err := r.db.QueryRow(query, config.DeviceID, config.Version, config.Content).
		Scan(&config.ID, &config.CreatedAt)

	return err
}

func (r *configRepository) GetConfigByFilter(deviceID int64, limit, offset int) ([]entity.Config, error) {
	query := `SELECT id, device_id, version, content, created_at, applied_at 
              FROM configs WHERE device_id = ? 
              ORDER BY created_at DESC LIMIT ? OFFSET ?`

	rows, err := r.db.Query(query, deviceID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var configs []entity.Config
	for rows.Next() {
		var c entity.Config
		var appliedAt sql.NullTime

		err := rows.Scan(&c.ID, &c.DeviceID, &c.Version, &c.Content, &c.CreatedAt, &appliedAt)
		if err != nil {
			return nil, err
		}

		if appliedAt.Valid {
			c.AppliedAt = &appliedAt.Time
		}

		configs = append(configs, c)
	}

	return configs, nil
}

func (r *configRepository) MarkAsApplied(id int64) error {
	query := `UPDATE configs SET applied_at = ? WHERE id = ? AND applied_at IS NULL`

	now := time.Now()
	result, err := r.db.Exec(query, now, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *configRepository) GetByID(id int64) (*entity.Config, error) {
	var config entity.Config
	var appliedAt sql.NullTime

	query := `SELECT id, device_id, version, content, created_at, applied_at 
              FROM configs WHERE id = ?`

	err := r.db.QueryRow(query, id).Scan(
		&config.ID, &config.DeviceID, &config.Version, &config.Content,
		&config.CreatedAt, &appliedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if appliedAt.Valid {
		config.AppliedAt = &appliedAt.Time
	}

	return &config, err
}
