package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SaoGmn/deviceops/internal/domain"
	"github.com/SaoGmn/deviceops/internal/infra/logger"
	"github.com/SaoGmn/deviceops/internal/repository"
	"github.com/gin-gonic/gin"
)

type mockProjectMemberRepo struct {
	getRole func(ctx context.Context, projectID, userID int64) (domain.Role, error)
}

func (m *mockProjectMemberRepo) Create(ctx context.Context, pm *domain.ProjectMember) error {
	return errors.New("not implemented")
}

func (m *mockProjectMemberRepo) GetRole(ctx context.Context, projectID, userID int64) (domain.Role, error) {
	return m.getRole(ctx, projectID, userID)
}

func (m *mockProjectMemberRepo) Delete(ctx context.Context, projectID, userID int64) error {
	return errors.New("not implemented")
}

func TestProjectRBAC_UnauthorizedWithoutUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger.Init(true)

	repo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return domain.RoleMember, nil
		},
	}
	r := gin.New()
	r.GET("/projects/:id/members", NewProjectRBACMiddlewareBuilder(repo).Build(domain.ActionProjectMemberAdd), func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	req := httptest.NewRequest(http.MethodGet, "/projects/1/members", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.Code)
	}
}

func TestProjectRBAC_ForbiddenWhenRoleInsufficient(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger.Init(true)

	repo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return domain.RoleMember, nil
		},
	}
	r := gin.New()
	r.GET("/projects/:id/members", func(ctx *gin.Context) {
		ctx.Set("usrId", int64(100))
		ctx.Next()
	}, NewProjectRBACMiddlewareBuilder(repo).Build(domain.ActionProjectMemberAdd), func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	req := httptest.NewRequest(http.MethodGet, "/projects/1/members", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.Code)
	}
}

func TestProjectRBAC_PassWhenRoleAllowed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger.Init(true)

	repo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return domain.RoleAdmin, nil
		},
	}
	r := gin.New()
	r.GET("/projects/:id/members", func(ctx *gin.Context) {
		ctx.Set("usrId", int64(100))
		ctx.Next()
	}, NewProjectRBACMiddlewareBuilder(repo).Build(domain.ActionProjectMemberAdd), func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	req := httptest.NewRequest(http.MethodGet, "/projects/1/members", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
}

func TestProjectRBAC_ForbiddenWhenNotProjectMember(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger.Init(true)

	repo := &mockProjectMemberRepo{
		getRole: func(ctx context.Context, projectID, userID int64) (domain.Role, error) {
			return "", repository.ErrProjectMemberNotFound
		},
	}
	r := gin.New()
	r.GET("/projects/:id/members", func(ctx *gin.Context) {
		ctx.Set("usrId", int64(100))
		ctx.Next()
	}, NewProjectRBACMiddlewareBuilder(repo).Build(domain.ActionProjectMemberAdd), func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	req := httptest.NewRequest(http.MethodGet, "/projects/1/members", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.Code)
	}
}
