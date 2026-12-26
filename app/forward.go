package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func netshArgs(verb string, port int, extra ...string) []string {
	return append([]string{"interface", "portproxy", verb, "v4tov4", "listenaddress=0.0.0.0", "listenport=" + strconv.Itoa(port)}, extra...)
}

func apply(f Forward) error {
	if err := checkDistro(f.Distro); err != nil {
		return err
	}
	out, err := run("wsl.exe", "-d", f.Distro, "--", "hostname", "-I")
	if err != nil {
		return err
	}
	ip := strings.Fields(out)
	if len(ip) == 0 {
		return errors.New("IP WSL tidak ditemukan")
	}
	unapply(f.Listen)
	if _, err = run("netsh.exe", netshArgs("add", f.Listen, "connectaddress="+ip[0], "connectport="+strconv.Itoa(f.Target))...); err != nil {
		return err
	}
	_, err = run("netsh.exe", "advfirewall", "firewall", "add", "rule", fmt.Sprintf("name=guaiva-%d", f.Listen), "dir=in", "action=allow", "protocol=TCP", "profile=private,domain", "localport="+strconv.Itoa(f.Listen))
	return err
}

func unapply(port int) {
	run("netsh.exe", netshArgs("delete", port)...)
	run("netsh.exe", "advfirewall", "firewall", "delete", "rule", fmt.Sprintf("name=guaiva-%d", port))
}

func applyStartup() {
	time.Sleep(5 * time.Second)
	d, _ := load()
	for _, f := range d.Forwards {
		if f.Startup {
			apply(f)
		}
	}
}

func listForwards(_ *http.Request) (any, error) {
	d, err := load()
	return d.Forwards, err
}

func addForward(r *http.Request) (any, error) {
	f, err := decode[Forward](r)
	if err != nil {
		return nil, err
	}
	if f.Listen < 1 || f.Listen > 65535 || f.Target < 1 || f.Target > 65535 {
		return nil, errors.New("port harus 1-65535")
	}
	return true, update(func(d *Data) error {
		list, err := ports()
		if err != nil {
			return err
		}
		used := map[int]string{}
		for _, p := range list {
			if p.Source == "Windows" {
				used[p.Port] = p.Process
			}
		}
		for _, x := range d.Forwards {
			used[x.Listen] = "aturan guaiva"
		}
		if owner, ok := used[f.Listen]; ok {
			free := f.Listen
			for ok && free < 65535 {
				free++
				_, ok = used[free]
			}
			return fmt.Errorf("port %d dipakai %s, coba %d", f.Listen, owner, free)
		}
		if err := apply(f); err != nil {
			unapply(f.Listen)
			return err
		}
		d.Forwards = append(d.Forwards, f)
		return nil
	})
}

func removeForward(r *http.Request) (any, error) {
	in, err := decode[Forward](r)
	if err != nil {
		return nil, err
	}
	return true, update(func(d *Data) error {
		for i, f := range d.Forwards {
			if f.Listen == in.Listen {
				unapply(f.Listen)
				d.Forwards = append(d.Forwards[:i], d.Forwards[i+1:]...)
				return nil
			}
		}
		return errors.New("aturan tidak ditemukan")
	})
}
