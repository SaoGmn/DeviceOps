package service

import (
	"context"
	"errors"

	"github.com/SaoGmn/deviceops/internal/domain"
	"github.com/SaoGmn/deviceops/internal/infra/logger"
	"github.com/SaoGmn/deviceops/internal/repository"
	"go.uber.org/zap"
)

var (
	ErrDeviceNotFound = errors.New("device not found")
)

type DeviceService struct {
	projectRepo domain.ProjectRepository
	deviceRepo  domain.DeviceRepository
}

func NewDeviceService(projectRepo domain.ProjectRepository, deviceRepo domain.DeviceRepository) *DeviceService {
	return &DeviceService{
		projectRepo: projectRepo,
		deviceRepo:  deviceRepo,
	}
}

func (svc *DeviceService) Create(ctx context.Context, projectID int64, name, description string) (*domain.Device, error) {
	log := logger.GetLoggerFromContext(ctx)
	if _, err := svc.projectRepo.GetByID(ctx, projectID); err != nil {
		if errors.Is(err, repository.ErrProjectNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}
	d := &domain.Device{
		ProjectId:   projectID,
		Name:        name,
		Description: description,
		Status:      domain.DeviceStatusUnknown,
	}
	if err := svc.deviceRepo.Create(ctx, d); err != nil {
		log.Error("create device failed", zap.Error(err), zap.Int64("project_id", projectID))
		return nil, err
	}
	return d, nil
}

func (svc *DeviceService) GetByID(ctx context.Context, projectID, deviceID int64) (*domain.Device, error) {
	d, err := svc.deviceRepo.GetByID(ctx, deviceID)
	if err != nil {
		if errors.Is(err, repository.ErrDeviceNotFound) {
			return nil, ErrDeviceNotFound
		}
		return nil, err
	}
	if d.ProjectId != projectID {
		return nil, ErrDeviceNotFound
	}
	return d, nil
}

func (svc *DeviceService) ListByProject(ctx context.Context, projectID int64, page, size int) ([]domain.Device, error) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 20
	}
	offset := (page - 1) * size
	return svc.deviceRepo.ListByProjectID(ctx, projectID, offset, size)
}

func (svc *DeviceService) Update(ctx context.Context, cmd UpdateDeviceCommand) error {
	d, err := svc.deviceRepo.GetByID(ctx, cmd.DeviceID)
	if err != nil {
		if errors.Is(err, repository.ErrDeviceNotFound) {
			return ErrDeviceNotFound
		}
		return err
	}
	if d.ProjectId != cmd.ProjectID {
		return ErrDeviceNotFound
	}
	if cmd.Name != nil {
		d.Name = *cmd.Name
	}
	if cmd.Description != nil {
		d.Description = *cmd.Description
	}
	if err = svc.deviceRepo.Update(ctx, d); err != nil {
		if errors.Is(err, repository.ErrDeviceNotFound) {
			return ErrDeviceNotFound
		}
		return err
	}
	return nil
}

func (svc *DeviceService) Delete(ctx context.Context, projectID, deviceID int64) error {
	d, err := svc.deviceRepo.GetByID(ctx, deviceID)
	if err != nil {
		if errors.Is(err, repository.ErrDeviceNotFound) {
			return ErrDeviceNotFound
		}
		return err
	}
	if d.ProjectId != projectID {
		return ErrDeviceNotFound
	}
	if err = svc.deviceRepo.Delete(ctx, deviceID); err != nil {
		if errors.Is(err, repository.ErrDeviceNotFound) {
			return ErrDeviceNotFound
		}
		return err
	}
	return nil
}
