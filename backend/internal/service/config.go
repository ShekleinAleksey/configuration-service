package service

import (
	"errors"

	"github.com/ShekleinAleksey/configuration-service/internal/entity"
	"github.com/ShekleinAleksey/configuration-service/internal/repository"
)

type ConfigService interface {
	CreateConfig(deviceID int64, req *entity.CreateConfigRequest) (*entity.Config, error)
	GetConfigs(deviceID int64, page, pageSize int) ([]entity.Config, error)
	MarkAsApplied(configID int64) error
}

type configService struct {
	repo repository.ConfigRepository
}

func NewConfigService(repo repository.ConfigRepository) ConfigService {
	return &configService{repo: repo}
}

func (s *configService) CreateConfig(deviceID int64, req *entity.CreateConfigRequest) (*entity.Config, error) {
	// Проверяем существование устройства
	_, err := s.deviceRepo.GetByID(deviceID)
	if err != nil {
		return nil, errors.New("device not found")
	}

	config := &entity.Config{
		DeviceID: deviceID,
		Version:  req.Version,
		Content:  req.Content,
	}

	err = s.repo.Create(config)
	return config, err
}

func (s *configService) GetConfigs(deviceID int64, page, pageSize int) ([]entity.Config, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	return s.repo.GetByDevice(deviceID, pageSize, offset)
}

func (s *configService) MarkAsApplied(configID int64) error {
	// Проверяем существование конфигурации
	config, err := s.repo.GetByID(configID)
	if err != nil {
		return err
	}
	if config == nil {
		return errors.New("config not found")
	}

	return s.repo.MarkAsApplied(configID)
}
