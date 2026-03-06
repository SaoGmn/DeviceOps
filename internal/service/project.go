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
	ErrProjectNotFound       = errors.New("project not found")
	ErrProjectMemberNotFound = errors.New("project member not found")
	ErrProjectMemberExists   = errors.New("project member already exists")
	ErrInvalidProjectRole    = errors.New("invalid project role")
)

type ProjectService struct {
	projectRepo       domain.ProjectRepository
	projectMemberRepo domain.ProjectMemberRepository
	userRepo          domain.UserRepository
	tx                TransactionManager
}

func NewProjectService(
	projectRepo domain.ProjectRepository,
	projectMemberRepo domain.ProjectMemberRepository,
	userRepo domain.UserRepository,
	tx TransactionManager,
) *ProjectService {
	return &ProjectService{
		projectRepo:       projectRepo,
		projectMemberRepo: projectMemberRepo,
		userRepo:          userRepo,
		tx:                tx,
	}
}

func (svc *ProjectService) CreateProject(ctx context.Context, name string, ownerID int64) (*domain.Project, error) {
	log := logger.GetLoggerFromContext(ctx)
	p := &domain.Project{
		Name:    name,
		OwnerId: ownerID,
	}
	err := svc.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := svc.projectRepo.Create(ctx, p); err != nil {
			log.Error("create project failed", zap.Error(err))
			return err
		}
		member := &domain.ProjectMember{
			ProjectId: p.Id,
			UserId:    ownerID,
			Role:      domain.RoleOwner,
		}
		if err := svc.projectMemberRepo.Create(ctx, member); err != nil {
			if errors.Is(err, repository.ErrProjectMemberDuplicate) {
				log.Warn("project owner already exists", zap.Error(err), zap.Int64("project_id", p.Id))
				return nil
			}
			log.Error("create project owner failed", zap.Error(err), zap.Int64("project_id", p.Id))
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (svc *ProjectService) ListProjectsByUser(ctx context.Context, userID int64) ([]domain.Project, error) {
	log := logger.GetLoggerFromContext(ctx)
	projects, err := svc.projectRepo.ListByUserID(ctx, userID)
	if err != nil {
		log.Error("list projects failed", zap.Error(err), zap.Int64("user_id", userID))
		return nil, err
	}
	return projects, nil
}

func (svc *ProjectService) AddMember(ctx context.Context, projectID, userID int64, role domain.Role) error {
	log := logger.GetLoggerFromContext(ctx)
	if !isValidProjectRole(role) {
		return ErrInvalidProjectRole
	}
	if _, err := svc.projectRepo.GetByID(ctx, projectID); err != nil {
		if errors.Is(err, repository.ErrProjectNotFound) {
			return ErrProjectNotFound
		}
		return err
	}
	if _, err := svc.userRepo.GetByID(ctx, userID); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	member := &domain.ProjectMember{
		ProjectId: projectID,
		UserId:    userID,
		Role:      role,
	}
	if err := svc.projectMemberRepo.Create(ctx, member); err != nil {
		if errors.Is(err, repository.ErrProjectMemberDuplicate) {
			return ErrProjectMemberExists
		}
		log.Error("add project member failed", zap.Error(err), zap.Int64("project_id", projectID), zap.Int64("user_id", userID))
		return err
	}
	return nil
}

func (svc *ProjectService) RemoveMember(ctx context.Context, projectID, userID int64) error {
	log := logger.GetLoggerFromContext(ctx)
	if err := svc.projectMemberRepo.Delete(ctx, projectID, userID); err != nil {
		if errors.Is(err, repository.ErrProjectMemberNotFound) {
			return ErrProjectMemberNotFound
		}
		log.Error("remove project member failed", zap.Error(err), zap.Int64("project_id", projectID), zap.Int64("user_id", userID))
		return err
	}
	return nil
}

func isValidProjectRole(role domain.Role) bool {
	switch role {
	case domain.RoleOwner, domain.RoleAdmin, domain.RoleMember:
		return true
	default:
		return false
	}
}
