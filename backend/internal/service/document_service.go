package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"github.com/qamqor/backend/internal/config"
	"github.com/qamqor/backend/internal/httpx"
	"github.com/qamqor/backend/internal/models"
	"github.com/qamqor/backend/internal/repository"
)

var allowedMimeTypes = map[string]bool{
	"application/pdf":    true,
	"image/png":          true,
	"image/jpeg":         true,
	"application/msword": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	"text/plain": true,
}

type DocumentService struct {
	docs    *repository.DocumentsRepo
	cases   *CaseService
	storage config.StorageConfig
	ai      AIEngine
}

func NewDocumentService(docs *repository.DocumentsRepo, cases *CaseService, storage config.StorageConfig, ai AIEngine) *DocumentService {
	return &DocumentService{docs: docs, cases: cases, storage: storage, ai: ai}
}

type UploadInput struct {
	CaseID     uuid.UUID
	UploadedBy uuid.UUID
	FileName   string
	MimeType   string
	Size       int64
	Reader     io.Reader
}

func (s *DocumentService) Upload(ctx context.Context, in UploadInput) (*models.Document, error) {
	if !allowedMimeTypes[in.MimeType] {
		return nil, httpx.ValidationError(map[string]string{"file": "unsupported file type: " + in.MimeType})
	}
	maxBytes := s.storage.MaxUploadMB * 1024 * 1024
	if in.Size > maxBytes {
		return nil, httpx.ValidationError(map[string]string{"file": fmt.Sprintf("file exceeds the %dMB limit", s.storage.MaxUploadMB)})
	}

	dir := filepath.Join(s.storage.DocumentsDir, in.CaseID.String())
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not store file", err)
	}

	safeName := sanitizeFileName(in.FileName)
	storedName := randomHex(8) + "_" + safeName
	fullPath := filepath.Join(dir, storedName)

	out, err := os.OpenFile(fullPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not store file", err)
	}
	defer out.Close()

	written, err := io.Copy(out, io.LimitReader(in.Reader, maxBytes+1))
	if err != nil {
		_ = os.Remove(fullPath)
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not store file", err)
	}
	if written > maxBytes {
		_ = os.Remove(fullPath)
		return nil, httpx.ValidationError(map[string]string{"file": fmt.Sprintf("file exceeds the %dMB limit", s.storage.MaxUploadMB)})
	}

	doc := &models.Document{
		CaseID:      in.CaseID,
		UploadedBy:  in.UploadedBy,
		FileName:    safeName,
		StoragePath: fullPath,
		MimeType:    in.MimeType,
		SizeBytes:   written,
		Status:      models.DocProcessing,
	}
	if err := s.docs.Create(ctx, doc); err != nil {
		_ = os.Remove(fullPath)
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not save document record", err)
	}

	analysis := s.ai.AnalyzeDocument(doc.FileName, doc.MimeType, doc.SizeBytes)
	if err := s.docs.SetStatusAndNotes(ctx, doc.ID, models.DocAnalyzed, analysis.Notes); err == nil {
		doc.Status = models.DocAnalyzed
		doc.AINotes = analysis.Notes
	}

	_ = s.cases.RegenerateAnalysis(ctx, in.CaseID)

	return doc, nil
}

func (s *DocumentService) List(ctx context.Context, caseID uuid.UUID) ([]models.Document, error) {
	docs, _, err := s.docs.ListByCase(ctx, repository.ListDocumentsFilter{CaseID: caseID, Limit: 500})
	if err != nil {
		return nil, httpx.Wrap(http.StatusInternalServerError, "internal_error", "Could not list documents", err)
	}
	return docs, nil
}

func (s *DocumentService) Get(ctx context.Context, id uuid.UUID) (*models.Document, error) {
	doc, err := s.docs.GetByID(ctx, id)
	if err != nil {
		return nil, notFoundOr500(err, "document")
	}
	return doc, nil
}

func (s *DocumentService) Delete(ctx context.Context, id uuid.UUID) error {
	doc, err := s.docs.GetByID(ctx, id)
	if err != nil {
		return notFoundOr500(err, "document")
	}
	if err := s.docs.Delete(ctx, id); err != nil {
		return notFoundOr500(err, "document")
	}
	_ = os.Remove(doc.StoragePath)
	_ = s.cases.RegenerateAnalysis(ctx, doc.CaseID)
	return nil
}

func sanitizeFileName(name string) string {
	name = filepath.Base(name)
	name = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			return r
		case r >= 'а' && r <= 'я', r >= 'А' && r <= 'Я', r == 'ё', r == 'Ё':
			return r
		default:
			return '_'
		}
	}, name)
	if name == "" {
		name = "file"
	}
	return name
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
