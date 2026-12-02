package provider

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type envEntry struct {
	key, val string
	path     string
	line     int
}

// LoadEnvFiles parses each dotenv file in order and exports its KEY=VALUE
// entries into the process environment. Later files override earlier ones,
// and variables already set before this call (shell exports) win over every
// file. All files are parsed before anything is applied, so a parse error
// leaves the environment untouched.
func LoadEnvFiles(paths []string) error {
	var entries []envEntry
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		parsed, err := parseEnv(f, path)
		f.Close()
		if err != nil {
			return err
		}
		entries = append(entries, parsed...)
	}

	applied := make(map[string]bool, len(entries))
	for _, e := range entries {
		if !applied[e.key] {
			if _, ok := os.LookupEnv(e.key); ok {
				continue
			}
		}
		if err := os.Setenv(e.key, e.val); err != nil {
			return fmt.Errorf("%s:%d: %w", e.path, e.line, err)
		}
		applied[e.key] = true
	}
	return nil
}

func parseEnv(r *os.File, path string) ([]envEntry, error) {
	var entries []envEntry
	sc := bufio.NewScanner(r)
	ln := 0
	for sc.Scan() {
		ln++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			return nil, fmt.Errorf("%s:%d: missing '='", path, ln)
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		if key == "" {
			return nil, fmt.Errorf("%s:%d: empty key", path, ln)
		}
		if len(val) >= 2 && (val[0] == '"' && val[len(val)-1] == '"' || val[0] == '\'' && val[len(val)-1] == '\'') {
			val = val[1 : len(val)-1]
		}
		entries = append(entries, envEntry{key, val, path, ln})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}
