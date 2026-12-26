package main

import (
	"encoding/csv"
	"errors"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Port struct {
	Source  string `json:"source"`
	Port    int    `json:"port"`
	PID     int    `json:"pid"`
	Process string `json:"process"`
}

var ssUser = regexp.MustCompile(`users:\(\("([^"]+)",pid=(\d+)`)

func portOf(addr string) int {
	n, _ := strconv.Atoi(addr[strings.LastIndex(addr, ":")+1:])
	return n
}

func ports() ([]Port, error) {
	out, err := run("netstat.exe", "-ano", "-p", "tcp")
	if err != nil {
		return nil, err
	}
	names := map[int]string{}
	if t, e := run("tasklist.exe", "/fo", "csv", "/nh"); e == nil {
		rows, _ := csv.NewReader(strings.NewReader(t)).ReadAll()
		for _, r := range rows {
			if len(r) > 1 {
				id, _ := strconv.Atoi(r[1])
				names[id] = r[0]
			}
		}
	}
	list, seen := []Port{}, map[string]bool{}
	add := func(p Port) {
		k := p.Source + ":" + strconv.Itoa(p.Port)
		if p.Port > 0 && !seen[k] {
			seen[k] = true
			list = append(list, p)
		}
	}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) == 5 && (f[2] == "0.0.0.0:0" || f[2] == "[::]:0") {
			id, _ := strconv.Atoi(f[4])
			add(Port{"Windows", portOf(f[1]), id, names[id]})
		}
	}
	ds, err := distros()
	if err != nil {
		return nil, err
	}
	for _, d := range ds {
		if d.State != "Running" {
			continue
		}
		s, e := run("wsl.exe", "-d", d.Name, "-u", "root", "--", "ss", "-tlnpH")
		if e != nil {
			continue
		}
		for _, line := range strings.Split(s, "\n") {
			f := strings.Fields(line)
			if len(f) < 5 {
				continue
			}
			p := Port{Source: d.Name, Port: portOf(f[3])}
			if m := ssUser.FindStringSubmatch(line); m != nil {
				p.Process = m[1]
				p.PID, _ = strconv.Atoi(m[2])
			}
			add(p)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Port < list[j].Port })
	return list, nil
}

func listPorts(_ *http.Request) (any, error) { return ports() }

func killPort(r *http.Request) (any, error) {
	in, err := decode[Port](r)
	if err != nil {
		return nil, err
	}
	list, err := ports()
	if err != nil {
		return nil, err
	}
	for _, p := range list {
		if p.Source != in.Source || p.Port != in.Port || p.PID != in.PID {
			continue
		}
		if p.Source == "Windows" {
			if p.PID <= 4 || p.Process == "svchost.exe" {
				return nil, errors.New("proses sistem tidak boleh dimatikan")
			}
			_, err = run("taskkill.exe", "/PID", strconv.Itoa(p.PID), "/F")
		} else if p.PID > 1 {
			_, err = run("wsl.exe", "-d", p.Source, "-u", "root", "--", "kill", "-9", strconv.Itoa(p.PID))
		} else {
			return nil, errors.New("PID tidak tersedia")
		}
		return true, err
	}
	return nil, errors.New("port sudah berubah, muat ulang")
}
