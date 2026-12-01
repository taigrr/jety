package jety

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadInConfigReloadPreservesLastGoodSettings(t *testing.T) {
	for _, format := range []struct {
		name, initial, malformed, replacement string
	}{
		{"json", `{"host":"first","removed":"old","fallback":"file","priority":"file"}`, `{"host":"partial",`, `{"host":"second","priority":"new-file"}`},
		{"yaml", "host: first\nremoved: old\nfallback: file\npriority: file\n", "host: partial\nbroken: [\n", "host: second\npriority: new-file\n"},
		{"toml", "host = 'first'\nremoved = 'old'\nfallback = 'file'\npriority = 'file'\n", "host = 'partial'\nbroken = [\n", "host = 'second'\npriority = 'new-file'\n"},
	} {
		t.Run(format.name, func(t *testing.T) {
			manager := NewConfigManager().WithEnvPrefix("JETY_RELOAD_TEST_UNUSED_")
			manager.SetDefault("fallback", "default")
			manager.Set("priority", "override")
			path := filepath.Join(t.TempDir(), "config."+format.name)
			manager.SetConfigFile(path)
			if err := manager.SetConfigType(format.name); err != nil {
				t.Fatal(err)
			}
			write := func(content string) {
				t.Helper()
				if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			write(format.initial)
			if err := manager.ReadInConfig(); err != nil {
				t.Fatal(err)
			}
			expected := map[string]any{"host": "first", "removed": "old", "fallback": "file", "priority": "override"}
			if got := manager.AllSettings(); !reflect.DeepEqual(got, expected) {
				t.Fatalf("initial settings = %#v, want %#v", got, expected)
			}
			for _, failure := range []struct {
				name, content string
				want          error
			}{
				{"malformed", format.malformed, nil},
				{"empty", "", ErrConfigFileEmpty},
				{"missing", "", ErrConfigFileNotFound},
			} {
				t.Run(failure.name, func(t *testing.T) {
					if failure.name == "missing" {
						if err := os.Remove(path); err != nil {
							t.Fatal(err)
						}
					} else {
						write(failure.content)
					}
					err := manager.ReadInConfig()
					if err == nil || (failure.want != nil && !errors.Is(err, failure.want)) {
						t.Fatalf("ReadInConfig() = %v, want error %v", err, failure.want)
					}
					if got := manager.AllSettings(); !reflect.DeepEqual(got, expected) {
						t.Errorf("failed reload changed settings: %#v, want %#v", got, expected)
					}
					if got := manager.ConfigFileUsed(); got != path {
						t.Errorf("ConfigFileUsed() = %q, want %q", got, path)
					}
				})
			}
			write(format.replacement)
			if err := manager.ReadInConfig(); err != nil {
				t.Fatal(err)
			}
			expected = map[string]any{"host": "second", "fallback": "default", "priority": "override"}
			if got := manager.AllSettings(); !reflect.DeepEqual(got, expected) {
				t.Fatalf("successful reload = %#v, want %#v", got, expected)
			}
		})
	}
}
