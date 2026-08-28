package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReadsDotEnvFromParentDirectory(t *testing.T) {
	projectDir := t.TempDir()
	serverDir := filepath.Join(projectDir, "server")
	if err := os.Mkdir(serverDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dotEnv := "APP_ENV=test\nLLM_BASE_URL=https://example.invalid/v1\nLLM_API_KEY=test-key\nLLM_MODEL=file-model\n"
	if err := os.WriteFile(filepath.Join(projectDir, ".env"), []byte(dotEnv), 0o600); err != nil {
		t.Fatal(err)
	}

	restoreWorkingDirectory(t, serverDir)
	unsetEnvironment(t, "APP_ENV", "LLM_BASE_URL", "LLM_API_KEY", "LLM_MODEL")

	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.AppEnv != "test" || got.LLMBaseURL != "https://example.invalid/v1" ||
		got.LLMAPIKey != "test-key" || got.LLMModel != "file-model" {
		t.Fatalf("parent .env was not loaded: %+v", got)
	}
}

func TestLoadKeepsProcessEnvironmentOverDotEnv(t *testing.T) {
	projectDir := t.TempDir()
	serverDir := filepath.Join(projectDir, "server")
	if err := os.Mkdir(serverDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dotEnv := "APP_ENV=test\nLLM_MODEL=file-model\n"
	if err := os.WriteFile(filepath.Join(projectDir, ".env"), []byte(dotEnv), 0o600); err != nil {
		t.Fatal(err)
	}

	restoreWorkingDirectory(t, serverDir)
	unsetEnvironment(t, "APP_ENV")
	t.Setenv("LLM_MODEL", "process-model")

	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.LLMModel != "process-model" {
		t.Fatalf("process environment should win, got %q", got.LLMModel)
	}
}

func restoreWorkingDirectory(t *testing.T, dir string) {
	t.Helper()
	original, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(original); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})
}

func unsetEnvironment(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		value, existed := os.LookupEnv(name)
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
		name, value, existed := name, value, existed
		t.Cleanup(func() {
			if existed {
				_ = os.Setenv(name, value)
			} else {
				_ = os.Unsetenv(name)
			}
		})
	}
}
