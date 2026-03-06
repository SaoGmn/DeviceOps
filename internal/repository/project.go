package repository

import (
	"context"
	"errors"
	"time"

	"github.com/SaoGmn/deviceops/internal/domain"
	"gorm.io/gorm"
)

var (
	ErrProjectNotFound = errors.New("project not found")
)

type ProjectRepository struct {
	*BaseRepository
}

func NewProjectRepository(base *BaseRepository) *ProjectRepository {
	return &ProjectRepository{
		BaseRepository: base,
	}
}

func (repo *ProjectRepository) Create(ctx context.Context, p *domain.Project) error {
	now := time.Now()
	p.CTime = now
	p.UTime = now
	return repo.GetDB(ctx).WithContext(ctx).Create(p).Error
}

func (repo *ProjectRepository) GetByID(ctx context.Context, id int64) (*domain.Project, error) {
	var p domain.Project
	err := repo.GetDB(ctx).WithContext(ctx).Where("id = ?", id).First(&p).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (repo *ProjectRepository) ListByUserID(ctx context.Context, userID int64) ([]domain.Project, error) {
	var projects []domain.Project
	err := repo.GetDB(ctx).WithContext(ctx).
		Table("projects").
		Joins("JOIN project_members pm ON pm.project_id = projects.id").
		Where("pm.user_id = ?", userID).
		Find(&projects).Error
	if err != nil {
		return nil, err
	}
	return projects, nil
}
