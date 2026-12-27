package jety

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadInConfigJSONTrailingData(t *testing.T) {
	for _, test := range []struct {
		name    string
		suffix  string
		wantErr bool
	}{
		{name: "end of file"},
		{name: "whitespace", suffix: " \n\t\r"},
		{name: "second object", suffix: ` {"port": 9090}`, wantErr: true},
		{name: "second array", suffix: ` []`, wantErr: true},
		{name: "null", suffix: ` null`, wantErr: true},
		{name: "garbage", suffix: ` trailing`, wantErr: true},
		{name: "incomplete value", suffix: ` {`, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := NewConfigManager().WithEnvPrefix("JETY_TRAILING_TEST_")
			path := filepath.Join(t.TempDir(), "config.json")
			config.SetConfigFile(path)
			if err := config.SetConfigType("json"); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(`{"port": 7070}`), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := config.ReadInConfig(); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(`{"port": 8080}`+test.suffix), 0o600); err != nil {
				t.Fatal(err)
			}
			err := config.ReadInConfig()
			if (err != nil) != test.wantErr {
				t.Fatalf("ReadInConfig() error = %v, wantErr %v", err, test.wantErr)
			}
			wantPort := 8080
			if test.wantErr {
				wantPort = 7070
			}
			if got := config.GetInt("port"); got != wantPort {
				t.Fatalf("port = %d, want %d", got, wantPort)
			}
		})
	}
}
