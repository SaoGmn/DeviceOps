package domain

import (
	"context"
	"time"
)

type Role string

const (
	RoleOwner  Role = "owner"
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

type Action string

const (
	ActionProjectRead         Action = "project.read"
	ActionProjectMemberAdd    Action = "project.member.add"
	ActionProjectMemberRemove Action = "project.member.remove"
	ActionProjectMemberUpdate Action = "project.member.update"
	ActionDeviceRead          Action = "device.read"
	ActionDeviceCreate        Action = "device.create"
	ActionDeviceUpdate        Action = "device.update"
	ActionDeviceDelete        Action = "device.delete"
)

type Project struct {
	Id      int64  `gorm:"primaryKey,autoIncrement"`
	Name    string `gorm:"type:varchar(128);not null"`
	OwnerId int64  `gorm:"not null"`
	CTime   time.Time
	UTime   time.Time
}

type ProjectMember struct {
	Id        int64 `gorm:"primaryKey,autoIncrement"`
	ProjectId int64 `gorm:"not null;index:idx_project_user,unique"`
	UserId    int64 `gorm:"not null;index:idx_project_user,unique"`
	Role      Role  `gorm:"type:varchar(16);not null"`
	CTime     time.Time
}

type ProjectRepository interface {
	Create(ctx context.Context, p *Project) error
	GetByID(ctx context.Context, id int64) (*Project, error)
	ListByUserID(ctx context.Context, userID int64) ([]Project, error)
}

type ProjectMemberRepository interface {
	Create(ctx context.Context, pm *ProjectMember) error
	GetRole(ctx context.Context, projectID, userID int64) (Role, error)
	Delete(ctx context.Context, projectID, userID int64) error
}
