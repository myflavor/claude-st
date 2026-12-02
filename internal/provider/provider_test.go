package provider

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestFilesWithSuffix(t *testing.T) {
	cases := []struct {
		name   string
		suffix string
		files  []string
		want   []string
	}{
		{
			name:   "mcp",
			suffix: mcpFileSuffix,
			files:  []string{".mcp.json", "github.mcp.json", "extra.json", "notes.mcp.json.bak"},
			want:   []string{".mcp.json", "github.mcp.json"},
		},
		{
			name:   "env",
			suffix: envFileSuffix,
			files:  []string{".env", "a.env", "z.env", "env", "x.env.example"},
			want:   []string{".env", "a.env", "z.env"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, name := range tc.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			// A directory with a matching name is not a config file.
			if err := os.Mkdir(filepath.Join(dir, "sub"+tc.suffix), 0o755); err != nil {
				t.Fatal(err)
			}

			got, err := filesWithSuffix(dir, tc.suffix)
			if err != nil {
				t.Fatalf("filesWithSuffix error: %v", err)
			}
			want := make([]string, len(tc.want))
			for i, name := range tc.want {
				want[i] = filepath.Join(dir, name)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("filesWithSuffix = %v, want %v", got, want)
			}
		})
	}
}

func TestFilesWithSuffixMissingDir(t *testing.T) {
	got, err := filesWithSuffix(filepath.Join(t.TempDir(), "nope"), mcpFileSuffix)
	if err != nil {
		t.Fatalf("missing dir should not be an error, got: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %v, want no files", got)
	}
}
