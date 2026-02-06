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

type UserModel struct {
	Id       int64  `gorm:"primaryKey,autoIncrement"`
	Email    string `gorm:"unique"`
	Password string

	//创建时间，毫秒数
	CTime time.Time
	//更新时间，毫秒数
	UTime time.Time
}

func (repo *UserRepository) Create(ctx context.Context, u *domain.User) error {
	now := time.Now()
	model := UserModel{
		Email:    u.Email,
		Password: u.Password,
		CTime:    now,
		UTime:    now,
	}
	err := repo.db.WithContext(ctx).Create(&model).Error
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

func (repo *UserRepository) GetByID(ctx context.Context, id int64) (domain.User, error) {
	var model UserModel
	err := repo.db.WithContext(ctx).Where("id = ?", id).First(&model).Error
	if err != nil {
		//user not found
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.User{}, err
		}
		//db error
		return domain.User{}, err
	}
	return domain.User{
		Id:       model.Id,
		Email:    model.Email,
		Password: model.Password,
		CTime:    model.CTime,
		UTime:    model.UTime,
	}, nil
}

func (repo *UserRepository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	var model UserModel
	err := repo.db.WithContext(ctx).Where("email = ?", email).First(&model).Error
	if err != nil {
		//user not found
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.User{}, err
		}
		//db error
		return domain.User{}, err
	}
	return domain.User{
		Id:       model.Id,
		Email:    model.Email,
		Password: model.Password,
		CTime:    model.CTime,
		UTime:    model.UTime,
	}, nil
}
