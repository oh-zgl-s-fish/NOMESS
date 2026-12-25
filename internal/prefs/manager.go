package prefs

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"lyra/internal/catalog"
)

type Manager struct {
	Store   *catalog.Store
	DataDir string
}

func NewManager(store *catalog.Store, dataDir string) *Manager {
	return &Manager{Store: store, DataDir: dataDir}
}

func (m *Manager) EnsureDefault(ctx context.Context) (catalog.Profile, error) {
	return m.Store.EnsureDefaultProfile(ctx, "默认", DefaultDataJSON())
}

func (m *Manager) ProfileData(p catalog.Profile) (Data, error) {
	return ParseData([]byte(p.DataJSON))
}

// Active resolves a browser's active profile. A probe cookie is never an
// authorization credential; only the caller's already-authenticated API/session
// context may ask this. Unknown ids fall back to the server default.
func (m *Manager) Active(ctx context.Context, cookieID int64) (catalog.Profile, Data, error) {
	if cookieID > 0 {
		if p, err := m.Store.GetProfile(ctx, cookieID); err == nil {
			d, derr := m.ProfileData(p)
			if derr == nil {
				return p, d, nil
			}
		}
	}
	p, err := m.Store.DefaultProfile(ctx)
	if err != nil {
		return catalog.Profile{}, Data{}, err
	}
	d, err := m.ProfileData(p)
	if err != nil {
		return catalog.Profile{}, Data{}, err
	}
	return p, d, nil
}

func validateName(name string) error {
	if !validProfileName(name) {
		return invalidf("invalid_profile_name", "name", "profile name must be 1..80 characters with no control characters")
	}
	return nil
}

// Create creates a non-default profile from data or by cloning another profile
// (including its uploaded assets). It never activates it.
func (m *Manager) Create(ctx context.Context, name string, data *Data, cloneOf int64) (catalog.Profile, error) {
	if err := validateName(name); err != nil {
		return catalog.Profile{}, err
	}
	if cloneOf > 0 && data != nil {
		return catalog.Profile{}, invalidf("create_conflict", "", "data and clone_of are mutually exclusive")
	}
	if cloneOf > 0 {
		src, err := m.Store.GetProfile(ctx, cloneOf)
		if err != nil {
			return catalog.Profile{}, err
		}
		if _, err := m.validateStored(ctx, src); err != nil {
			return catalog.Profile{}, err
		}
		created, err := m.Store.CreateProfile(ctx, name, src.DataJSON)
		if err != nil {
			return catalog.Profile{}, err
		}
		assets, _ := m.Store.ProfileAssets(ctx, cloneOf)
		for _, a := range assets {
			bytes, rerr := m.readAssetRow(a)
			if rerr != nil {
				_ = m.Store.DeleteProfile(ctx, created.ID)
				m.removeProfileFiles(created.ID)
				return catalog.Profile{}, rerr
			}
			if err := m.writeAssetAndRow(ctx, created.ID, a.Kind, bytes); err != nil {
				_ = m.Store.DeleteProfile(ctx, created.ID)
				m.removeProfileFiles(created.ID)
				return catalog.Profile{}, err
			}
		}
		return m.Store.GetProfile(ctx, created.ID)
	}
	d := DefaultData()
	if data != nil {
		d = *data
		if err := ValidateData(d, ValidateOptions{CheckAssetRefs: true}); err != nil {
			return catalog.Profile{}, err
		}
	}
	raw, err := MarshalData(d)
	if err != nil {
		return catalog.Profile{}, err
	}
	return m.Store.CreateProfile(ctx, name, raw)
}

// Update changes only provided fields. is_default=true atomically moves the
// sole default; is_default=false on the default is refused by the catalog.
func (m *Manager) Update(ctx context.Context, id int64, name *string, data *Data, isDefault *bool) (catalog.Profile, error) {
	if name != nil {
		if err := validateName(*name); err != nil {
			return catalog.Profile{}, err
		}
	}
	var raw *string
	if data != nil {
		if err := m.validateForProfile(ctx, id, *data); err != nil {
			return catalog.Profile{}, err
		}
		s, err := MarshalData(*data)
		if err != nil {
			return catalog.Profile{}, err
		}
		raw = &s
	}
	return m.Store.UpdateProfile(ctx, id, name, raw, isDefault)
}

func (m *Manager) Reset(ctx context.Context, id int64) (catalog.Profile, error) {
	p, err := m.Store.GetProfile(ctx, id)
	if err != nil {
		return catalog.Profile{}, err
	}
	raw := DefaultDataJSON()
	updated, err := m.Store.UpdateProfile(ctx, id, nil, &raw, nil)
	if err != nil {
		return catalog.Profile{}, err
	}
	m.removeProfileAssets(ctx, p.ID)
	return updated, nil
}

// Delete removes a non-default/non-last profile and then its asset files.
func (m *Manager) Delete(ctx context.Context, id int64) error {
	assets, _ := m.Store.ProfileAssets(ctx, id)
	if err := m.Store.DeleteProfile(ctx, id); err != nil {
		return err
	}
	for _, a := range assets {
		m.removeAssetRow(a)
	}
	return nil
}

func (m *Manager) validateStored(ctx context.Context, p catalog.Profile) (Data, error) {
	d, err := m.ProfileData(p)
	if err != nil {
		return Data{}, err
	}
	if err := m.validateForProfile(ctx, p.ID, d); err != nil {
		return Data{}, err
	}
	return d, nil
}

func (m *Manager) validateForProfile(ctx context.Context, id int64, d Data) error {
	assets, err := m.assetDataMap(ctx, id)
	if err != nil {
		return err
	}
	return ValidateData(d, ValidateOptions{CheckAssetRefs: true, Assets: assets})
}

func (m *Manager) assetDataMap(ctx context.Context, id int64) (map[string]AssetData, error) {
	out := map[string]AssetData{}
	assets, err := m.Store.ProfileAssets(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, a := range assets {
		full, err := m.safeAssetPath(a.Path, true)
		if err != nil {
			continue
		}
		b, err := os.ReadFile(full)
		if err != nil {
			continue
		}
		out[a.Kind] = AssetData{Present: true, Bytes: b, SHA256: a.SHA256}
	}
	return out, nil
}

// SaveAsset validates, stores and attaches a background/avatar image. The
// image is checked before any file or profile update. A failed profile update
// rolls back the asset row and new file where possible.
func (m *Manager) SaveAsset(ctx context.Context, id int64, kind string, data []byte) (catalog.Profile, error) {
	if kind != "background" && kind != "avatar" {
		return catalog.Profile{}, invalidf("invalid_asset_kind", "", "asset kind must be background or avatar")
	}
	max := int64(MaxBackgroundBytes)
	if kind == "avatar" {
		max = MaxAvatarBytes
	}
	ext, err := inspectImage(data, max)
	if err != nil {
		return catalog.Profile{}, err
	}
	p, err := m.Store.GetProfile(ctx, id)
	if err != nil {
		return catalog.Profile{}, err
	}
	d, err := m.ProfileData(p)
	if err != nil {
		return catalog.Profile{}, err
	}
	if kind == "background" {
		d.Theme.Background = Background{Type: "image", Value: "", Asset: "background"}
	} else {
		d.Theme.Avatar = "avatar"
	}
	assets, err := m.assetDataMap(ctx, id)
	if err != nil {
		return catalog.Profile{}, err
	}
	assets[kind] = AssetData{Present: true, Bytes: data}
	if err := ValidateData(d, ValidateOptions{CheckAssetRefs: true, Assets: assets}); err != nil {
		return catalog.Profile{}, err
	}
	// If the same image is already attached, replacing the row/file is still
	// harmless; unused old files are removed below.
	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])
	old, oldErr := m.Store.GetProfileAsset(ctx, id, kind)
	rel, err := m.writeAssetFile(id, kind, sha, ext, data)
	if err != nil {
		return catalog.Profile{}, err
	}
	if err := m.Store.UpsertProfileAsset(ctx, catalog.ProfileAsset{ProfileID: id, Kind: kind, Path: rel, SHA256: sha, Bytes: int64(len(data))}); err != nil {
		m.removeRel(rel)
		return catalog.Profile{}, err
	}
	raw, _ := MarshalData(d)
	updated, uerr := m.Store.UpdateProfile(ctx, id, nil, &raw, nil)
	if uerr != nil {
		// Best-effort restoration of the previous metadata. The new bytes may
		// remain only if the old row could not be restored, which is surfaced.
		if oldErr == nil {
			_ = m.Store.UpsertProfileAsset(ctx, old)
		} else {
			_ = m.Store.DeleteProfileAsset(ctx, id, kind)
		}
		if oldErr != nil || old.Path != rel {
			m.removeRel(rel)
		}
		return catalog.Profile{}, uerr
	}
	if oldErr == nil && old.Path != rel {
		m.removeAssetRow(old)
	}
	return updated, nil
}

type AssetFile struct {
	Bytes       []byte
	ContentType string
	SHA256      string
	BytesLen    int64
}

func (m *Manager) AssetFile(ctx context.Context, id int64, kind string) (AssetFile, error) {
	a, err := m.Store.GetProfileAsset(ctx, id, kind)
	if err != nil {
		return AssetFile{}, err
	}
	b, err := m.readAssetRow(a)
	if err != nil {
		return AssetFile{}, err
	}
	return AssetFile{Bytes: b, ContentType: contentTypeForExt(a.Path), SHA256: a.SHA256, BytesLen: int64(len(b))}, nil
}

func (m *Manager) readAssetRow(a catalog.ProfileAsset) ([]byte, error) {
	full, err := m.safeAssetPath(a.Path, true)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(full)
}

func (m *Manager) writeAssetAndRow(ctx context.Context, id int64, kind string, data []byte) error {
	ext, err := inspectImage(data, int64(MaxBackgroundBytes))
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])
	rel, err := m.writeAssetFile(id, kind, sha, ext, data)
	if err != nil {
		return err
	}
	if err := m.Store.UpsertProfileAsset(ctx, catalog.ProfileAsset{ProfileID: id, Kind: kind, Path: rel, SHA256: sha, Bytes: int64(len(data))}); err != nil {
		m.removeRel(rel)
		return err
	}
	return nil
}

func (m *Manager) writeAssetFile(id int64, kind, sha, ext string, data []byte) (string, error) {
	rel := filepath.ToSlash(filepath.Join("profiles", fmt.Sprintf("%d", id), kind+"-"+sha+ext))
	full, err := m.safeAssetPath(rel, false)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(full)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, ".lyra-tmp-")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		cleanup()
		return "", err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		cleanup()
		return "", err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		cleanup()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return "", err
	}
	if err := os.Rename(tmpName, full); err != nil {
		cleanup()
		return "", err
	}
	return rel, nil
}

func (m *Manager) safeAssetPath(rel string, mustExist bool) (string, error) {
	if rel == "" || filepath.IsAbs(rel) || strings.Contains(rel, "..") || strings.Contains(rel, "\\") {
		return "", fmt.Errorf("invalid asset path")
	}
	base, err := filepath.Abs(m.DataDir)
	if err != nil {
		return "", err
	}
	full := filepath.Join(base, filepath.FromSlash(rel))
	if !within(base, full) {
		return "", fmt.Errorf("asset path escapes data_dir")
	}
	if mustExist {
		real, err := filepath.EvalSymlinks(full)
		if err != nil {
			return "", err
		}
		if !within(base, real) {
			return "", fmt.Errorf("asset symlink escapes data_dir")
		}
		return real, nil
	}
	return full, nil
}

func within(root, p string) bool {
	root, p = filepath.Clean(root), filepath.Clean(p)
	return p == root || strings.HasPrefix(p, root+string(filepath.Separator))
}

func (m *Manager) removeRel(rel string) {
	if full, err := m.safeAssetPath(rel, false); err == nil {
		_ = os.Remove(full)
	}
}

func (m *Manager) removeAssetRow(a catalog.ProfileAsset) {
	_ = m.Store.DeleteProfileAsset(context.Background(), a.ProfileID, a.Kind)
	m.removeRel(a.Path)
}

func (m *Manager) removeProfileAssets(ctx context.Context, id int64) {
	assets, _ := m.Store.ProfileAssets(ctx, id)
	for _, a := range assets {
		m.removeAssetRow(a)
	}
}

func (m *Manager) removeProfileFiles(id int64) {
	dir, err := m.safeAssetPath(filepath.ToSlash(filepath.Join("profiles", fmt.Sprintf("%d", id))), false)
	if err == nil {
		_ = os.RemoveAll(dir)
	}
}

// ExportDoc is the strict portable form. It contains only preferences, never
// sessions, tokens, rules, roots, or library paths.
type ExportDoc struct {
	SchemaVersion int    `json:"schema_version"`
	Name          string `json:"name"`
	Data          Data   `json:"data"`
	AssetsOmitted bool   `json:"assets_omitted"`
}

// Export strips uploaded binaries and image references so the document is
// importable on a machine that does not have the original asset files.
func (m *Manager) Export(ctx context.Context, id int64) (ExportDoc, error) {
	p, err := m.Store.GetProfile(ctx, id)
	if err != nil {
		return ExportDoc{}, err
	}
	d, err := m.ProfileData(p)
	if err != nil {
		return ExportDoc{}, err
	}
	d.Theme.Avatar = ""
	if d.Theme.Background.Type == "image" {
		d.Theme.Background = Background{Type: "preset", Value: "ikb", Asset: ""}
	}
	return ExportDoc{SchemaVersion: 1, Name: p.Name, Data: d, AssetsOmitted: true}, nil
}

func (m *Manager) Import(ctx context.Context, doc ExportDoc) (catalog.Profile, error) {
	if err := validateName(doc.Name); err != nil {
		return catalog.Profile{}, err
	}
	if doc.SchemaVersion != 1 {
		return catalog.Profile{}, invalidf("schema_version_unsupported", "schema_version", "schema_version must be 1")
	}
	if err := ValidateData(doc.Data, ValidateOptions{CheckAssetRefs: true}); err != nil {
		return catalog.Profile{}, err
	}
	raw, err := MarshalData(doc.Data)
	if err != nil {
		return catalog.Profile{}, err
	}
	return m.Store.CreateProfile(ctx, doc.Name, raw)
}

// ParseExport parses the strict portable document. Unknown fields are rejected.
func ParseExport(jsonBytes []byte) (ExportDoc, error) {
	if len(jsonBytes) > MaxProfileDataBytes {
		return ExportDoc{}, invalidf("data_too_large", "", "export exceeds %d bytes", MaxProfileDataBytes)
	}
	if containsNull(jsonBytes) {
		return ExportDoc{}, invalidf("null_not_allowed", "", "export must not contain null")
	}
	type rawExport struct {
		SchemaVersion *int            `json:"schema_version"`
		Name          *string         `json:"name"`
		Data          json.RawMessage `json:"data"`
		AssetsOmitted *bool           `json:"assets_omitted"`
	}
	var re rawExport
	dec := json.NewDecoder(bytes.NewReader(jsonBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&re); err != nil {
		return ExportDoc{}, invalidf("invalid_json", "", "invalid export: %v", err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return ExportDoc{}, invalidf("invalid_json", "", "export must contain one JSON object")
	}
	if re.SchemaVersion == nil {
		return ExportDoc{}, invalidf("schema_version_required", "schema_version", "schema_version is required")
	}
	if *re.SchemaVersion != 1 {
		return ExportDoc{}, invalidf("schema_version_unsupported", "schema_version", "schema_version must be 1")
	}
	if re.Name == nil {
		return ExportDoc{}, invalidf("name_required", "name", "name is required")
	}
	if re.Data == nil {
		return ExportDoc{}, invalidf("data_required", "data", "data is required")
	}
	d, err := ParseData(re.Data)
	if err != nil {
		return ExportDoc{}, err
	}
	doc := ExportDoc{SchemaVersion: 1, Name: *re.Name, Data: d}
	if re.AssetsOmitted != nil {
		doc.AssetsOmitted = *re.AssetsOmitted
	}
	return doc, nil
}

// WriteJSON is a small helper for callers that need a canonical export body.
func (d ExportDoc) WriteJSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(true)
	return enc.Encode(d)
}
