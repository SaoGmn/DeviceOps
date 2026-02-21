package repository

import (
	"context"
	"errors"

	"github.com/SaoGmn/deviceops/internal/domain"
	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

var (
	ErrUserDuplicateEmail = errors.New("duplicate email")
	ErrUserNotFound       = errors.New("user not found")
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (repo *UserRepository) Create(ctx context.Context, u *domain.User) error {
	err := repo.db.WithContext(ctx).Create(u).Error
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		const uniqueConflictsErrNo uint16 = 1062
		if mysqlErr.Number == uniqueConflictsErrNo {
			return ErrUserDuplicateEmail
		}
		return err
	}
	return nil
}

func (repo *UserRepository) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	var model domain.User
	err := repo.db.WithContext(ctx).Where("id = ?", id).First(&model).Error
	if err != nil {
		//user not found
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		//db error
		return nil, err
	}
	return &model, nil
}

func (repo *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var model domain.User
	err := repo.db.WithContext(ctx).Where("email = ?", email).First(&model).Error
	if err != nil {
		//user not found
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		//db error
		return nil, err
	}
	return &model, nil
}
