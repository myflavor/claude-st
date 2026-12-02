package provider

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	content := `# a comment
BLANK=
SIMPLE=hello
QUOTED="with spaces and # hash"
SINGLE='single'
EXPORTED=exported
  SPACED = spaced
PRE_SET=from-env
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	// PRE_SET already exists in the environment; .env must NOT override it.
	os.Setenv("PRE_SET", "from-shell")
	cleanup := func() {
		for _, k := range []string{"PRE_SET", "BLANK", "SIMPLE", "QUOTED", "SINGLE", "EXPORTED", "SPACED"} {
			os.Unsetenv(k)
		}
	}
	t.Cleanup(cleanup)

	if err := LoadEnvFiles([]string{path}); err != nil {
		t.Fatalf("LoadEnvFiles error: %v", err)
	}
	if got := os.Getenv("SIMPLE"); got != "hello" {
		t.Errorf("SIMPLE=%q want hello", got)
	}
	if got := os.Getenv("QUOTED"); got != "with spaces and # hash" {
		t.Errorf("QUOTED=%q want 'with spaces and # hash'", got)
	}
	if got := os.Getenv("SINGLE"); got != "single" {
		t.Errorf("SINGLE=%q want single", got)
	}
	if got := os.Getenv("SPACED"); got != "spaced" {
		t.Errorf("SPACED=%q want spaced", got)
	}
	if got := os.Getenv("PRE_SET"); got != "from-shell" {
		t.Errorf("PRE_SET=%q want from-shell (shell must override .env)", got)
	}
}

func TestLoadEnvFilesLaterFileWins(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, ".env")
	second := filepath.Join(dir, "extra.env")
	if err := os.WriteFile(first, []byte("SHARED=first\nONLY_FIRST=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, []byte("SHARED=second\nONLY_SECOND=2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, k := range []string{"SHARED", "ONLY_FIRST", "ONLY_SECOND"} {
			os.Unsetenv(k)
		}
	})

	if err := LoadEnvFiles([]string{first, second}); err != nil {
		t.Fatalf("LoadEnvFiles error: %v", err)
	}
	if got := os.Getenv("SHARED"); got != "second" {
		t.Errorf("SHARED=%q want second (later file wins)", got)
	}
	if got := os.Getenv("ONLY_FIRST"); got != "1" {
		t.Errorf("ONLY_FIRST=%q want 1", got)
	}
	if got := os.Getenv("ONLY_SECOND"); got != "2" {
		t.Errorf("ONLY_SECOND=%q want 2", got)
	}
}

func TestLoadEnvFilesShellWinsOverEveryFile(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, ".env")
	second := filepath.Join(dir, "extra.env")
	if err := os.WriteFile(first, []byte("SHARED=first\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, []byte("SHARED=second\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	os.Setenv("SHARED", "from-shell")
	t.Cleanup(func() { os.Unsetenv("SHARED") })

	if err := LoadEnvFiles([]string{first, second}); err != nil {
		t.Fatalf("LoadEnvFiles error: %v", err)
	}
	if got := os.Getenv("SHARED"); got != "from-shell" {
		t.Errorf("SHARED=%q want from-shell", got)
	}
}

func TestLoadEnvFilesMissingFile(t *testing.T) {
	if err := LoadEnvFiles([]string{filepath.Join(t.TempDir(), "nope.env")}); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLoadEnvFilesMissingEquals(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("BADLINE\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := LoadEnvFiles([]string{path}); err == nil {
		t.Fatal("expected error for line without '='")
	}
}

func TestLoadEnvFilesAtomicOnError(t *testing.T) {
	// A parse error in any file must leave the environment untouched, even for
	// keys parsed from earlier files.
	dir := t.TempDir()
	good := filepath.Join(dir, ".env")
	bad := filepath.Join(dir, "bad.env")
	if err := os.WriteFile(good, []byte("GOOD_KEY=should_not_apply\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte("BADLINE\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Unsetenv("GOOD_KEY") })

	if err := LoadEnvFiles([]string{good, bad}); err == nil {
		t.Fatal("expected error for line without '='")
	}
	if got := os.Getenv("GOOD_KEY"); got != "" {
		t.Errorf("GOOD_KEY=%q want empty (must not apply on parse error)", got)
	}
}
