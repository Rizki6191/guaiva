package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type Recent struct {
	Path string    `json:"path"`
	Used time.Time `json:"used"`
}

func wslPath(uri, distro string) (string, bool) {
	rest, ok := strings.CutPrefix(uri, "vscode-remote://")
	if !ok {
		return "", false
	}
	host, path, ok := strings.Cut(rest, "/")
	host, err := url.PathUnescape(host)
	if !ok || err != nil || !strings.EqualFold(host, "wsl+"+distro) {
		return "", false
	}
	path, err = url.PathUnescape("/" + path)
	return path, err == nil && !strings.ContainsAny(path, "&|<>^%\"\r\n")
}

func recents(distro string) ([]Recent, error) {
	dir := filepath.Join(os.Getenv("APPDATA"), "Code", "User", "workspaceStorage")
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return []Recent{}, nil
	}
	if err != nil {
		return nil, err
	}
	list := []Recent{}
	for _, e := range entries {
		file := filepath.Join(dir, e.Name(), "workspace.json")
		b, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		var w struct{ Folder, Workspace string }
		if json.Unmarshal(b, &w) != nil {
			continue
		}
		path, ok := wslPath(w.Folder+w.Workspace, distro)
		if !ok {
			continue
		}
		info, err := os.Stat(filepath.Join(dir, e.Name(), "state.vscdb"))
		if err != nil {
			info, err = os.Stat(file)
		}
		if err == nil {
			list = append(list, Recent{path, info.ModTime()})
		}
	}
	slices.SortFunc(list, func(a, b Recent) int { return b.Used.Compare(a.Used) })
	return list, nil
}

func listRecents(r *http.Request) (any, error) {
	distro := r.URL.Query().Get("distro")
	if err := checkDistro(distro); err != nil {
		return nil, err
	}
	return recents(distro)
}
