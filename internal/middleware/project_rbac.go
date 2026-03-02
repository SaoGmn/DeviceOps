package middleware

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/SaoGmn/deviceops/internal/domain"
	"github.com/SaoGmn/deviceops/internal/infra/logger"
	"github.com/SaoGmn/deviceops/internal/repository"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ProjectRBACMiddlewareBuilder struct {
	memberRepo domain.ProjectMemberRepository
}

func NewProjectRBACMiddlewareBuilder(memberRepo domain.ProjectMemberRepository) *ProjectRBACMiddlewareBuilder {
	return &ProjectRBACMiddlewareBuilder{
		memberRepo: memberRepo,
	}
}

func (b *ProjectRBACMiddlewareBuilder) Build(action domain.Action) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		log := logger.GetLoggerFromContext(ctx)
		uidAny, ok := ctx.Get("usrId")
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "unauthorized",
			})
			return
		}
		uid, ok := uidAny.(int64)
		if !ok || uid <= 0 {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "unauthorized",
			})
			return
		}
		projectID, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
		if err != nil || projectID <= 0 {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"message": "invalid project id",
			})
			return
		}

		role, err := b.memberRepo.GetRole(ctx, projectID, uid)
		if err != nil {
			if errors.Is(err, repository.ErrProjectMemberNotFound) {
				ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"message": "permission denied",
				})
				return
			}
			log.Error("project role lookup failed",
				zap.Error(err),
				zap.Int64("project_id", projectID),
				zap.Int64("user_id", uid))
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
			return
		}

		if !allowAction(role, action) {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"message": "permission denied",
			})
			return
		}
		ctx.Set("projectId", projectID)
		ctx.Set("projectRole", role)
		ctx.Next()
	}
}

func allowAction(role domain.Role, action domain.Action) bool {
	requiredRole, ok := minRoleByAction[action]
	if !ok {
		return false
	}
	return roleRank(role) >= roleRank(requiredRole)
}

var minRoleByAction = map[domain.Action]domain.Role{
	domain.ActionProjectRead:         domain.RoleMember,
	domain.ActionProjectMemberAdd:    domain.RoleAdmin,
	domain.ActionProjectMemberRemove: domain.RoleAdmin,
	domain.ActionProjectMemberUpdate: domain.RoleOwner,
	domain.ActionDeviceRead:          domain.RoleMember,
	domain.ActionDeviceCreate:        domain.RoleAdmin,
	domain.ActionDeviceUpdate:        domain.RoleAdmin,
	domain.ActionDeviceDelete:        domain.RoleAdmin,
}

func roleRank(role domain.Role) int {
	switch role {
	case domain.RoleOwner:
		return 3
	case domain.RoleAdmin:
		return 2
	case domain.RoleMember:
		return 1
	default:
		return 0
	}
}
