package clashapi

import (
	"fmt"
	"os"
	"slices"
	"time"

	"gopkg.in/yaml.v3"

	"geekcom-clash/internal/config"
	"geekcom-clash/internal/paths"
)

// SavedServers lists the servers from the subscription file and the saved
// choice, for when the core is off.
func SavedServers() (GroupInfo, error) {
	g := GroupInfo{Now: AutoNode, All: []string{AutoNode}}
	c, err := config.Load()
	if err != nil || c.Current == "" {
		return g, err
	}
	data, err := os.ReadFile(paths.SubPath(c.Current))
	if err != nil {
		return g, err
	}
	var doc struct {
		Proxies []struct {
			Name string `yaml:"name"`
		} `yaml:"proxies"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return g, err
	}
	for _, p := range doc.Proxies {
		if p.Name != "" {
			g.All = append(g.All, p.Name)
		}
	}
	if slices.Contains(g.All, c.CurrentNode) {
		g.Now = c.CurrentNode
	}
	return g, nil
}

// ApplySaved gives the saved choice to a core that has just started. The unit
// runs it on every start, whoever asked for it: plugin, window or boot.
func ApplySaved() error {
	c, err := config.Load()
	if err != nil {
		return err
	}
	api := New()
	for range 25 {
		var g GroupInfo
		if g, err = api.Servers(); err == nil {
			// Global mode has its own selector, and that one may still point to DIRECT.
			if err := api.SetMode(c.Mode); err != nil {
				return err
			}
			if c.CurrentNode == "" {
				return nil
			}
			if !slices.Contains(g.All, c.CurrentNode) {
				return fmt.Errorf("server %q is not in the subscription", c.CurrentNode)
			}
			return api.Select(c.CurrentNode)
		}
		time.Sleep(200 * time.Millisecond)
	}
	return err
}
