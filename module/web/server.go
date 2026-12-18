package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const modPath = "/data/adb/modules/Tor4SNI"

type statusResp struct {
	Tor  procStatus `json:"tor"`
	SNI  procStatus `json:"sni"`
	Web  bool       `json:"web"`
	Addr string     `json:"addr"`
}

type procStatus struct {
	Running bool   `json:"running"`
	Port    string `json:"port,omitempty"`
	DNS     string `json:"dns,omitempty"`
	Enabled string `json:"enabled,omitempty"`
}

type configReq struct {
	SocksPort  string `json:"socks_port"`
	DNSServer  string `json:"dns_server"`
	SNIEnabled string `json:"sni_enabled"`
}

type configResp struct {
	SocksPort  string `json:"socks_port"`
	DNSServer  string `json:"dns_server"`
	SNIEnabled string `json:"sni_enabled"`
}

var (
	mu       sync.Mutex
	logBuf   []string
	logMu    sync.Mutex
)

func main() {
	addr := os.Getenv("TOR4SNI_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	staticDir := os.Getenv("TOR4SNI_STATIC")
	if staticDir == "" {
		// Default: look for ./static relative to binary
		staticDir = filepath.Join(filepath.Dir(os.Args[0]), "static")
		if _, err := os.Stat(staticDir); err != nil {
			staticDir = "module/web/static"
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/status", handleStatus)
	mux.HandleFunc("/api/start", withMethod(handleAction("start"), http.MethodPost))
	mux.HandleFunc("/api/stop", withMethod(handleAction("stop"), http.MethodPost))
	mux.HandleFunc("/api/restart", withMethod(handleAction("restart"), http.MethodPost))
	mux.HandleFunc("/api/config", withMethods(handleConfig, http.MethodGet, http.MethodPost))
	mux.HandleFunc("/api/log", handleLogSSE)

	// Serve static UI
	fs := http.FileServer(http.Dir(staticDir))
	mux.Handle("/", fs)

	log.Printf("Tor4SNI web UI listening on %s (static: %s)", addr, staticDir)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func withMethod(h http.HandlerFunc, method string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h(w, r)
	}
}

func withMethods(h http.HandlerFunc, methods ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok := false
		for _, m := range methods {
			if r.Method == m { ok = true; break }
		}
		if !ok {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h(w, r)
	}
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	_, torPort := checkPort("127.0.0.1:13337")
	_, sniPort := checkPortMulti([]string{"127.0.0.3:53", "127.0.0.3:80", "127.0.0.3:443"})

	torDNS, sniDNS, sniEnabled := readConfig()

	resp := statusResp{
		Tor: procStatus{
			Running: torPort != "",
			Port:    torPort,
		},
		SNI: procStatus{
			Running: sniPort != "",
			DNS:     sniDNS,
			Enabled: sniEnabled,
		},
		Web:  true,
		Addr: r.Host,
	}
	writeJSON(w, resp)
}

func handleAction(action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var cmd *exec.Cmd
		switch action {
		case "start":
			cmd = exec.Command("sh", filepath.Join(modPath, "service.sh"))
		case "stop":
			cmd = exec.Command("sh", filepath.Join(modPath, "uninstall.sh"))
		case "restart":
			// stop then start
			if out, err := exec.Command("sh", filepath.Join(modPath, "uninstall.sh")).CombinedOutput(); err != nil {
				log.Printf("stop during restart: %v %s", err, string(out))
			}
			time.Sleep(1 * time.Second)
			cmd = exec.Command("sh", filepath.Join(modPath, "service.sh"))
		}

		out, err := cmd.CombinedOutput()
		if err != nil {
			log.Printf("action %s failed: %v\n%s", action, err, string(out))
			writeJSON(w, map[string]interface{}{"ok": false, "error": string(out)})
			return
		}
		log.Printf("action %s ok: %s", action, strings.TrimSpace(string(out)))
		writeJSON(w, map[string]interface{}{"ok": true, "output": string(out)})
	}
}

func handleConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		socks, dns, sni := readConfig()
		writeJSON(w, configResp{SocksPort: socks, DNSServer: dns, SNIEnabled: sni})
		return
	}

	var req configReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if req.SocksPort != "" {
		writeFile(filepath.Join(modPath, "config", "proxy-port.txt"), "SocksPort "+req.SocksPort+"\n")
	}
	if req.DNSServer != "" {
		writeFile(filepath.Join(modPath, "config", "dns-server.txt"), req.DNSServer+"\n")
	}
	if req.SNIEnabled != "" {
		writeFile(filepath.Join(modPath, "config", "sni-enabled.txt"), req.SNIEnabled+"\n")
	}

	writeJSON(w, map[string]interface{}{"ok": true})
}

func handleLogSSE(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()

	// Start tail on the three log files
	logFiles := []string{
		filepath.Join(modPath, "work", "service.log"),
		filepath.Join(modPath, "work", "tor-watchdog.log"),
		filepath.Join(modPath, "work", "sni-watchdog.log"),
	}

	cmd := exec.CommandContext(ctx, "sh", "-c", fmt.Sprintf("tail -n 50 -f %s", strings.Join(logFiles, " ")))
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := cmd.Start(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer cmd.Process.Kill()

	buf := make([]byte, 4096)
	for {
		n, err := stdout.Read(buf)
		if n > 0 {
			chunk := buf[:n]
			// Split into lines
			lines := strings.Split(string(chunk), "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if line == "" { continue }
				fmt.Fprintf(w, "data: %s\n\n", line)
			}
			flusher.Flush()
		}
		if err != nil {
			if err == io.EOF || ctx.Err() != nil {
				return
			}
			log.Printf("log read error: %v", err)
			return
		}
	}
}

func checkPort(target string) (bool, string) {
	// Use ss if available
	out, err := exec.Command("ss", "-ltnp").Output()
	if err != nil {
		return false, ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, target) {
			// extract pid
			parts := strings.Fields(line)
			for _, p := range parts {
				if strings.HasPrefix(p, "pid=") {
					return true, p
				}
			}
			return true, ""
		}
	}
	return false, ""
}

func checkPortMulti(targets []string) (bool, string) {
	out, err := exec.Command("ss", "-ltnp").Output()
	if err != nil {
		return false, ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		for _, t := range targets {
			if strings.Contains(line, t) {
				parts := strings.Fields(line)
				for _, p := range parts {
					if strings.HasPrefix(p, "pid=") {
						return true, p
					}
				}
				return true, ""
			}
		}
	}
	return false, ""
}

func readConfig() (socks, dns, sni string) {
	socks = readFirstLine(filepath.Join(modPath, "config", "proxy-port.txt"))
	// Extract port number from "SocksPort 13337"
	if parts := strings.Fields(socks); len(parts) == 2 {
		socks = parts[1]
	}
	dns = readFirstLine(filepath.Join(modPath, "config", "dns-server.txt"))
	sni = readFirstLine(filepath.Join(modPath, "config", "sni-enabled.txt"))
	return
}

func readFirstLine(path string) string {
	data, err := os.ReadFile(path)
	if err != nil { return "" }
	lines := strings.SplitN(strings.TrimSpace(string(data)), "\n", 2)
	return strings.TrimSpace(lines[0])
}

func writeFile(path, content string) {
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		log.Printf("write %s: %v", path, err)
	}
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
