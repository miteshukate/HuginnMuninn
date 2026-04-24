package folders

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/huginnmuninn/dms/internal/api/middleware"
	"github.com/huginnmuninn/dms/internal/api/responders"
	"github.com/huginnmuninn/dms/internal/domain/authz"
	domfolders "github.com/huginnmuninn/dms/internal/domain/folders"
	domrepo "github.com/huginnmuninn/dms/internal/domain/repo"
)

// MutationHandlers handles folder mutation endpoints.
type MutationHandlers struct {
	svc *domfolders.MutationService
}

// NewMutationHandlers creates MutationHandlers.
func NewMutationHandlers(svc *domfolders.MutationService) *MutationHandlers {
	return &MutationHandlers{svc: svc}
}

type createFolderRequest struct {
	ParentID string `json:"parentId" binding:"required"`
	Name     string `json:"name"     binding:"required"`
}

// CreateFolder handles POST /folders
func (h *MutationHandlers) CreateFolder(c *gin.Context) {
	p := middleware.GetPrincipal(c)
	var req createFolderRequest
	if !responders.BindJSON(c, &req) {
		return
	}
	parentID, err := uuid.Parse(req.ParentID)
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "parentId", Message: "must be a valid UUID"}})
		return
	}
	folder, err := h.svc.Create(c.Request.Context(), p, parentID, req.Name)
	if err != nil {
		handleMutAuthzError(c, err)
		return
	}
	responders.JSONCreated(c, folderToDTO(folder))
}

type patchFolderRequest struct {
	Name string `json:"name" binding:"required"`
}

// PatchFolder handles PATCH /folders/:folderId
func (h *MutationHandlers) PatchFolder(c *gin.Context) {
	p := middleware.GetPrincipal(c)
	id, err := uuid.Parse(c.Param("folderId"))
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "folderId", Message: "must be a valid UUID"}})
		return
	}
	var req patchFolderRequest
	if !responders.BindJSON(c, &req) {
		return
	}
	folder, err := h.svc.Rename(c.Request.Context(), p, id, req.Name)
	if err != nil {
		handleMutAuthzError(c, err)
		return
	}
	responders.JSON(c, folderToDTO(folder))
}

type moveFolderRequest struct {
	NewParentID string `json:"newParentId" binding:"required"`
}

// MoveFolder handles POST /folders/:folderId:move
func (h *MutationHandlers) MoveFolder(c *gin.Context) {
	p := middleware.GetPrincipal(c)
	id, err := uuid.Parse(c.Param("folderId"))
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "folderId", Message: "must be a valid UUID"}})
		return
	}
	var req moveFolderRequest
	if !responders.BindJSON(c, &req) {
		return
	}
	newParentID, err := uuid.Parse(req.NewParentID)
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "newParentId", Message: "must be a valid UUID"}})
		return
	}
	folder, err := h.svc.Move(c.Request.Context(), p, id, newParentID)
	if err != nil {
		handleMutAuthzError(c, err)
		return
	}
	responders.JSON(c, folderToDTO(folder))
}

// DeleteFolder handles DELETE /folders/:folderId
func (h *MutationHandlers) DeleteFolder(c *gin.Context) {
	p := middleware.GetPrincipal(c)
	id, err := uuid.Parse(c.Param("folderId"))
	if err != nil {
		responders.ValidationError(c, []responders.ValidationFieldError{{Field: "folderId", Message: "must be a valid UUID"}})
		return
	}
	if err := h.svc.Delete(c.Request.Context(), p, id); err != nil {
		handleMutAuthzError(c, err)
		return
	}
	responders.NoContent(c)
}

func handleMutAuthzError(c *gin.Context, err error) {
	var ae *authz.AuthzError
	if errors.As(err, &ae) {
		responders.NotFoundOrForbidden(c, ae.AntiEnumerate, "access denied")
		return
	}
	if errors.Is(err, domrepo.ErrNotFound) {
		responders.NotFound(c, "not found")
		return
	}
	if err.Error() == "cannot delete non-empty folder" || err.Error() == "cannot move a folder into its own descendant" {
		responders.Conflict(c, err.Error())
		return
	}
	responders.InternalError(c, "internal error")
}
