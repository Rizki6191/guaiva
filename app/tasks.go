package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var taskName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

var weekdays = []string{"SUN", "MON", "TUE", "WED", "THU", "FRI", "SAT", "SUN"}

func num(s string, lo, hi int) (int, bool) {
	n, err := strconv.Atoi(s)
	return n, err == nil && n >= lo && n <= hi
}

func days(s string) (string, bool) {
	out := []string{}
	for _, part := range strings.Split(s, ",") {
		a, b, ranged := strings.Cut(part, "-")
		if !ranged {
			b = a
		}
		x, ok1 := num(a, 0, 7)
		y, ok2 := num(b, 0, 7)
		if !ok1 || !ok2 || x > y {
			return "", false
		}
		for i := x; i <= y; i++ {
			if !slices.Contains(out, weekdays[i]) {
				out = append(out, weekdays[i])
			}
		}
	}
	return strings.Join(out, ","), true
}

func trigger(cron string) ([]string, error) {
	bad := errors.New("pola cron ini tidak bisa dikonversi ke pemicu Windows")
	f := strings.Fields(cron)
	if len(f) != 5 || f[3] != "*" {
		return nil, bad
	}
	mi, h, dom, dow := f[0], f[1], f[2], f[4]
	rest := dom == "*" && dow == "*"
	if v, ok := strings.CutPrefix(mi, "*/"); ok && h == "*" && rest {
		if n, ok := num(v, 1, 59); ok {
			return []string{"/sc", "minute", "/mo", strconv.Itoa(n)}, nil
		}
	}
	m, ok := num(mi, 0, 59)
	if !ok {
		return nil, bad
	}
	if rest && (h == "*" || strings.HasPrefix(h, "*/")) {
		n, ok := 1, true
		if h != "*" {
			n, ok = num(h[2:], 1, 23)
		}
		if ok {
			return []string{"/sc", "hourly", "/mo", strconv.Itoa(n), "/st", fmt.Sprintf("00:%02d", m)}, nil
		}
	}
	hh, ok := num(h, 0, 23)
	if !ok {
		return nil, bad
	}
	at := fmt.Sprintf("%02d:%02d", hh, m)
	if rest {
		return []string{"/sc", "daily", "/st", at}, nil
	}
	if dom == "*" {
		if d, ok := days(dow); ok {
			return []string{"/sc", "weekly", "/d", d, "/st", at}, nil
		}
	}
	if d, ok := num(dom, 1, 31); ok && dow == "*" {
		return []string{"/sc", "monthly", "/d", strconv.Itoa(d), "/st", at}, nil
	}
	return nil, bad
}

func saveTask(r *http.Request) (any, error) {
	t, err := decode[Task](r)
	if err != nil {
		return nil, err
	}
	if !taskName.MatchString(t.Name) || strings.TrimSpace(t.Command) == "" {
		return nil, errors.New("nama (huruf, angka, - _) dan perintah wajib diisi")
	}
	if t.Distro != "" {
		if err = checkDistro(t.Distro); err != nil {
			return nil, err
		}
	}
	args, err := trigger(t.Cron)
	if err != nil {
		return nil, err
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	level := "limited"
	if t.Admin {
		level = "highest"
	}
	args = append([]string{"/create", "/f", "/tn", `guaiva\` + t.Name, "/tr", `"` + exe + `" run ` + t.Name, "/rl", level}, args...)
	return true, update(func(d *Data) error {
		if _, err := run("schtasks.exe", args...); err != nil {
			return err
		}
		d.Tasks = append(slices.DeleteFunc(d.Tasks, func(x Task) bool { return strings.EqualFold(x.Name, t.Name) }), t)
		return nil
	})
}

func runTask(name string) {
	d, _ := load()
	for _, t := range d.Tasks {
		if t.Name != name {
			continue
		}
		var err error
		if t.Distro == "" {
			_, err = run("cmd.exe", "/c", t.Command)
		} else {
			_, err = runIn(t.Command+"\n", "wsl.exe", "-d", t.Distro, "--", "bash", "-l", "-s")
		}
		if err != nil {
			os.Exit(1)
		}
	}
}

func listTasks(_ *http.Request) (any, error) {
	d, err := load()
	if err != nil {
		return nil, err
	}
	script := `ConvertTo-Json -InputObject @(Get-ScheduledTask -TaskPath '\guaiva\' -ErrorAction SilentlyContinue | ForEach-Object { $i = $_ | Get-ScheduledTaskInfo; @{name=$_.TaskName; state="$($_.State)"; last="$($i.LastRunTime)"; next="$($i.NextRunTime)"; result=$i.LastTaskResult} })`
	out, err := run("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	if err != nil {
		return nil, err
	}
	var status []map[string]any
	if err = json.Unmarshal([]byte(out), &status); err != nil {
		return nil, err
	}
	rows := []map[string]any{}
	for _, t := range d.Tasks {
		row := map[string]any{"name": t.Name, "cron": t.Cron, "distro": t.Distro, "command": t.Command, "admin": t.Admin, "state": "Hilang"}
		for _, s := range status {
			if s["name"] == t.Name {
				for k, v := range s {
					row[k] = v
				}
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func taskAction(r *http.Request) (any, error) {
	in, err := decode[struct{ Name, Action string }](r)
	if err != nil {
		return nil, err
	}
	if !taskName.MatchString(in.Name) {
		return nil, errors.New("nama tidak valid")
	}
	tn := `guaiva\` + in.Name
	args, ok := map[string][]string{
		"run":     {"/run", "/tn", tn},
		"enable":  {"/change", "/tn", tn, "/enable"},
		"disable": {"/change", "/tn", tn, "/disable"},
		"delete":  {"/delete", "/tn", tn, "/f"},
	}[in.Action]
	if !ok {
		return nil, errors.New("aksi tidak dikenal")
	}
	return true, update(func(d *Data) error {
		if _, err := run("schtasks.exe", args...); err != nil {
			return err
		}
		if in.Action == "delete" {
			d.Tasks = slices.DeleteFunc(d.Tasks, func(x Task) bool { return x.Name == in.Name })
		}
		return nil
	})
}
