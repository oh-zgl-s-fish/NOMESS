package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"lyra/internal/catalog"
	"lyra/internal/prefs"
)

const profileCookieName = "lyra_profile"
const profileCookieMaxAge = 365 * 24 * 3600

type apiProfileAsset struct {
	URL         string `json:"url"`
	SHA256      string `json:"sha256"`
	Bytes       int64  `json:"bytes"`
	ContentType string `json:"content_type"`
}

type apiProfileAssets struct {
	Background *apiProfileAsset `json:"background"`
	Avatar     *apiProfileAsset `json:"avatar"`
}

type apiProfile struct {
	ID            int64            `json:"id"`
	Name          string           `json:"name"`
	IsDefault     bool             `json:"is_default"`
	IsActive      bool             `json:"is_active"`
	SchemaVersion int              `json:"schema_version"`
	Data          prefs.Data       `json:"data"`
	Assets        apiProfileAssets `json:"assets"`
	CreatedNS     int64            `json:"created_ns"`
	UpdatedNS     int64            `json:"updated_ns"`
}

func profileCookieID(r *http.Request) int64 {
	c, err := r.Cookie(profileCookieName)
	if err != nil {
		return 0
	}
	id, err := strconv.ParseInt(c.Value, 10, 64)
	if err != nil || id <= 0 {
		return 0
	}
	return id
}

func (s *Server) setProfileCookie(w http.ResponseWriter, id int64) {
	http.SetCookie(w, &http.Cookie{
		Name: profileCookieName, Value: strconv.FormatInt(id, 10), Path: "/",
		HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: s.Cfg.Server.CookieSecure,
		MaxAge: profileCookieMaxAge,
	})
}

func parseProfileID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("profile id must be a positive integer")
	}
	return id, nil
}

func (s *Server) activeProfile(ctx context.Context, r *http.Request) (catalog.Profile, prefs.Data, error) {
	return s.prefs.Active(ctx, profileCookieID(r))
}

func (s *Server) profileView(ctx context.Context, p catalog.Profile, activeID int64) (apiProfile, error) {
	d, err := s.prefs.ProfileData(p)
	if err != nil {
		return apiProfile{}, err
	}
	out := apiProfile{
		ID: p.ID, Name: p.Name, IsDefault: p.IsDefault, IsActive: p.ID == activeID,
		SchemaVersion: d.SchemaVersion, Data: d, Assets: apiProfileAssets{},
		CreatedNS: p.CreatedNS, UpdatedNS: p.UpdatedNS,
	}
	assets, err := s.Store.ProfileAssets(ctx, p.ID)
	if err != nil {
		return apiProfile{}, err
	}
	for _, a := range assets {
		v := &apiProfileAsset{
			URL:    fmt.Sprintf("/api/profiles/%d/%s?v=%s", p.ID, a.Kind, url.QueryEscape(a.SHA256)),
			SHA256: a.SHA256, Bytes: a.Bytes, ContentType: prefs.AssetContentType(a.Path),
		}
		switch a.Kind {
		case "background":
			out.Assets.Background = v
		case "avatar":
			out.Assets.Avatar = v
		}
	}
	return out, nil
}

func writeValidationErr(w http.ResponseWriter, status int, code string, err error) {
	var ve *prefs.ValidationError
	if errors.As(err, &ve) {
		writeJSON(w, status, map[string]any{
			"error": code, "message": ve.Message,
			"details": map[string]any{"rule": ve.Rule, "field": ve.Field, "message": ve.Message},
		})
		return
	}
	writeErr(w, status, code, err.Error())
}

func (s *Server) writeProfileErr(w http.ResponseWriter, err error) {
	var ve *prefs.ValidationError
	switch {
	case errors.As(err, &ve):
		writeValidationErr(w, http.StatusBadRequest, "invalid_profile", err)
	case errors.Is(err, catalog.ErrNotFound):
		writeErr(w, http.StatusNotFound, "profile_not_found", "profile not found")
	case errors.Is(err, catalog.ErrProfileDefault):
		writeErr(w, http.StatusConflict, "default_profile_undeletable", "the default profile cannot be deleted")
	case errors.Is(err, catalog.ErrProfileLast):
		writeErr(w, http.StatusConflict, "last_profile_undeletable", "the last profile cannot be deleted")
	default:
		writeErr(w, http.StatusInternalServerError, "profile_failed", err.Error())
	}
}

func (s *Server) handleProfilesList(w http.ResponseWriter, r *http.Request, _ session) {
	active, _, err := s.activeProfile(r.Context(), r)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	def, err := s.Store.DefaultProfile(r.Context())
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	ps, err := s.Store.ListProfiles(r.Context())
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	items := make([]apiProfile, 0, len(ps))
	for _, p := range ps {
		v, err := s.profileView(r.Context(), p, active.ID)
		if err != nil {
			s.writeProfileErr(w, err)
			return
		}
		items = append(items, v)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "active_id": active.ID, "default_id": def.ID,
		"registry": prefs.RegistryInfo(),
	})
}

func (s *Server) handleProfileCurrent(w http.ResponseWriter, r *http.Request, _ session) {
	p, _, err := s.activeProfile(r.Context(), r)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	v, err := s.profileView(r.Context(), p, p.ID)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleProfileRegistry(w http.ResponseWriter, r *http.Request, _ session) {
	writeJSON(w, http.StatusOK, prefs.RegistryInfo())
}

func (s *Server) handleProfileGet(w http.ResponseWriter, r *http.Request, _ session) {
	id, err := parseProfileID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}
	p, err := s.Store.GetProfile(r.Context(), id)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	active, _, err := s.activeProfile(r.Context(), r)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	v, err := s.profileView(r.Context(), p, active.ID)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleProfileCreate(w http.ResponseWriter, r *http.Request, _ session) {
	var req struct {
		Name    string          `json:"name"`
		CloneOf int64           `json:"clone_of"`
		Data    json.RawMessage `json:"data"`
	}
	if err := decodeJSON(w, r, &req, prefs.MaxProfileDataBytes+4096); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if req.CloneOf < 0 {
		writeErr(w, http.StatusBadRequest, "invalid_profile", "clone_of must be a positive profile id")
		return
	}
	if req.Data != nil && req.CloneOf > 0 {
		writeErr(w, http.StatusBadRequest, "invalid_profile", "data and clone_of are mutually exclusive")
		return
	}
	var d *prefs.Data
	if req.Data != nil {
		v, err := prefs.ParseData(req.Data)
		if err != nil {
			writeValidationErr(w, http.StatusBadRequest, "invalid_profile", err)
			return
		}
		d = &v
	}
	p, err := s.prefs.Create(r.Context(), req.Name, d, req.CloneOf)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	active, _, _ := s.activeProfile(r.Context(), r)
	v, err := s.profileView(r.Context(), p, active.ID)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (s *Server) handleProfileUpdate(w http.ResponseWriter, r *http.Request, _ session) {
	id, err := parseProfileID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}
	var req struct {
		Name      *string         `json:"name"`
		Data      json.RawMessage `json:"data"`
		IsDefault *bool           `json:"is_default"`
	}
	if err := decodeJSON(w, r, &req, prefs.MaxProfileDataBytes+4096); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if req.Name == nil && req.Data == nil && req.IsDefault == nil {
		writeErr(w, http.StatusBadRequest, "invalid_profile", "at least one of name, data, is_default is required")
		return
	}
	var d *prefs.Data
	if req.Data != nil {
		v, err := prefs.ParseData(req.Data)
		if err != nil {
			writeValidationErr(w, http.StatusBadRequest, "invalid_profile", err)
			return
		}
		d = &v
	}
	p, err := s.prefs.Update(r.Context(), id, req.Name, d, req.IsDefault)
	if err != nil {
		if errors.Is(err, catalog.ErrProfileDefault) {
			writeErr(w, http.StatusConflict, "default_required", "the current default cannot be demoted")
			return
		}
		s.writeProfileErr(w, err)
		return
	}
	active, _, _ := s.activeProfile(r.Context(), r)
	v, err := s.profileView(r.Context(), p, active.ID)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleProfileDelete(w http.ResponseWriter, r *http.Request, _ session) {
	id, err := parseProfileID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}
	active, _, _ := s.activeProfile(r.Context(), r)
	cookieID := profileCookieID(r)
	if err := s.prefs.Delete(r.Context(), id); err != nil {
		s.writeProfileErr(w, err)
		return
	}
	def, err := s.Store.DefaultProfile(r.Context())
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	activeID := active.ID
	if active.ID == id || cookieID == id {
		s.setProfileCookie(w, def.ID)
		activeID = def.ID
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "active_id": activeID, "default_id": def.ID})
}

func (s *Server) handleProfileActivate(w http.ResponseWriter, r *http.Request, _ session) {
	id, err := parseProfileID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}
	p, err := s.Store.GetProfile(r.Context(), id)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	s.setProfileCookie(w, p.ID)
	v, err := s.profileView(r.Context(), p, p.ID)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleProfileReset(w http.ResponseWriter, r *http.Request, _ session) {
	id, err := parseProfileID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}
	p, err := s.prefs.Reset(r.Context(), id)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	active, _, _ := s.activeProfile(r.Context(), r)
	v, err := s.profileView(r.Context(), p, active.ID)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleProfileClone(w http.ResponseWriter, r *http.Request, _ session) {
	id, err := parseProfileID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}
	src, err := s.Store.GetProfile(r.Context(), id)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := decodeOptionalJSON(w, r, &req, 4096); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	name := req.Name
	if name == "" {
		name = truncateRunes(src.Name+" 副本", 80)
	}
	p, err := s.prefs.Create(r.Context(), name, nil, id)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	active, _, _ := s.activeProfile(r.Context(), r)
	v, err := s.profileView(r.Context(), p, active.ID)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (s *Server) handleProfileExport(w http.ResponseWriter, r *http.Request, _ session) {
	id, err := parseProfileID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}
	doc, err := s.prefs.Export(r.Context(), id)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"lyra-profile-%d.json\"", id))
	writeJSON(w, http.StatusOK, doc)
}

func (s *Server) handleProfileImport(w http.ResponseWriter, r *http.Request, _ session) {
	if r.Body == nil {
		writeErr(w, http.StatusBadRequest, "invalid_json", "empty body")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, prefs.MaxProfileDataBytes+4096)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_json", "import body is too large or unreadable")
		return
	}
	doc, err := prefs.ParseExport(raw)
	if err != nil {
		writeValidationErr(w, http.StatusBadRequest, "invalid_profile", err)
		return
	}
	p, err := s.prefs.Import(r.Context(), doc)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	active, _, _ := s.activeProfile(r.Context(), r)
	v, err := s.profileView(r.Context(), p, active.ID)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (s *Server) handleProfileBackground(w http.ResponseWriter, r *http.Request, s2 session) {
	s.handleProfileAssetUpload(w, r, "background")
}

func (s *Server) handleProfileAvatar(w http.ResponseWriter, r *http.Request, s2 session) {
	s.handleProfileAssetUpload(w, r, "avatar")
}

func (s *Server) handleProfileAssetUpload(w http.ResponseWriter, r *http.Request, kind string) {
	id, err := parseProfileID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}
	max := int64(prefs.MaxBackgroundBytes)
	if kind == "avatar" {
		max = prefs.MaxAvatarBytes
	}
	r.Body = http.MaxBytesReader(w, r.Body, max+(1<<20))
	if err := r.ParseMultipartForm(max); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_upload", "multipart/form-data image upload is required")
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, _, err := r.FormFile("file")
	if err != nil {
		file, _, err = r.FormFile(kind)
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, "file_required", "multipart field file (or "+kind+") is required")
		return
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, max+1))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_upload", "could not read uploaded image")
		return
	}
	if int64(len(raw)) > max {
		writeValidationErr(w, http.StatusBadRequest, "invalid_profile", invalidUploadf("image_too_large", "%s image exceeds %d bytes", kind, max))
		return
	}
	p, err := s.prefs.SaveAsset(r.Context(), id, kind, raw)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	active, _, _ := s.activeProfile(r.Context(), r)
	v, err := s.profileView(r.Context(), p, active.ID)
	if err != nil {
		s.writeProfileErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleProfileAssetGet(w http.ResponseWriter, r *http.Request, _ session) {
	id, err := parseProfileID(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_id", err.Error())
		return
	}
	kind := "background"
	if strings.HasSuffix(strings.TrimSuffix(r.URL.Path, "/"), "/avatar") {
		kind = "avatar"
	}
	file, err := s.prefs.AssetFile(r.Context(), id, kind)
	if err != nil {
		if errors.Is(err, catalog.ErrNotFound) || errors.Is(err, os.ErrNotExist) {
			writeErr(w, http.StatusNotFound, "profile_asset_not_found", "profile asset not found")
			return
		}
		writeErr(w, http.StatusInternalServerError, "profile_asset_failed", err.Error())
		return
	}
	w.Header().Set("Content-Type", file.ContentType)
	w.Header().Set("Content-Length", strconv.FormatInt(file.BytesLen, 10))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(file.Bytes)
}

// decodeOptionalJSON accepts an empty body as "no fields" and otherwise demands
// exactly one strict JSON object.
func decodeOptionalJSON(w http.ResponseWriter, r *http.Request, dst any, max int64) error {
	if r.Body == nil {
		return nil
	}
	r.Body = http.MaxBytesReader(w, r.Body, max)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("body must contain one JSON object")
	}
	return nil
}

func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return string(r[:max])
}

// invalidUploadf is a small adapter so upload errors use the same details
// shape as prefs.ValidationError without exposing prefs internals.
func invalidUploadf(rule, format string, args ...any) *prefs.ValidationError {
	return &prefs.ValidationError{Rule: rule, Field: "file", Message: fmt.Sprintf(format, args...)}
}
