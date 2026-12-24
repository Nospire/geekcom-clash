// Package config is the one config.json shared by the Decky plugin, the desktop
// window and the service.
package config

import (
	"encoding/json"
	"fmt"
	"os"

	"geekcom-clash/internal/paths"
)

type Config struct {
	Current           string            `json:"current"`
	CurrentNode       string            `json:"current_node"`
	Secret            string            `json:"secret"`
	OverrideDNS       bool              `json:"override_dns"`
	EnhancedMode      string            `json:"enhanced_mode"`
	Mode              string            `json:"mode"` // маршрутизация: rule|global|direct (запоминается между запусками)
	ControllerPort    int               `json:"controller_port"`
	AllowRemoteAccess bool              `json:"allow_remote_access"`
	Dashboard         string            `json:"dashboard"`
	SkipSteamDownload bool              `json:"skip_steam_download"`
	Autostart         bool              `json:"autostart"`
	Subscriptions     map[string]string `json:"subscriptions"`
}

func Defaults() Config {
	return Config{
		EnhancedMode:   "fake-ip",
		Mode:           "rule",
		ControllerPort: 9090,
		OverrideDNS:    true,
		Subscriptions:  map[string]string{},
	}
}

// change reads the whole file, applies fn and swaps the file in one step, so that
// keys only the plugin knows survive and nobody ever reads half a file.
// shortcut: no lock between the plugin and the window, add one if both ever write at once.
func change(fn func(raw map[string]any)) error {
	raw := map[string]any{}
	data, err := os.ReadFile(paths.ConfigJSON())
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if len(data) > 0 {
		// Never write over a file that could not be read: it holds the subscriptions.
		if err := json.Unmarshal(data, &raw); err != nil {
			return fmt.Errorf("config.json: %w", err)
		}
	}
	fn(raw)
	data, err = json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(paths.DataDir(), 0o755); err != nil {
		return err
	}
	// 0644: the plugin writes as root, the service reads as the user.
	tmp := paths.ConfigJSON() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, paths.ConfigJSON())
}

// Set stores one setting.
func Set(key string, value any) error {
	return change(func(raw map[string]any) { raw[key] = value })
}

// SetCurrent switches the active subscription.
func SetCurrent(name string) error { return Set("current", name) }

// RegisterSub adds a subscription; the first one becomes the active one.
func RegisterSub(name, url string) error {
	return change(func(raw map[string]any) {
		subs, _ := raw["subscriptions"].(map[string]any)
		if subs == nil {
			subs = map[string]any{}
		}
		subs[name] = url
		raw["subscriptions"] = subs
		if cur, _ := raw["current"].(string); cur == "" {
			raw["current"] = name
		}
	})
}

// RemoveSub deletes a subscription and its file. If it was the active one, any
// other takes its place.
func RemoveSub(name string) error {
	err := change(func(raw map[string]any) {
		subs, _ := raw["subscriptions"].(map[string]any)
		delete(subs, name)
		if cur, _ := raw["current"].(string); cur == name {
			raw["current"] = nil
			for k := range subs {
				raw["current"] = k
				break
			}
		}
	})
	if err != nil {
		return err
	}
	os.Remove(paths.SubPath(name))
	return nil
}

// Load читает config.json из канонического каталога. Отсутствие файла — не
// ошибка (вернутся дефолты).
func Load() (Config, error) {
	c := Defaults()
	data, err := os.ReadFile(paths.ConfigJSON())
	if err != nil {
		if os.IsNotExist(err) {
			return c, nil
		}
		return c, err
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, err
	}
	if c.Subscriptions == nil {
		c.Subscriptions = map[string]string{}
	}
	return c, nil
}
