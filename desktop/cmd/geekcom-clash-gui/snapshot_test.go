package main

import (
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"geekcom-clash/internal/config"
)

// TestSnapshots renders every screen to $SNAP_DIR without a display.
func TestSnapshots(t *testing.T) {
	dir := os.Getenv("SNAP_DIR")
	if dir == "" {
		t.Skip("SNAP_DIR is not set")
	}
	data := t.TempDir()
	t.Setenv("GEEKCOM_CLASH_DIR", data)
	os.MkdirAll(filepath.Join(data, "subscriptions"), 0o755)

	a := test.NewApp()
	a.Settings().SetTheme(geekcomTheme{})
	loadLang()
	shot := func(name string, build func(fyne.Window) fyne.CanvasObject) {
		w := test.NewWindow(nil)
		w.SetContent(build(w))
		w.Resize(fyne.NewSize(960, 640))
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		png.Encode(f, w.Canvas().Capture())
	}
	shot("welcome", func(w fyne.Window) fyne.CanvasObject { return buildWelcome(w, func() {}) })

	os.WriteFile(filepath.Join(data, "config.json"), []byte(`{"current":"Geekcom","subscriptions":{"Geekcom":"https://example.org/sub","Запасная":"https://example.org/2"}}`), 0o644)
	os.WriteFile(filepath.Join(data, "subscriptions", "Geekcom.yaml"), []byte("proxies:\n- {name: Польша}\n- {name: Болгария}\n- {name: Литва}\n- {name: Швеция}\n- {name: США}\n"), 0o644)
	mainScreen := func(w fyne.Window) fyne.CanvasObject {
		c, start, stop := buildMain(w, func() {})
		w.SetContent(c)
		start()
		time.Sleep(time.Second)
		stop()
		return c
	}
	shot("main", mainScreen)
	shot("settings", func(w fyne.Window) fyne.CanvasObject { return buildSettings(w, func() {}) })

	// The same screen while connected: a stand-in for systemctl and for the core.
	bin := t.TempDir()
	os.WriteFile(filepath.Join(bin, "systemctl"), []byte("#!/bin/sh\necho active\n"), 0o755)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	pings := map[string]int{"GEEKCOM-AUTO": 42, "Польша": 42, "Болгария": 58, "Литва": 61, "Швеция": 70, "США": 140}
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if name, ok := strings.CutSuffix(strings.TrimPrefix(r.URL.Path, "/proxies/"), "/delay"); ok {
			fmt.Fprintf(w, `{"delay":%d}`, pings[name])
			return
		}
		fmt.Fprint(w, `{"now":"Польша","all":["GEEKCOM-AUTO","Польша","Болгария","Литва","Швеция","США"]}`)
	}))
	defer core.Close()
	_, port, _ := strings.Cut(strings.TrimPrefix(core.URL, "http://"), ":")
	n, _ := strconv.Atoi(port)
	config.Set("controller_port", n)
	shot("connected", mainScreen)
}
