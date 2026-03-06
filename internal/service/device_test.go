package service

import (
	"context"
	"errors"
	"testing"

	"github.com/SaoGmn/deviceops/internal/domain"
	"github.com/SaoGmn/deviceops/internal/infra/logger"
	"github.com/SaoGmn/deviceops/internal/repository"
)

type mockProjectRepo struct {
	getByID     func(ctx context.Context, id int64) (*domain.Project, error)
	create      func(ctx context.Context, p *domain.Project) error
	listByUser  func(ctx context.Context, userID int64) ([]domain.Project, error)
}

func (m *mockProjectRepo) Create(ctx context.Context, p *domain.Project) error {
	if m.create != nil {
		return m.create(ctx, p)
	}
	return errors.New("not implemented")
}

func (m *mockProjectRepo) GetByID(ctx context.Context, id int64) (*domain.Project, error) {
	if m.getByID != nil {
		return m.getByID(ctx, id)
	}
	return nil, errors.New("not implemented")
}

func (m *mockProjectRepo) ListByUserID(ctx context.Context, userID int64) ([]domain.Project, error) {
	if m.listByUser != nil {
		return m.listByUser(ctx, userID)
	}
	return nil, errors.New("not implemented")
}

type mockDeviceRepo struct {
	create        func(ctx context.Context, d *domain.Device) error
	getByID       func(ctx context.Context, id int64) (*domain.Device, error)
	listByProject func(ctx context.Context, projectID int64, offset, limit int) ([]domain.Device, error)
	update        func(ctx context.Context, d *domain.Device) error
	delete        func(ctx context.Context, id int64) error
}

func (m *mockDeviceRepo) Create(ctx context.Context, d *domain.Device) error {
	return m.create(ctx, d)
}

func (m *mockDeviceRepo) GetByID(ctx context.Context, id int64) (*domain.Device, error) {
	return m.getByID(ctx, id)
}

func (m *mockDeviceRepo) ListByProjectID(ctx context.Context, projectID int64, offset, limit int) ([]domain.Device, error) {
	return m.listByProject(ctx, projectID, offset, limit)
}

func (m *mockDeviceRepo) Update(ctx context.Context, d *domain.Device) error {
	return m.update(ctx, d)
}

func (m *mockDeviceRepo) Delete(ctx context.Context, id int64) error {
	return m.delete(ctx, id)
}

func TestDeviceService_Create_Success(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return &domain.Project{Id: 1}, nil
		},
	}

	var createdDevice *domain.Device
	deviceRepo := &mockDeviceRepo{
		create: func(ctx context.Context, d *domain.Device) error {
			if d.ProjectId != 1 {
				t.Fatalf("expected project_id=1, got %d", d.ProjectId)
			}
			if d.Name != "test-device" {
				t.Fatalf("expected name=test-device, got %s", d.Name)
			}
			if d.Status != domain.DeviceStatusUnknown {
				t.Fatalf("expected status=unknown, got %s", d.Status)
			}
			createdDevice = d
			return nil
		},
	}

	svc := NewDeviceService(projectRepo, deviceRepo)
	d, err := svc.Create(context.Background(), 1, "test-device", "test description")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d.Name != "test-device" {
		t.Fatalf("expected name=test-device, got %s", d.Name)
	}
	if createdDevice == nil {
		t.Fatal("device was not created")
	}
}

func TestDeviceService_Create_ProjectNotFound(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return nil, repository.ErrProjectNotFound
		},
	}

	deviceRepo := &mockDeviceRepo{
		create: func(ctx context.Context, d *domain.Device) error {
			t.Fatalf("create should not be called when project does not exist")
			return nil
		},
	}

	svc := NewDeviceService(projectRepo, deviceRepo)
	_, err := svc.Create(context.Background(), 1, "test-device", "test description")
	if !errors.Is(err, ErrProjectNotFound) {
		t.Fatalf("expected ErrProjectNotFound, got %v", err)
	}
}

func TestDeviceService_GetByID_Success(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return nil, errors.New("not implemented")
		},
	}

	deviceRepo := &mockDeviceRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return &domain.Device{Id: 1, ProjectId: 1, Name: "test-device"}, nil
		},
	}

	svc := NewDeviceService(projectRepo, deviceRepo)
	d, err := svc.GetByID(context.Background(), 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d.Name != "test-device" {
		t.Fatalf("expected name=test-device, got %s", d.Name)
	}
}

func TestDeviceService_GetByID_DeviceNotFound(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return nil, errors.New("not implemented")
		},
	}

	deviceRepo := &mockDeviceRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return nil, repository.ErrDeviceNotFound
		},
	}

	svc := NewDeviceService(projectRepo, deviceRepo)
	_, err := svc.GetByID(context.Background(), 1, 1)
	if !errors.Is(err, ErrDeviceNotFound) {
		t.Fatalf("expected ErrDeviceNotFound, got %v", err)
	}
}

func TestDeviceService_GetByID_CrossProject(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return nil, errors.New("not implemented")
		},
	}

	deviceRepo := &mockDeviceRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return &domain.Device{Id: 1, ProjectId: 2}, nil
		},
	}

	svc := NewDeviceService(projectRepo, deviceRepo)
	_, err := svc.GetByID(context.Background(), 1, 1)
	if !errors.Is(err, ErrDeviceNotFound) {
		t.Fatalf("expected ErrDeviceNotFound for cross-project access, got %v", err)
	}
}

func TestDeviceService_ListByProject_Success(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return nil, errors.New("not implemented")
		},
	}

	expectedDevices := []domain.Device{
		{Id: 1, ProjectId: 1, Name: "device1"},
		{Id: 2, ProjectId: 1, Name: "device2"},
	}

	deviceRepo := &mockDeviceRepo{
		listByProject: func(ctx context.Context, projectID int64, offset, limit int) ([]domain.Device, error) {
			if projectID != 1 {
				t.Fatalf("expected project_id=1, got %d", projectID)
			}
			if offset != 0 {
				t.Fatalf("expected offset=0, got %d", offset)
			}
			if limit != 20 {
				t.Fatalf("expected limit=20, got %d", limit)
			}
			return expectedDevices, nil
		},
	}

	svc := NewDeviceService(projectRepo, deviceRepo)
	devices, err := svc.ListByProject(context.Background(), 1, 1, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(devices) != 2 {
		t.Fatalf("expected 2 devices, got %d", len(devices))
	}
}

func TestDeviceService_ListByProject_DefaultPagination(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return nil, errors.New("not implemented")
		},
	}

	deviceRepo := &mockDeviceRepo{
		listByProject: func(ctx context.Context, projectID int64, offset, limit int) ([]domain.Device, error) {
			if offset != 0 {
				t.Fatalf("expected offset=0 for page=0, got %d", offset)
			}
			if limit != 20 {
				t.Fatalf("expected limit=20 for invalid size, got %d", limit)
			}
			return nil, nil
		},
	}

	svc := NewDeviceService(projectRepo, deviceRepo)
	_, _ = svc.ListByProject(context.Background(), 1, 0, 0)
}

func TestDeviceService_ListByProject_MaxSizeLimit(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return nil, errors.New("not implemented")
		},
	}

	deviceRepo := &mockDeviceRepo{
		listByProject: func(ctx context.Context, projectID int64, offset, limit int) ([]domain.Device, error) {
			if limit != 20 {
				t.Fatalf("expected limit=20 for size>100, got %d", limit)
			}
			return nil, nil
		},
	}

	svc := NewDeviceService(projectRepo, deviceRepo)
	_, _ = svc.ListByProject(context.Background(), 1, 1, 200)
}

func TestDeviceService_Update_Success(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return nil, errors.New("not implemented")
		},
	}

	updatedDevice := &domain.Device{Id: 1, ProjectId: 1, Name: "old-name", Description: "old-desc"}
	deviceRepo := &mockDeviceRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return updatedDevice, nil
		},
		update: func(ctx context.Context, d *domain.Device) error {
			if d.Name != "new-name" {
				t.Fatalf("expected name=new-name, got %s", d.Name)
			}
			if d.Description != "new-desc" {
				t.Fatalf("expected description=new-desc, got %s", d.Description)
			}
			return nil
		},
	}

	name := "new-name"
	desc := "new-desc"
	svc := NewDeviceService(projectRepo, deviceRepo)
	err := svc.Update(context.Background(), UpdateDeviceCommand{
		ProjectID:   1,
		DeviceID:    1,
		Name:        &name,
		Description: &desc,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeviceService_Update_PartialUpdate(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return nil, errors.New("not implemented")
		},
	}

	updatedDevice := &domain.Device{Id: 1, ProjectId: 1, Name: "old-name", Description: "old-desc"}
	deviceRepo := &mockDeviceRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return updatedDevice, nil
		},
		update: func(ctx context.Context, d *domain.Device) error {
			if d.Name != "new-name" {
				t.Fatalf("expected name=new-name, got %s", d.Name)
			}
			if d.Description != "old-desc" {
				t.Fatalf("expected description=old-desc (unchanged), got %s", d.Description)
			}
			return nil
		},
	}

	name := "new-name"
	svc := NewDeviceService(projectRepo, deviceRepo)
	err := svc.Update(context.Background(), UpdateDeviceCommand{
		ProjectID: 1,
		DeviceID:  1,
		Name:      &name,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeviceService_Update_DeviceNotFound(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return nil, errors.New("not implemented")
		},
	}

	deviceRepo := &mockDeviceRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return nil, repository.ErrDeviceNotFound
		},
		update: func(ctx context.Context, d *domain.Device) error {
			t.Fatalf("update should not be called when device does not exist")
			return nil
		},
	}

	name := "new-name"
	svc := NewDeviceService(projectRepo, deviceRepo)
	err := svc.Update(context.Background(), UpdateDeviceCommand{
		ProjectID: 1,
		DeviceID:  1,
		Name:      &name,
	})
	if !errors.Is(err, ErrDeviceNotFound) {
		t.Fatalf("expected ErrDeviceNotFound, got %v", err)
	}
}

func TestDeviceService_Update_CrossProject(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return nil, errors.New("not implemented")
		},
	}

	deviceRepo := &mockDeviceRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return &domain.Device{Id: 1, ProjectId: 2}, nil
		},
		update: func(ctx context.Context, d *domain.Device) error {
			t.Fatalf("update should not be called for cross-project access")
			return nil
		},
	}

	name := "new-name"
	svc := NewDeviceService(projectRepo, deviceRepo)
	err := svc.Update(context.Background(), UpdateDeviceCommand{
		ProjectID: 1,
		DeviceID:  1,
		Name:      &name,
	})
	if !errors.Is(err, ErrDeviceNotFound) {
		t.Fatalf("expected ErrDeviceNotFound for cross-project access, got %v", err)
	}
}

func TestDeviceService_Delete_Success(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return nil, errors.New("not implemented")
		},
	}

	deleteCalled := false
	deviceRepo := &mockDeviceRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return &domain.Device{Id: 1, ProjectId: 1}, nil
		},
		delete: func(ctx context.Context, id int64) error {
			deleteCalled = true
			return nil
		},
	}

	svc := NewDeviceService(projectRepo, deviceRepo)
	err := svc.Delete(context.Background(), 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !deleteCalled {
		t.Fatal("delete was not called")
	}
}

func TestDeviceService_Delete_DeviceNotFound(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return nil, errors.New("not implemented")
		},
	}

	deviceRepo := &mockDeviceRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return nil, repository.ErrDeviceNotFound
		},
		delete: func(ctx context.Context, id int64) error {
			t.Fatalf("delete should not be called when device does not exist")
			return nil
		},
	}

	svc := NewDeviceService(projectRepo, deviceRepo)
	err := svc.Delete(context.Background(), 1, 1)
	if !errors.Is(err, ErrDeviceNotFound) {
		t.Fatalf("expected ErrDeviceNotFound, got %v", err)
	}
}

func TestDeviceService_Delete_CrossProject(t *testing.T) {
	logger.Init(true)

	projectRepo := &mockProjectRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Project, error) {
			return nil, errors.New("not implemented")
		},
	}

	deviceRepo := &mockDeviceRepo{
		getByID: func(ctx context.Context, id int64) (*domain.Device, error) {
			return &domain.Device{Id: 1, ProjectId: 2}, nil
		},
		delete: func(ctx context.Context, id int64) error {
			t.Fatalf("delete should not be called for cross-project access")
			return nil
		},
	}

	svc := NewDeviceService(projectRepo, deviceRepo)
	err := svc.Delete(context.Background(), 1, 1)
	if !errors.Is(err, ErrDeviceNotFound) {
		t.Fatalf("expected ErrDeviceNotFound for cross-project access, got %v", err)
	}
}
