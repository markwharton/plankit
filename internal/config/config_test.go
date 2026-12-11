package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAbsentFileIsNotConfigured(t *testing.T) {
	_, err := Load(t.TempDir())
	if !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("err = %v, want ErrNotConfigured", err)
	}
}

func TestRoundTripDefault(t *testing.T) {
	dir := t.TempDir()
	if err := Write(dir, Default("main")); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Guard.ResolvedMode() != "block" || cfg.Preserve.ResolvedMode() != "manual" || cfg.Release.Branch != "main" {
		t.Fatalf("round trip: %+v", cfg)
	}
	if len(cfg.Changelog.Types) != 14 {
		t.Fatalf("type table: %d entries", len(cfg.Changelog.Types))
	}
}

func TestV1FileParsesUnchanged(t *testing.T) {
	// The shape plankit's own repository has carried since v1.
	dir := t.TempDir()
	write(t, dir, `{
  "changelog": {"types": [{"type": "plan", "section": "Plans", "hidden": true}]},
  "guard": {"branches": ["main"], "mode": "block", "push": "block"},
  "preserve": {"mode": "manual"},
  "release": {"branch": "main", "hooks": {"preRelease": "go test ./..."}}
}`)
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("v1 config rejected: %v", err)
	}
	if cfg.Release.Hooks.PreRelease == "" || !cfg.Changelog.Types[0].Hidden {
		t.Fatalf("fields lost: %+v", cfg)
	}
}

// A key this build does not know is ignored at every level, and the
// keys it does know are read as usual: a file written for a newer pk
// still loads.
func TestAnUnknownKeyIsIgnored(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, `{"changelog": {"later": "x"}, "guard": {"later": ["x"], "mode": "ask"}, "later": {"x": 1}}`)
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("an unknown key failed the file: %v", err)
	}
	if cfg.Guard.Mode != ModeAsk {
		t.Fatalf("a known key beside an unknown one was lost: %+v", cfg.Guard)
	}
}

func TestInvalidModeFailsWithKey(t *testing.T) {
	cases := []struct{ body, key string }{
		{`{"guard": {"mode": "blok"}}`, "guard.mode"},
		{`{"guard": {"push": "maybe"}}`, "guard.push"},
		{`{"preserve": {"mode": "always"}}`, "preserve.mode"},
		{`{"changelog": {"types": [{"type": ""}]}}`, "changelog.types[0]"},
		{`{"changelog": {"types": [{"type": "feat"}]}}`, "section is required"},
		{`{"changelog": {"versionFiles": [{"path": "a.json", "type": "json"}, {"path": "b.yaml", "type": "yaml"}]}}`, "changelog.versionFiles[1] (b.yaml)"},
		{`{"release": {"branch": "-main"}}`, "release.branch"},
	}
	for _, tc := range cases {
		dir := t.TempDir()
		write(t, dir, tc.body)
		_, err := Load(dir)
		if err == nil || !strings.Contains(err.Error(), tc.key) {
			t.Errorf("%s: err = %v, want %q named", tc.body, err, tc.key)
		}
	}
}

// What the two checks accept: a json version file, one that leaves
// its type out, and an ordinary release branch.
func TestVersionFilesAndReleaseBranchThatLoad(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, `{"changelog": {"versionFiles": [{"path": "a.json", "type": "json"}, {"path": "b.json", "type": ""}]}, "release": {"branch": "main"}}`)
	if _, err := Load(dir); err != nil {
		t.Fatalf("a valid file must load: %v", err)
	}
}

func TestAbsentModesResolveToDefaults(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, `{"guard": {"branches": ["main"]}}`)
	cfg, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Guard.ResolvedMode() != DefaultGuardMode || cfg.Guard.ResolvedPush() != DefaultGuardPush || cfg.Preserve.ResolvedMode() != DefaultPreserveMode {
		t.Fatalf("defaults: %+v", cfg)
	}
	if cfg.Preserve.ResolvedDir() != "docs/plans" || cfg.Preserve.DirPath(dir) != filepath.Join(dir, "docs", "plans") {
		t.Fatalf("plans dir: %q %q", cfg.Preserve.ResolvedDir(), cfg.Preserve.DirPath(dir))
	}
}

func TestPreserveDirIsValidated(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, `{"preserve": {"dir": "documentation/plans"}}`)
	cfg, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Preserve.ResolvedDir() != "documentation/plans" || cfg.Preserve.DirPath(dir) != filepath.Join(dir, "documentation", "plans") {
		t.Fatalf("configured dir: %q %q", cfg.Preserve.ResolvedDir(), cfg.Preserve.DirPath(dir))
	}
	for _, bad := range []string{"/abs", "C:/abs", "../out", "docs/../x", "docs/plans/", "./docs", ".", "..", "docs\\plans", "docs//plans"} {
		write(t, dir, `{"preserve": {"dir": "`+strings.ReplaceAll(bad, `\`, `\\`)+`"}}`)
		_, err := Load(dir)
		if err == nil || !strings.Contains(err.Error(), "preserve.dir") {
			t.Errorf("%q: err = %v, want preserve.dir named", bad, err)
		}
	}
}

// TestWrittenConfigIsSorted holds the file pk init writes to sorted
// keys at every level. Struct field order is what json.Marshal
// follows, so a field appended out of order fails here.
func TestWrittenConfigIsSorted(t *testing.T) {
	data, err := json.Marshal(Default("main"))
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	var walk func(path string)
	walk = func(path string) {
		tok, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		d, ok := tok.(json.Delim)
		if !ok {
			return // scalar
		}
		switch d {
		case '{':
			prev := ""
			for dec.More() {
				k, _ := dec.Token()
				key := k.(string)
				if prev != "" && key < prev {
					t.Errorf("%s: key %q follows %q; the written config must be sorted at every level", path, key, prev)
				}
				prev = key
				walk(path + "." + key)
			}
			dec.Token() // '}'
		case '[':
			for i := 0; dec.More(); i++ {
				walk(fmt.Sprintf("%s[%d]", path, i))
			}
			dec.Token() // ']'
		}
	}
	walk("$")
	if _, err := dec.Token(); err != io.EOF {
		t.Fatalf("trailing tokens: %v", err)
	}
}

// UnknownKeys names what Load ignores, at every level, and nothing it
// reads.
func TestUnknownKeysNamesWhatLoadIgnores(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, `{"$schema": "x", "changelog": {"links": "relative", "types": [{"type": "feat", "section": "Added"}, {"type": "fix", "section": "Fixed", "colour": "red"}]}, "guard": {"brnaches": ["main"], "mode": "ask"}, "later": {"x": 1}}`)
	got, err := UnknownKeys(dir)
	if err != nil {
		t.Fatal(err)
	}
	if want := "changelog.types[1].colour guard.brnaches later"; strings.Join(got, " ") != want {
		t.Fatalf("UnknownKeys = %v, want %s", got, want)
	}
	if _, err := Load(dir); err != nil {
		t.Fatalf("the same file must load: %v", err)
	}

	write(t, dir, `{"guard": {"branches": ["main"]}, "release": {"branch": "main", "hooks": {"prePush": "true"}}}`)
	if got, _ := UnknownKeys(dir); len(got) != 0 {
		t.Fatalf("a file of known keys gave %v", got)
	}
}
