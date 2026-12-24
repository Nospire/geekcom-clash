package config

import (
	"bytes"
	"os"
	"testing"

	"geekcom-clash/internal/paths"
)

func TestChangeKeepsForeignKeys(t *testing.T) {
	t.Setenv("GEEKCOM_CLASH_DIR", t.TempDir())
	os.WriteFile(paths.ConfigJSON(), []byte(`{"timeout": 15, "current": null, "current_node": null}`), 0o644)
	if err := RegisterSub("home", "https://example.org"); err != nil {
		t.Fatal(err)
	}
	c, err := Load()
	if err != nil || c.Current != "home" {
		t.Fatalf("%+v %v", c, err)
	}
	if err := RemoveSub("home"); err != nil {
		t.Fatal(err)
	}
	if c, _ := Load(); c.Current != "" || len(c.Subscriptions) != 0 {
		t.Fatalf("%+v", c)
	}
	if data, _ := os.ReadFile(paths.ConfigJSON()); !bytes.Contains(data, []byte(`"timeout": 15`)) {
		t.Fatalf("the plugin's key is gone: %s", data)
	}
}

func TestChangeRefusesBrokenFile(t *testing.T) {
	t.Setenv("GEEKCOM_CLASH_DIR", t.TempDir())
	os.WriteFile(paths.ConfigJSON(), []byte(`{"subscriptions": {"home"`), 0o644)
	if Set("mode", "global") == nil {
		t.Fatal("a broken config was overwritten")
	}
}
