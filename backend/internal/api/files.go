package api

// Uploading, downloading and deleting files (contract, TZ, attachments) stored in PostgreSQL.

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
)

func (s *Server) handleUploadFile(w http.ResponseWriter, r *http.Request, u store.User) {
	r.Body = http.MaxBytesReader(w, r.Body, s.cfg.MaxUploadBytes+1<<20)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			s.fail(w, r, invalid("file_too_large", fmt.Sprintf("file is larger than %d MB", s.cfg.MaxUploadBytes>>20)))
			return
		}
		s.fail(w, r, invalid("bad_upload", "invalid upload"))
		return
	}
	defer r.MultipartForm.RemoveAll() //nolint:errcheck

	projectID, _ := strconv.ParseInt(r.FormValue("project_id"), 10, 64)
	kind := r.FormValue("kind")
	if !slices.Contains(fileKinds, kind) {
		s.fail(w, r, invalid("bad_kind", "kind must be contract, tz or attachment"))
		return
	}
	var taskID *int64
	if v := r.FormValue("task_id"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			s.fail(w, r, invalid("bad_task", "invalid task"))
			return
		}
		t, err := s.store.TaskByID(r.Context(), s.today(), id)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		taskID, projectID = &id, t.ProjectID
	}
	if projectID == 0 {
		s.fail(w, r, invalid("project_required", "project is required"))
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		s.fail(w, r, invalid("file_required", "choose a file"))
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, s.cfg.MaxUploadBytes+1))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if int64(len(data)) > s.cfg.MaxUploadBytes {
		s.fail(w, r, invalid("file_too_large", fmt.Sprintf("file is larger than %d MB", s.cfg.MaxUploadBytes>>20)))
		return
	}
	name := filepath.Base(strings.ReplaceAll(header.Filename, "\\", "/"))
	ctype := mime.TypeByExtension(strings.ToLower(filepath.Ext(name)))
	if ctype == "" {
		ctype = http.DetectContentType(data)
	}
	id, err := s.store.CreateFile(r.Context(), store.File{ProjectID: projectID, TaskID: taskID, Kind: kind, Name: name, Mime: ctype}, data, u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if pn, err := s.store.ProjectName(r.Context(), projectID); err == nil {
		s.notify.Activity(u, telegram.CatFiles, "file_uploaded", pn.ProjectName, telegram.Word(kind), name)
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (s *Server) handleDownloadFile(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.serveFile(w, r, id)
}

// serveFile sends a stored file; the caller has checked access.
func (s *Server) serveFile(w http.ResponseWriter, r *http.Request, id int64) {
	f, data, err := s.store.FileData(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	disposition := "attachment"
	// Only types that cannot run scripts are shown inline in the browser.
	if f.Mime == "application/pdf" || strings.HasPrefix(f.Mime, "image/") && f.Mime != "image/svg+xml" {
		disposition = "inline"
	}
	w.Header().Set("Content-Type", f.Mime)
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": f.Name}))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; style-src 'unsafe-inline'; sandbox")
	_, _ = w.Write(data)
}

func (s *Server) handleDeleteFile(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	f, err := s.store.FileSubject(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.DeleteFile(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.Activity(u, telegram.CatFiles, "file_deleted", f.Name+" ("+f.ProjectName+")")
	w.WriteHeader(http.StatusNoContent)
}
