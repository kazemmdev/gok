package gen

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kazemmdev/gok"
	"github.com/kazemmdev/gok/ai"
)

// AIManifest is .claude/gok-ai.json: the gok version that last wrote the
// managed AI files, and the hash of each as written. A file whose hash still
// matches was not changed by the service, so `gok ai:update` may replace it.
type AIManifest struct {
	Gok   string            `json:"gok"`
	Files map[string]string `json:"files"`
}

// AIUpdate reports what UpdateAI did, by path.
type AIUpdate struct {
	Created   []string // new in this gok version
	Updated   []string // replaced with this version
	Removed   []string // no longer shipped, and unchanged by the service
	Kept      []string // changed by the service, so left alone (use force)
	Skipped   []string // deleted by the service, so not brought back
	Unchanged int
}

// managedAI returns gok's managed AI files by service-relative path.
func managedAI() (map[string][]byte, error) {
	files := map[string][]byte{}
	err := fs.WalkDir(ai.FS, "files", func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		rel := strings.TrimPrefix(p, "files/")
		if !ai.Managed(rel) {
			return nil
		}
		if strings.HasSuffix(rel, ".tmpl") {
			return fmt.Errorf("%s: a managed AI file cannot be a template", p)
		}
		b, err := fs.ReadFile(ai.FS, p)
		files[rel] = b
		return err
	})
	return files, err
}

func hashOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// newAIManifest records the managed files exactly as gok ships them.
func newAIManifest() ([]byte, error) {
	files, err := managedAI()
	if err != nil {
		return nil, err
	}
	m := AIManifest{Gok: gok.Version, Files: map[string]string{}}
	for rel, b := range files {
		m.Files[rel] = hashOf(b)
	}
	return marshalManifest(m)
}

func marshalManifest(m AIManifest) ([]byte, error) {
	b, err := json.MarshalIndent(m, "", "  ") // map keys are sorted
	return append(b, '\n'), err
}

// UpdateAI brings the managed AI files of the service at root up to this gok
// version. A file the service changed or deleted is left as it is, unless
// force; the files the service owns (CLAUDE.md, archive, specs...) are never read.
func UpdateAI(root string, force bool) (*AIUpdate, error) {
	shipped, err := managedAI()
	if err != nil {
		return nil, err
	}
	old := AIManifest{Files: map[string]string{}}
	if b, err := os.ReadFile(filepath.Join(root, ai.ManifestPath)); err == nil {
		if err := json.Unmarshal(b, &old); err != nil {
			return nil, fmt.Errorf("%s: %w", ai.ManifestPath, err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	} else if _, err := os.Stat(filepath.Join(root, ".claude")); err != nil {
		return nil, errors.New("this service has no AI setup (create one with `gok new --ai`)")
	}
	if old.Files == nil {
		old.Files = map[string]string{}
	}

	r := &AIUpdate{}
	next := AIManifest{Gok: gok.Version, Files: map[string]string{}}
	paths := make([]string, 0, len(shipped))
	for rel := range shipped {
		paths = append(paths, rel)
	}
	sort.Strings(paths)

	for _, rel := range paths {
		want := shipped[rel]
		full := filepath.Join(root, filepath.FromSlash(rel))
		recorded, known := old.Files[rel]
		cur, err := os.ReadFile(full)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			if known && !force {
				r.Skipped = append(r.Skipped, rel)
				next.Files[rel] = recorded
				continue
			}
			r.Created = append(r.Created, rel)
		case err != nil:
			return r, err
		case string(cur) == string(want):
			r.Unchanged++
			next.Files[rel] = hashOf(want)
			continue
		case force || (known && hashOf(cur) == recorded):
			r.Updated = append(r.Updated, rel)
		default:
			r.Kept = append(r.Kept, rel)
			if known {
				next.Files[rel] = recorded
			}
			continue
		}
		if err := writeAIFile(full, want); err != nil {
			return r, err
		}
		next.Files[rel] = hashOf(want)
	}

	// Files an older gok shipped and this one does not.
	for rel, recorded := range old.Files {
		if _, ok := shipped[rel]; ok {
			continue
		}
		full := filepath.Join(root, filepath.FromSlash(rel))
		cur, err := os.ReadFile(full)
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			return r, err
		case force || hashOf(cur) == recorded:
			if err := os.Remove(full); err != nil {
				return r, err
			}
			r.Removed = append(r.Removed, rel)
		default:
			r.Kept = append(r.Kept, rel)
		}
	}
	sort.Strings(r.Removed)
	sort.Strings(r.Kept)

	b, err := marshalManifest(next)
	if err != nil {
		return r, err
	}
	return r, os.WriteFile(filepath.Join(root, ai.ManifestPath), b, 0o644)
}

func writeAIFile(full string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if strings.HasSuffix(full, ".sh") || filepath.Base(filepath.Dir(full)) == ".githooks" {
		mode = 0o755
	}
	if err := os.WriteFile(full, b, mode); err != nil {
		return err
	}
	return os.Chmod(full, mode) // WriteFile keeps the mode of a file that exists
}
