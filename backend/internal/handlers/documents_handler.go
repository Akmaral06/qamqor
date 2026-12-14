package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/qamqor/backend/internal/httpx"
	"github.com/qamqor/backend/internal/repository"
	"github.com/qamqor/backend/internal/service"
)

type DocumentsHandler struct {
	docs  *service.DocumentService
	cases *service.CaseService
	users *repository.UsersRepo
}

func NewDocumentsHandler(docs *service.DocumentService, cases *service.CaseService, users *repository.UsersRepo) *DocumentsHandler {
	return &DocumentsHandler{docs: docs, cases: cases, users: users}
}

const maxUploadMemory = 32 << 20

func (h *DocumentsHandler) Upload(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	caseID, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	result, err := h.cases.Get(c.Request.Context(), caseID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !h.cases.CanAccess(*user, result.Case) {
		httpx.Fail(c, httpx.ErrForbidden)
		return
	}

	if err := c.Request.ParseMultipartForm(maxUploadMemory); err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Could not parse multipart form"))
		return
	}
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		httpx.Fail(c, httpx.NewError(http.StatusBadRequest, "bad_request", "Missing \"file\" field"))
		return
	}
	defer file.Close()

	mimeType := header.Header.Get("Content-Type")
	doc, err := h.docs.Upload(c.Request.Context(), service.UploadInput{
		CaseID: caseID, UploadedBy: user.ID, FileName: header.Filename,
		MimeType: mimeType, Size: header.Size, Reader: file,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, doc)
}

func (h *DocumentsHandler) ListForCase(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	caseID, ok := paramUUID(c, "id")
	if !ok {
		return
	}
	result, err := h.cases.Get(c.Request.Context(), caseID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !h.cases.CanAccess(*user, result.Case) {
		httpx.Fail(c, httpx.ErrForbidden)
		return
	}
	docs, err := h.docs.List(c.Request.Context(), caseID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, docs)
}

func (h *DocumentsHandler) Download(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	docID, ok := paramUUID(c, "docId")
	if !ok {
		return
	}
	doc, err := h.docs.Get(c.Request.Context(), docID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	result, err := h.cases.Get(c.Request.Context(), doc.CaseID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !h.cases.CanAccess(*user, result.Case) {
		httpx.Fail(c, httpx.ErrForbidden)
		return
	}
	c.FileAttachment(doc.StoragePath, doc.FileName)
}

func (h *DocumentsHandler) Delete(c *gin.Context) {
	user, ok := requireUser(c, h.users)
	if !ok {
		return
	}
	docID, ok := paramUUID(c, "docId")
	if !ok {
		return
	}
	doc, err := h.docs.Get(c.Request.Context(), docID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	result, err := h.cases.Get(c.Request.Context(), doc.CaseID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !h.cases.CanAccess(*user, result.Case) {
		httpx.Fail(c, httpx.ErrForbidden)
		return
	}
	if err := h.docs.Delete(c.Request.Context(), docID); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}
