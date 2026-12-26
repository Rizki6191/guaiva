package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
)

type Distro struct {
	Name    string `json:"name"`
	State   string `json:"state"`
	Version string `json:"version"`
	Default bool   `json:"default"`
}

func runIn(stdin, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, name, args...)
	hide(c)
	c.Env = append(os.Environ(), "WSL_UTF8=1")
	c.Stdin = strings.NewReader(stdin)
	c.WaitDelay = 2 * time.Second
	out, err := c.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%s: %v %s", name, err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

func run(name string, args ...string) (string, error) { return runIn("", name, args...) }

func distros() ([]Distro, error) {
	out, err := run("wsl.exe", "-l", "-v")
	if err != nil {
		return nil, err
	}
	list := []Distro{}
	for i, line := range strings.Split(out, "\n") {
		def := strings.HasPrefix(strings.TrimSpace(line), "*")
		f := strings.Fields(strings.Replace(line, "*", "", 1))
		if i == 0 || len(f) < 3 || strings.HasPrefix(f[0], "docker-desktop") {
			continue
		}
		list = append(list, Distro{f[0], f[1], f[2], def})
	}
	return list, nil
}

func checkDistro(name string) error {
	list, err := distros()
	for _, d := range list {
		if d.Name == name {
			return nil
		}
	}
	if err != nil {
		return err
	}
	return errors.New("distro tidak ditemukan")
}

func listDistros(_ *http.Request) (any, error) { return distros() }

func openApp(r *http.Request) (any, error) {
	in, err := decode[struct{ Distro, App, Path string }](r)
	if err != nil {
		return nil, err
	}
	if err = checkDistro(in.Distro); err != nil {
		return nil, err
	}
	var c *exec.Cmd
	switch in.App {
	case "terminal":
		c = exec.Command("cmd.exe", "/c", "start", "", "wsl.exe", "-d", in.Distro, "--cd", "~")
		hide(c)
	case "vscode":
		args := []string{"/c", "code", "--remote", "wsl+" + in.Distro}
		if in.Path != "" {
			list, e := recents(in.Distro)
			if e != nil {
				return nil, e
			}
			if !slices.ContainsFunc(list, func(x Recent) bool { return x.Path == in.Path }) {
				return nil, errors.New("project tidak ada di daftar recent")
			}
			args = append(args, in.Path)
		}
		c = exec.Command("cmd.exe", args...)
		hide(c)
	case "explorer":
		c = exec.Command("explorer.exe", `\\wsl.localhost\`+in.Distro)
	default:
		return nil, errors.New("aplikasi tidak dikenal")
	}
	if err = c.Start(); err != nil {
		return nil, err
	}
	go c.Wait()
	return true, nil
}
