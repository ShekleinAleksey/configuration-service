package service

import "github.com/ShekleinAleksey/configuration-service/internal/repository"

type Service struct {
	DeviceService DeviceService
	ConfigService ConfigService
}

func NewService(r *repository.Repository) *Service {
	return &Service{
		DeviceService: NewDeviceService(r.DeviceRepository),
		ConfigService: NewConfigService(r.ConfigRepository),
	}
}
