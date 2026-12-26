package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"time"
)

func main() {
	mode := ""
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	switch mode {
	case "agent":
		runAgent()
	case "run":
		if len(os.Args) > 2 {
			runTask(os.Args[2])
		}
	default:
		runUI()
	}
}

func serve(addr string, h http.Handler) {
	s := &http.Server{Addr: addr, Handler: h, ReadTimeout: 10 * time.Second, WriteTimeout: 90 * time.Second, IdleTimeout: time.Minute}
	log.Fatal(s.ListenAndServe())
}

func runUI() {
	target, _ := url.Parse("http://host.docker.internal:7788")
	token := os.Getenv("GUAIVA_TOKEN")
	proxy := &httputil.ReverseProxy{
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(target)
			p.Out.Header.Set("X-Token", token)
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			writeJSON(w, 502, map[string]string{"error": "Agent Windows belum berjalan. Jalankan start.ps1"})
		},
	}
	files := http.FileServer(http.Dir("web"))
	serve(":8088", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "localhost:8088" && r.Host != "127.0.0.1:8088" {
			http.Error(w, "forbidden", 403)
			return
		}
		if len(r.URL.Path) > 4 && r.URL.Path[:5] == "/api/" {
			if r.Header.Get("X-Guaiva") != "1" {
				http.Error(w, "forbidden", 403)
				return
			}
			proxy.ServeHTTP(w, r)
			return
		}
		files.ServeHTTP(w, r)
	}))
}
