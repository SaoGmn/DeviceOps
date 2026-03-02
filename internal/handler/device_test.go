package handler

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/SaoGmn/deviceops/internal/domain"
	"github.com/SaoGmn/deviceops/internal/infra/logger"
	"github.com/SaoGmn/deviceops/internal/middleware"
	"github.com/SaoGmn/deviceops/internal/repository"
	"github.com/SaoGmn/deviceops/internal/service"
	"github.com/gin-gonic/gin"
)

type mockProjectMemberRepo struct {
	getRole func(ctx context.Context, projectID, userID int64) (domain.Role, error)
}

func (m *mockProjectMemberRepo) Create(ctx context.Context, pm *domain.ProjectMember) error {
	return errors.New("not implemented")
}

func (m *mockProjectMemberRepo) GetRole(ctx context.Context, projectID, userID int64) (domain.Role, error) {
	if m.getRole == nil {
		return domain.RoleOwner, nil
	}
	return m.getRole(ctx, projectID, userID)
}

func (m *mockProjectMemberRepo) Delete(ctx context.Context, projectID, userID int64) error {
	return errors.New("not implemented")
}

type mockDeviceRepoForHandler struct {
	create        func(ctx context.Context, d *domain.Device) error
	getByID       func(ctx context.Context, id int64) (*domain.Device, error)
	listByProject func(ctx context.Context, projectID int64, offset, limit int) ([]domain.Device, error)
	update        func(ctx context.Context, d *domain.Device) error
	delete        func(ctx context.Context, id int64) error
}

func (m *mockDeviceRepoForHandler) Create(ctx context.Context, d *domain.Device) error {
	return m.create(ctx, d)
}

func (m *mockDeviceRepoForHandler) GetByID(ctx context.Context, id int64) (*domain.Device, error) {
	return m.getByID(ctx, id)
}

func (m *mockDeviceRepoForHandler) ListByProjectID(ctx context.Context, projectID int64, offset, limit int) ([]domain.Device, error) {
	return m.listByProject(ctx, projectID, offset, limit)
}

func (m *mockDeviceRepoForHandler) Update(ctx context.Context, d *domain.Device) error {
	return m.update(ctx, d)
}

func (m *mockDeviceRepoForHandler) Delete(ctx context.Context, id int64) error {
	return m.delete(ctx, id)
}

type mockProjectRepoForHandler struct {
	getByID func(ctx context.Context, id int64) (*domain.Project, error)
}

func (m *mockProjectRepoForHandler) Create(ctx context.Context, p *domain.Project) error {
	return errors.New("not implemented")
}

func (m *mockProjectRepoForHandler) GetByID(ctx context.Context, id int64) (*domain.Project, error) {
	return m.getByID(ctx, id)
}

func (m *mockProjectRepoForHandler) ListByUserID(ctx context.Context, userID int64) ([]domain.Project, error) {
	return nil, errors.New("not implemented")
}

func setupTestDeviceRouter(userRepo domain.ProjectRepository, deviceRepo domain.DeviceRepository, memberRepo domain.ProjectMemberRepository) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	svc := service.NewDeviceService(userRepo, deviceRepo)
	rbac := middleware.NewProjectRBACMiddlewareBuilder(memberRepo)
	h := NewDeviceHandler(svc, rbac)

	r.Use(func(ctx *gin.Context) {
		ctx.Set("usrId", int64(100))
		ctx.Next()
	})

	devices := r.Group("/projects/:id/devices")
	devices.POST("", rbac.Build(domain.ActionDeviceCreate), h.Create)
	devices.GET("", rbac.Build(domain.ActionDeviceRead), h.List)
	devices.GET("/:device_id", rbac.Build(domain.ActionDeviceRead), h.Get)
	devices.PUT("/:device_id", rbac.Build(domain.ActionDeviceUpdate), h.Update)
	devices.DELETE("/:device_id", rbac.Build(domain.ActionDeviceDelete), h.Delete)

	return r
}

func TestDeviceHandler_Create_Success(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return &domain.Project{Id: 1}, nil
		},
	}

	deviceRepo := &mockDeviceRepoForHandler{
		create: func(ctx context.Context, d *domain.Device) error {
			d.Id = 1
			d.CTime = time.Now()
			d.UTime = time.Now()
			return nil
		},
	}

	memberRepo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return domain.RoleOwner, nil
		},
	}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	body := `{"name": "test-device", "description": "test description"}`
	req := httptest.NewRequest(http.MethodPost, "/projects/1/devices", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", resp.Code, resp.Body.String())
	}
}

func TestDeviceHandler_Create_InvalidBody(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{}
	deviceRepo := &mockDeviceRepoForHandler{}
	memberRepo := &mockProjectMemberRepo{}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	req := httptest.NewRequest(http.MethodPost, "/projects/1/devices", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.Code)
	}
}

func TestDeviceHandler_Create_NameRequired(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{}
	deviceRepo := &mockDeviceRepoForHandler{}
	memberRepo := &mockProjectMemberRepo{}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	body := `{"description": "test"}`
	req := httptest.NewRequest(http.MethodPost, "/projects/1/devices", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing name, got %d", resp.Code)
	}
}

func TestDeviceHandler_Create_ProjectNotFound(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return nil, repository.ErrProjectNotFound
		},
	}

	deviceRepo := &mockDeviceRepoForHandler{}
	memberRepo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return domain.RoleOwner, nil
		},
	}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	body := `{"name": "test-device", "description": "test"}`
	req := httptest.NewRequest(http.MethodPost, "/projects/1/devices", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for project not found, got %d", resp.Code)
	}
}

func TestDeviceHandler_Create_InsufficientPermission(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return &domain.Project{Id: 1}, nil
		},
	}

	deviceRepo := &mockDeviceRepoForHandler{}
	memberRepo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return domain.RoleMember, nil
		},
	}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	body := `{"name": "test-device", "description": "test"}`
	req := httptest.NewRequest(http.MethodPost, "/projects/1/devices", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for insufficient permission, got %d", resp.Code)
	}
}

func TestDeviceHandler_List_Success(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{}

	deviceRepo := &mockDeviceRepoForHandler{
		listByProject: func(ctx context.Context, projectID int64, offset, limit int) ([]domain.Device, error) {
			return []domain.Device{
				{Id: 1, ProjectId: 1, Name: "device1"},
				{Id: 2, ProjectId: 1, Name: "device2"},
			}, nil
		},
	}

	memberRepo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return domain.RoleMember, nil
		},
	}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	req := httptest.NewRequest(http.MethodGet, "/projects/1/devices?page=1&size=20", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", resp.Code, resp.Body.String())
	}
}

func TestDeviceHandler_Get_Success(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{}

	deviceRepo := &mockDeviceRepoForHandler{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return &domain.Device{Id: 1, ProjectId: 1, Name: "test-device"}, nil
		},
	}

	memberRepo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return domain.RoleMember, nil
		},
	}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	req := httptest.NewRequest(http.MethodGet, "/projects/1/devices/1", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", resp.Code, resp.Body.String())
	}
}

func TestDeviceHandler_Get_DeviceNotFound(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{}

	deviceRepo := &mockDeviceRepoForHandler{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return nil, repository.ErrDeviceNotFound
		},
	}

	memberRepo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return domain.RoleMember, nil
		},
	}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	req := httptest.NewRequest(http.MethodGet, "/projects/1/devices/1", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for device not found, got %d", resp.Code)
	}
}

func TestDeviceHandler_Update_Success(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{}

	deviceRepo := &mockDeviceRepoForHandler{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return &domain.Device{Id: 1, ProjectId: 1, Name: "old-name"}, nil
		},
		update: func(ctx context.Context, d *domain.Device) error {
			return nil
		},
	}

	memberRepo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return domain.RoleAdmin, nil
		},
	}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	body := `{"name": "new-name", "description": "new-desc"}`
	req := httptest.NewRequest(http.MethodPut, "/projects/1/devices/1", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", resp.Code, resp.Body.String())
	}
}

func TestDeviceHandler_Update_PartialUpdate(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{}

	deviceRepo := &mockDeviceRepoForHandler{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return &domain.Device{Id: 1, ProjectId: 1, Name: "old-name", Description: "old-desc"}, nil
		},
		update: func(ctx context.Context, d *domain.Device) error {
			if d.Description != "old-desc" {
				t.Fatalf("description should remain unchanged")
			}
			return nil
		},
	}

	memberRepo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return domain.RoleAdmin, nil
		},
	}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	body := `{"name": "new-name"}`
	req := httptest.NewRequest(http.MethodPut, "/projects/1/devices/1", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
}

func TestDeviceHandler_Update_DeviceNotFound(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{}

	deviceRepo := &mockDeviceRepoForHandler{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return nil, repository.ErrDeviceNotFound
		},
	}

	memberRepo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return domain.RoleAdmin, nil
		},
	}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	body := `{"name": "new-name"}`
	req := httptest.NewRequest(http.MethodPut, "/projects/1/devices/1", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for device not found, got %d", resp.Code)
	}
}

func TestDeviceHandler_Update_InsufficientPermission(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{}

	deviceRepo := &mockDeviceRepoForHandler{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return &domain.Device{Id: 1, ProjectId: 1}, nil
		},
	}

	memberRepo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return domain.RoleMember, nil
		},
	}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	body := `{"name": "new-name"}`
	req := httptest.NewRequest(http.MethodPut, "/projects/1/devices/1", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for insufficient permission, got %d", resp.Code)
	}
}

func TestDeviceHandler_Delete_Success(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{}

	deleteCalled := false
	deviceRepo := &mockDeviceRepoForHandler{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return &domain.Device{Id: 1, ProjectId: 1}, nil
		},
		delete: func(ctx context.Context, id int64) error {
			deleteCalled = true
			return nil
		},
	}

	memberRepo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return domain.RoleAdmin, nil
		},
	}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	req := httptest.NewRequest(http.MethodDelete, "/projects/1/devices/1", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body: %s", resp.Code, resp.Body.String())
	}
	if !deleteCalled {
		t.Fatal("delete was not called")
	}
}

func TestDeviceHandler_Delete_DeviceNotFound(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{}

	deviceRepo := &mockDeviceRepoForHandler{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return nil, repository.ErrDeviceNotFound
		},
	}

	memberRepo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return domain.RoleAdmin, nil
		},
	}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	req := httptest.NewRequest(http.MethodDelete, "/projects/1/devices/1", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for device not found, got %d", resp.Code)
	}
}

func TestDeviceHandler_Delete_InsufficientPermission(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{}

	deviceRepo := &mockDeviceRepoForHandler{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return &domain.Device{Id: 1, ProjectId: 1}, nil
		},
	}

	memberRepo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return domain.RoleMember, nil
		},
	}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	req := httptest.NewRequest(http.MethodDelete, "/projects/1/devices/1", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for insufficient permission, got %d", resp.Code)
	}
}

func TestDeviceHandler_InvalidProjectID(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{}
	deviceRepo := &mockDeviceRepoForHandler{}
	memberRepo := &mockProjectMemberRepo{}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	req := httptest.NewRequest(http.MethodGet, "/projects/invalid/devices", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid project id, got %d", resp.Code)
	}
}

func TestDeviceHandler_InvalidDeviceID(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepoForHandler{}
	deviceRepo := &mockDeviceRepoForHandler{}
	memberRepo := &mockProjectMemberRepo{}

	r := setupTestDeviceRouter(projectRepo, deviceRepo, memberRepo)
	req := httptest.NewRequest(http.MethodGet, "/projects/1/devices/invalid", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid device id, got %d", resp.Code)
	}
}
