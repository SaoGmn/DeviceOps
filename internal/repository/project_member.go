package repository

import (
	"context"
	"errors"
	"time"

	"github.com/SaoGmn/deviceops/internal/domain"
	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

var (
	ErrProjectMemberNotFound  = errors.New("project member not found")
	ErrProjectMemberDuplicate = errors.New("project member duplicate")
)

type ProjectMemberRepository struct {
	*BaseRepository
}

func NewProjectMemberRepository(base *BaseRepository) *ProjectMemberRepository {
	return &ProjectMemberRepository{
		BaseRepository: base,
	}
}

func (repo *ProjectMemberRepository) Create(ctx context.Context, pm *domain.ProjectMember) error {
	pm.CTime = time.Now()
	err := repo.GetDB(ctx).Create(pm).Error
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		const uniqueConflictsErrNo uint16 = 1062
		if mysqlErr.Number == uniqueConflictsErrNo {
			return ErrProjectMemberDuplicate
		}
		return err
	}
	return nil
}

func (repo *ProjectMemberRepository) GetRole(ctx context.Context, projectID, userID int64) (domain.Role, error) {
	var pm domain.ProjectMember
	err := repo.GetDB(ctx).
		Where("project_id = ? AND user_id = ?", projectID, userID).
		First(&pm).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", ErrProjectMemberNotFound
		}
		return "", err
	}
	return pm.Role, nil
}

func (repo *ProjectMemberRepository) Delete(ctx context.Context, projectID, userID int64) error {
	res := repo.GetDB(ctx).
		Where("project_id = ? AND user_id = ?", projectID, userID).
		Delete(&domain.ProjectMember{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrProjectMemberNotFound
	}
	return nil
}
