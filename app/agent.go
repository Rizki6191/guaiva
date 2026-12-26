package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
)

type handler func(r *http.Request) (any, error)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func wrap(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
		v, err := h(r)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, v)
	}
}

func decode[T any](r *http.Request) (v T, err error) {
	err = json.NewDecoder(r.Body).Decode(&v)
	return
}

func setProxy(r *http.Request) (any, error) {
	in, err := decode[struct{ Distro, URL string }](r)
	if err != nil {
		return nil, err
	}
	if err = checkDistro(in.Distro); err != nil {
		return nil, err
	}
	script := "rm -f /etc/profile.d/guaiva-proxy.sh"
	stdin := ""
	if in.URL != "" {
		u, e := url.Parse(in.URL)
		if e != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || strings.ContainsAny(in.URL, "'\n\r ") {
			return nil, errors.New("URL proxy tidak valid")
		}
		script = "cat > /etc/profile.d/guaiva-proxy.sh"
		for _, k := range []string{"http_proxy", "https_proxy", "HTTP_PROXY", "HTTPS_PROXY"} {
			stdin += "export " + k + "='" + in.URL + "'\n"
		}
	}
	_, err = runIn(stdin, "wsl.exe", "-d", in.Distro, "-u", "root", "--", "sh", "-c", script)
	return true, err
}

func runAgent() {
	token := loadEnvToken()
	if token == "" {
		os.Exit(1)
	}
	m := http.NewServeMux()
	routes := map[string]handler{
		"GET /api/distros":        listDistros,
		"GET /api/recents":        listRecents,
		"POST /api/open":          openApp,
		"GET /api/ports":          listPorts,
		"POST /api/ports/kill":    killPort,
		"GET /api/forwards":       listForwards,
		"POST /api/forwards":      addForward,
		"DELETE /api/forwards":    removeForward,
		"GET /api/tasks":          listTasks,
		"POST /api/tasks":         saveTask,
		"POST /api/tasks/action":  taskAction,
		"POST /api/proxy":         setProxy,
	}
	for p, h := range routes {
		m.HandleFunc(p, wrap(h))
	}
	go applyStartup()
	serve("127.0.0.1:7788", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Token") != token {
			http.Error(w, "forbidden", 403)
			return
		}
		m.ServeHTTP(w, r)
	}))
}
