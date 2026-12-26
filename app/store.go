package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Forward struct {
	Distro  string `json:"distro"`
	Listen  int    `json:"listen"`
	Target  int    `json:"target"`
	Startup bool   `json:"startup"`
}

type Task struct {
	Name    string `json:"name"`
	Cron    string `json:"cron"`
	Distro  string `json:"distro"`
	Command string `json:"command"`
	Admin   bool   `json:"admin"`
}

type Data struct {
	Forwards []Forward `json:"forwards"`
	Tasks    []Task    `json:"tasks"`
}

var mu sync.Mutex

func root() string {
	exe, _ := os.Executable()
	return filepath.Dir(filepath.Dir(exe))
}

func loadEnvToken() string {
	b, _ := os.ReadFile(filepath.Join(root(), ".env"))
	_, v, _ := strings.Cut(strings.TrimSpace(string(b)), "GUAIVA_TOKEN=")
	return v
}

func load() (Data, error) {
	d := Data{[]Forward{}, []Task{}}
	b, err := os.ReadFile(filepath.Join(root(), "data.json"))
	if os.IsNotExist(err) {
		return d, nil
	}
	if err != nil {
		return d, err
	}
	err = json.Unmarshal(b, &d)
	return d, err
}

func update(fn func(*Data) error) error {
	mu.Lock()
	defer mu.Unlock()
	d, err := load()
	if err != nil {
		return err
	}
	if err = fn(&d); err != nil {
		return err
	}
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root(), "data.json"), b, 0600)
}
