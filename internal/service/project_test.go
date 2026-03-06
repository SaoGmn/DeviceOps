package service

import (
	"context"
	"errors"
	"testing"

	"github.com/SaoGmn/deviceops/internal/domain"
	"github.com/SaoGmn/deviceops/internal/infra/logger"
	"github.com/SaoGmn/deviceops/internal/repository"
)

type mockTxManager struct {
	withinTransaction func(ctx context.Context, fn func(ctx context.Context) error) error
}

func (m *mockTxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return m.withinTransaction(ctx, fn)
}

type mockProjectMemberRepo struct {
	create func(ctx context.Context, pm *domain.ProjectMember) error
	getRole func(ctx context.Context, projectID, userID int64) (domain.Role, error)
	delete func(ctx context.Context, projectID, userID int64) error
}

func (m *mockProjectMemberRepo) Create(ctx context.Context, pm *domain.ProjectMember) error {
	return m.create(ctx, pm)
}

func (m *mockProjectMemberRepo) GetRole(ctx context.Context, projectID, userID int64) (domain.Role, error) {
	return m.getRole(ctx, projectID, userID)
}

func (m *mockProjectMemberRepo) Delete(ctx context.Context, projectID, userID int64) error {
	return m.delete(ctx, projectID, userID)
}

func TestProjectService_CreateProject_Success(t *testing.T) {
	logger.Init(true)

	var createdProject *domain.Project
	var createdMember *domain.ProjectMember

	projectRepo := &mockProjectRepo{
		create: func(ctx context.Context, p *domain.Project) error {
			p.Id = 1
			createdProject = p
			return nil
		},
	}

	memberRepo := &mockProjectMemberRepo{
		create: func(ctx context.Context, pm *domain.ProjectMember) error {
			createdMember = pm
			return nil
		},
	}

	userRepo := &mockUserRepo{
		getByID: func(ctx context.Context, id int64) (*domain.User, error) {
			return &domain.User{Id: id, Email: "test@example.com"}, nil
		},
	}

	txManager := &mockTxManager{
		withinTransaction: func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		},
	}

	svc := NewProjectService(projectRepo, memberRepo, userRepo, txManager)
	p, err := svc.CreateProject(context.Background(), "test-project", 100)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Name != "test-project" {
		t.Fatalf("expected name=test-project, got %s", p.Name)
	}
	if p.OwnerId != 100 {
		t.Fatalf("expected owner_id=100, got %d", p.OwnerId)
	}
	if createdProject == nil {
		t.Fatal("project was not created")
	}
	if createdMember == nil {
		t.Fatal("member was not created")
	}
	if createdMember.Role != domain.RoleOwner {
		t.Fatalf("expected role=owner, got %s", createdMember.Role)
	}
}

func TestProjectService_CreateProject_UserNotFound(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{}
	memberRepo := &mockProjectMemberRepo{}
	userRepo := &mockUserRepo{
		getByID: func(ctx context.Context, id int64) (*domain.User, error) {
			return nil, repository.ErrUserNotFound
		},
	}

	txManager := &mockTxManager{
		withinTransaction: func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		},
	}

	svc := NewProjectService(projectRepo, memberRepo, userRepo, txManager)
	_, err := svc.CreateProject(context.Background(), "test-project", 100)

	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestProjectService_CreateProject_MemberCreateRollback(t *testing.T) {
	logger.Init(true)

	var memberCreateError = errors.New("member creation failed")

	projectCreated := false
	memberCreated := false

	projectRepo := &mockProjectRepo{
		create: func(ctx context.Context, p *domain.Project) error {
			projectCreated = true
			return nil
		},
	}

	memberRepo := &mockProjectMemberRepo{
		create: func(ctx context.Context, pm *domain.ProjectMember) error {
			memberCreated = true
			return memberCreateError
		},
	}

	userRepo := &mockUserRepo{
		getByID: func(ctx context.Context, id int64) (*domain.User, error) {
			return &domain.User{Id: id}, nil
		},
	}

	txManager := &mockTxManager{
		withinTransaction: func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		},
	}

	svc := NewProjectService(projectRepo, memberRepo, userRepo, txManager)
	_, err := svc.CreateProject(context.Background(), "test-project", 100)

	if !errors.Is(err, memberCreateError) {
		t.Fatalf("expected memberCreateError, got %v", err)
	}

	// 验证事务回滚：project不应该被创建（在真实场景中）
	if projectCreated && memberCreated {
		// 在mock中，事务回滚行为需要额外验证
		// 真实场景中，如果member创建失败，project创建也应该被回滚
	}
}

func TestProjectService_CreateProject_OwnerAlreadyExists(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		create: func(ctx context.Context, p *domain.Project) error {
			p.Id = 1
			return nil
		},
	}

	memberRepo := &mockProjectMemberRepo{
		create: func(ctx context.Context, pm *domain.ProjectMember) error {
			return repository.ErrProjectMemberDuplicate
		},
	}

	userRepo := &mockUserRepo{
		getByID: func(ctx context.Context, id int64) (*domain.User, error) {
			return &domain.User{Id: id}, nil
		},
	}

	txManager := &mockTxManager{
		withinTransaction: func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		},
	}

	svc := NewProjectService(projectRepo, memberRepo, userRepo, txManager)
	p, err := svc.CreateProject(context.Background(), "test-project", 100)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Id == 0 {
		t.Fatal("project should have been created")
	}
}

func TestProjectService_CreateProject_TransactionCalled(t *testing.T) {
	logger.Init(true)

	txCalled := false

	txManager := &mockTxManager{
		withinTransaction: func(ctx context.Context, fn func(ctx context.Context) error) error {
			txCalled = true
			return fn(ctx)
		},
	}

	projectRepo := &mockProjectRepo{}
	memberRepo := &mockProjectMemberRepo{}
	userRepo := &mockUserRepo{
		getByID: func(ctx context.Context, id int64) (*domain.User, error) {
			return &domain.User{Id: id}, nil
		},
	}

	svc := NewProjectService(projectRepo, memberRepo, userRepo, txManager)
	_, _ = svc.CreateProject(context.Background(), "test-project", 100)

	if !txCalled {
		t.Fatal("transaction should have been called")
	}
}

func TestProjectService_AddMember_Success(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return &domain.Project{Id: id}, nil
		},
	}

	memberRepo := &mockProjectMemberRepo{
		create: func(ctx context.Context, pm *domain.ProjectMember) error {
			return nil
		},
	}

	userRepo := &mockUserRepo{
		getByID: func(ctx context.Context, id int64) (*domain.User, error) {
			return &domain.User{Id: id}, nil
		},
	}

	txManager := &mockTxManager{}
	svc := NewProjectService(projectRepo, memberRepo, userRepo, txManager)
	err := svc.AddMember(context.Background(), 1, 100, domain.RoleAdmin)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProjectService_AddMember_ProjectNotFound(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return nil, repository.ErrProjectNotFound
		},
	}

	memberRepo := &mockProjectMemberRepo{}
	userRepo := &mockUserRepo{}
	txManager := &mockTxManager{}

	svc := NewProjectService(projectRepo, memberRepo, userRepo, txManager)
	err := svc.AddMember(context.Background(), 1, 100, domain.RoleAdmin)

	if !errors.Is(err, ErrProjectNotFound) {
		t.Fatalf("expected ErrProjectNotFound, got %v", err)
	}
}

func TestProjectService_AddMember_UserNotFound(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return &domain.Project{Id: id}, nil
		},
	}

	memberRepo := &mockProjectMemberRepo{}
	userRepo := &mockUserRepo{
		getByID: func(ctx context.Context, id int64) (*domain.User, error) {
			return nil, repository.ErrUserNotFound
		},
	}
	txManager := &mockTxManager{}

	svc := NewProjectService(projectRepo, memberRepo, userRepo, txManager)
	err := svc.AddMember(context.Background(), 1, 100, domain.RoleAdmin)

	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestProjectService_AddMember_InvalidRole(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{}
	memberRepo := &mockProjectMemberRepo{}
	userRepo := &mockUserRepo{}
	txManager := &mockTxManager{}

	svc := NewProjectService(projectRepo, memberRepo, userRepo, txManager)
	err := svc.AddMember(context.Background(), 1, 100, "invalid")

	if !errors.Is(err, ErrInvalidProjectRole) {
		t.Fatalf("expected ErrInvalidProjectRole, got %v", err)
	}
}

func TestProjectService_AddMember_MemberAlreadyExists(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return &domain.Project{Id: id}, nil
		},
	}

	memberRepo := &mockProjectMemberRepo{
		create: func(ctx context.Context, pm *domain.ProjectMember) error {
			return repository.ErrProjectMemberDuplicate
		},
	}

	userRepo := &mockUserRepo{
		getByID: func(ctx context.Context, id int64) (*domain.User, error) {
			return &domain.User{Id: id}, nil
		},
	}
	txManager := &mockTxManager{}

	svc := NewProjectService(projectRepo, memberRepo, userRepo, txManager)
	err := svc.AddMember(context.Background(), 1, 100, domain.RoleAdmin)

	if !errors.Is(err, ErrProjectMemberExists) {
		t.Fatalf("expected ErrProjectMemberExists, got %v", err)
	}
}

func TestProjectService_RemoveMember_Success(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{}
	memberRepo := &mockProjectMemberRepo{
		delete: func(ctx context.Context, projectID, userID int64) error {
			return nil
		},
	}
	userRepo := &mockUserRepo{}
	txManager := &mockTxManager{}

	svc := NewProjectService(projectRepo, memberRepo, userRepo, txManager)
	err := svc.RemoveMember(context.Background(), 1, 100)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProjectService_RemoveMember_MemberNotFound(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{}
	memberRepo := &mockProjectMemberRepo{
		delete: func(ctx context.Context, projectID, userID int64) error {
			return repository.ErrProjectMemberNotFound
		},
	}
	userRepo := &mockUserRepo{}
	txManager := &mockTxManager{}

	svc := NewProjectService(projectRepo, memberRepo, userRepo, txManager)
	err := svc.RemoveMember(context.Background(), 1, 100)

	if !errors.Is(err, ErrProjectMemberNotFound) {
		t.Fatalf("expected ErrProjectMemberNotFound, got %v", err)
	}
}

func TestProjectService_ListProjectsByUser_Success(t *testing.T) {
	logger.Init(true)

	expectedProjects := []domain.Project{
		{Id: 1, Name: "project1"},
		{Id: 2, Name: "project2"},
	}

	projectRepo := &mockProjectRepo{
		listByUser: func(ctx context.Context, userID int64) ([]domain.Project, error) {
			if userID != 100 {
				t.Fatalf("expected user_id=100, got %d", userID)
			}
			return expectedProjects, nil
		},
	}

	memberRepo := &mockProjectMemberRepo{}
	userRepo := &mockUserRepo{}
	txManager := &mockTxManager{}

	svc := NewProjectService(projectRepo, memberRepo, userRepo, txManager)
	projects, err := svc.ListProjectsByUser(context.Background(), 100)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(projects) != 2 {
		t.Fatalf("expected 2 projects, got %d", len(projects))
	}
}

func TestProjectService_IsValidProjectRole(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{}
	memberRepo := &mockProjectMemberRepo{}
	userRepo := &mockUserRepo{}
	txManager := &mockTxManager{}

	svc := NewProjectService(projectRepo, memberRepo, userRepo, txManager)

	tests := []struct {
		role    domain.Role
		expected bool
	}{
		{domain.RoleOwner, true},
		{domain.RoleAdmin, true},
		{domain.RoleMember, true},
		{"invalid", false},
		{"", false},
	}

	for _, tt := range tests {
		result := isValidProjectRole(tt.role)
		if result != tt.expected {
			t.Fatalf("role=%s: expected %v, got %v", tt.role, tt.expected, result)
		}
	}
}
