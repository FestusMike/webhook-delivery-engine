package tests

import (
	"os"
	"path/filepath"
	"testing"

	"webhook-delivery-engine/config"
)

func TestMaxRequestBodyConfiguration(t *testing.T) {
	for _, tt := range []struct {
		value string
		want  int64
	}{
		{"", 1048576},
		{"2048", 2048},
		{"0", 0},
		{"-1", 0},
		{"invalid", 0},
	} {
		t.Run(tt.value, func(t *testing.T) {
			directory := t.TempDir()
			if err := os.WriteFile(filepath.Join(directory, ".env"), nil, 0600); err != nil {
				t.Fatal(err)
			}
			t.Chdir(directory)
			for key, value := range map[string]string{
				"PORT": "8000", "DEBUG": "true", "DB_HOST": "localhost", "DB_PORT": "5432",
				"DB_NAME": "config_test", "DB_USER": "config_test", "DB_PASSWORD": "config_test",
				"MAX_REQUEST_BODY_BYTES": tt.value,
			} {
				t.Setenv(key, value)
			}
			cfg, err := config.LoadDotEnv()
			if tt.want == 0 {
				if err == nil {
					t.Errorf("accepted invalid MAX_REQUEST_BODY_BYTES=%q", tt.value)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.App.MaxRequestBodyBytes != tt.want {
				t.Errorf("got limit %d, want %d", cfg.App.MaxRequestBodyBytes, tt.want)
			}
		})
	}
}
