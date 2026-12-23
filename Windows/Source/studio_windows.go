package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// Optionally serve just the local MX.html on loopback while this window is open.
var studio *http.Server

func showStudio() error {
	const host = "127.0.0.1:38731"
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	page, e := os.ReadFile(filepath.Join(filepath.Dir(exe), "MX.html"))
	if e != nil {
		return fmt.Errorf("Keep MX.html beside MX Spaces. %w", e)
	}
	if studio == nil {
		listener, e := net.Listen("tcp4", host)
		if e != nil {
			return fmt.Errorf("Local port unavailable. Open MX.html directly in Chrome or Edge")
		}
		studio = &http.Server{ReadHeaderTimeout: 4 * time.Second, IdleTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Host != host || r.URL.Path != "/" || r.Method != "GET" {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Cache-Control", "no-store")
			w.Write(page)
		})}
		go studio.Serve(listener)
	}
	for _, browser := range []string{`Google\Chrome\Application\chrome.exe`, `Microsoft\Edge\Application\msedge.exe`} {
		for _, folder := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
			root := os.Getenv(folder)
			if !filepath.IsAbs(root) {
				continue
			}
			path := filepath.Join(root, browser)
			if _, err := os.Stat(path); err != nil {
				continue
			}
			cmd := exec.Command(path, "http://"+host+"/")
			if cmd.Start() == nil {
				cmd.Process.Release()
				return nil
			}
		}
	}
	return fmt.Errorf("Open http://%s/ in Chrome or Edge", host)
}
