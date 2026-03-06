package domain

import (
	"context"
	"time"
)

type DeviceStatus string

const (
	DeviceStatusUnknown DeviceStatus = "unknown"
	DeviceStatusOnline  DeviceStatus = "online"
	DeviceStatusOffline DeviceStatus = "offline"
)

func IsValidDeviceStatus(status DeviceStatus) bool {
	switch status {
	case DeviceStatusUnknown, DeviceStatusOnline, DeviceStatusOffline:
		return true
	default:
		return false
	}
}

type Device struct {
	Id          int64        `gorm:"primaryKey,autoIncrement"`
	ProjectId   int64        `gorm:"not null;index"`
	Name        string       `gorm:"type:varchar(128);not null"`
	Description string       `gorm:"type:varchar(512)"`
	Status      DeviceStatus `gorm:"type:varchar(32);not null;default:'unknown'"`
	LastSeenAt  *time.Time
	CTime       time.Time
	UTime       time.Time
}

type DeviceRepository interface {
	Create(ctx context.Context, d *Device) error
	GetByID(ctx context.Context, id int64) (*Device, error)
	ListByProjectID(ctx context.Context, projectID int64, offset, limit int) ([]Device, error)
	Update(ctx context.Context, d *Device) error
	Delete(ctx context.Context, id int64) error
}
