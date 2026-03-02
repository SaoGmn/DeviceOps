package repository

import (
	"context"
	"errors"
	"time"

	"github.com/SaoGmn/deviceops/internal/domain"
	"gorm.io/gorm"
)

var (
	ErrDeviceNotFound = errors.New("device not found")
)

type DeviceRepository struct {
	db *gorm.DB
}

func NewDeviceRepository(db *gorm.DB) *DeviceRepository {
	return &DeviceRepository{db: db}
}

func (repo *DeviceRepository) Create(ctx context.Context, d *domain.Device) error {
	now := time.Now()
	d.CTime = now
	d.UTime = now
	return repo.db.WithContext(ctx).Create(d).Error
}

func (repo *DeviceRepository) GetByID(ctx context.Context, id int64) (*domain.Device, error) {
	var d domain.Device
	err := repo.db.WithContext(ctx).Where("id = ?", id).First(&d).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDeviceNotFound
		}
		return nil, err
	}
	return &d, nil
}

func (repo *DeviceRepository) ListByProjectID(ctx context.Context, projectID int64, offset, limit int) ([]domain.Device, error) {
	var devices []domain.Device
	err := repo.db.WithContext(ctx).
		Where("project_id = ?", projectID).
		Offset(offset).
		Limit(limit).
		Find(&devices).Error
	if err != nil {
		return nil, err
	}
	return devices, nil
}

func (repo *DeviceRepository) Update(ctx context.Context, d *domain.Device) error {
	d.UTime = time.Now()
	res := repo.db.WithContext(ctx).Model(&domain.Device{}).Where("id = ?", d.Id).Updates(d)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrDeviceNotFound
	}
	return nil
}

func (repo *DeviceRepository) Delete(ctx context.Context, id int64) error {
	res := repo.db.WithContext(ctx).Where("id = ?", id).Delete(&domain.Device{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrDeviceNotFound
	}
	return nil
}
