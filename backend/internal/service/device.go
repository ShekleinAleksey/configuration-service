package service

import (
	"fmt"

	"github.com/ShekleinAleksey/configuration-service/internal/entity"
	"github.com/ShekleinAleksey/configuration-service/internal/repository"
)

type DeviceService interface {
	GetDevices(isActive *bool, search string) ([]entity.Device, error)
	CreateDevice(device *entity.CreateDeviceRequest) (int, error)
}

type deviceService struct {
	repo repository.DeviceRepository
}

func NewDeviceService(repo repository.DeviceRepository) DeviceService {
	return &deviceService{repo: repo}
}

func (s *deviceService) CreateDevice(device *entity.CreateDeviceRequest) (int, error) {
	id, err := s.repo.Create(*device)
	if err != nil {
		return id, fmt.Errorf("failed to create device: %w", err)
	}

	return id, nil
}

func (s *deviceService) GetDevices(isActive *bool, search string) ([]entity.Device, error) {
	return s.repo.GetDeviceByFilter(isActive, search)
}
