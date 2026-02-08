package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

type SettingsService struct {
	mu     sync.RWMutex
	cached Settings
	loaded bool
}

func NewSettingsService() *SettingsService {
	return &SettingsService{}
}

func (s *SettingsService) Get(ctx context.Context) (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.loaded {
		settings, err := loadSettings()
		if err != nil {
			return Settings{}, err
		}
		s.cached = settings
		s.loaded = true
	}

	return s.cached, nil
}

func (s *SettingsService) Update(ctx context.Context, updated Settings) (Settings, error) {
	s.mu.Lock()
	s.cached = updated
	s.loaded = true
	s.mu.Unlock()

	return updated, saveSettings(updated)
}

func (s *SettingsService) UpdatePreferredEngine(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	settings := s.cached
	settings.PreferredEngine = id
	s.cached = settings
	s.loaded = true

	return saveSettings(settings)
}

func (s *SettingsService) SetAutoStart(ctx context.Context, enabled bool) (Settings, error) {
	if err := setLoginItem(ctx, enabled); err != nil {
		return s.cached, err
	}

	s.mu.Lock()
	settings := s.cached
	settings.AutoStart = enabled
	s.cached = settings
	s.loaded = true
	s.mu.Unlock()

	return settings, saveSettings(settings)
}

func settingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Container Desktop", "settings.json"), nil
}

func loadSettings() (Settings, error) {
	path, err := settingsPath()
	if err != nil {
		return Settings{}, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Settings{}, nil
		}
		return Settings{}, err
	}

	var settings Settings
	if err := json.Unmarshal(data, &settings); err != nil {
		return Settings{}, err
	}

	return settings, nil
}

func saveSettings(settings Settings) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}

func setLoginItem(ctx context.Context, enabled bool) error {
	appPath, err := appBundlePath()
	if err != nil {
		return err
	}

	escapedPath := strings.ReplaceAll(appPath, "\"", "\\\"")
	script := fmt.Sprintf(`tell application "System Events"
set appPath to "%s"
if %t then
	if exists login item "Container Desktop" then
		set path of login item "Container Desktop" to appPath
	else
		make login item at end with properties {name:"Container Desktop", path:appPath, hidden:false}
	end if
else
	if exists login item "Container Desktop" then
		delete login item "Container Desktop"
	end if
end if
end tell`, escapedPath, enabled)

	cmd := exec.CommandContext(ctx, "osascript", "-e", script)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("login item update failed: %s", strings.TrimSpace(string(output)))
	}

	return nil
}

func appBundlePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	const marker = "/Contents/MacOS/"
	idx := strings.Index(exe, marker)
	if idx == -1 {
		return "", fmt.Errorf("autostart requires running from a .app bundle")
	}
	return exe[:idx], nil
}
