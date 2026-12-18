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
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"time"
)

const modPath = "/data/adb/modules/Tor4SNI"

type statusResp struct {
	Tor   procStatus `json:"tor"`
	SNI   procStatus `json:"sni"`
	Web   bool       `json:"web"`
	Addr  string     `json:"addr"`
	Circuit circuitStatus `json:"circuit"`
}

type procStatus struct {
	Running bool   `json:"running"`
	Port    string `json:"port,omitempty"`
	DNS     string `json:"dns,omitempty"`
	Enabled string `json:"enabled,omitempty"`
}

type circuitStatus struct {
	Enabled  string `json:"enabled"`
	Interval string `json:"interval"` // seconds
}

type configReq struct {
	SocksPort  string `json:"socks_port"`
	DNSServer  string `json:"dns_server"`
	SNIEnabled string `json:"sni_enabled"`
	CircuitEnabled string `json:"circuit_enabled"`
	CircuitInterval string `json:"circuit_interval"`
}

type circuitReq struct {
	Enabled  string `json:"enabled"`
	Interval string `json:"interval"`
}

type configResp struct {
	SocksPort  string `json:"socks_port"`
	DNSServer  string `json:"dns_server"`
	SNIEnabled string `json:"sni_enabled"`
	CircuitEnabled string `json:"circuit_enabled"`
	CircuitInterval string `json:"circuit_interval"`
}

var (
	mu       sync.Mutex
	logMu    sync.Mutex
	rotatorStop chan struct{}
	rotatorRunning bool
	rotatorMu sync.Mutex
)

func main() {
	addr := os.Getenv("TOR4SNI_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	staticDir := os.Getenv("TOR4SNI_STATIC")
	if staticDir == "" {
		staticDir = filepath.Join(filepath.Dir(os.Args[0]), "static")
		if _, err := os.Stat(staticDir); err != nil {
			staticDir = "module/web/static"
		}
	}

	// Start background circuit rotator
	rotatorStop = make(chan struct{})
	go circuitRotator(rotatorStop)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/status", handleStatus)
	mux.HandleFunc("/api/start", withMethod(handleAction("start"), http.MethodPost))
	mux.HandleFunc("/api/stop", withMethod(handleAction("stop"), http.MethodPost))
	mux.HandleFunc("/api/restart", withMethod(handleAction("restart"), http.MethodPost))
	mux.HandleFunc("/api/config", withMethods(handleConfig, http.MethodGet, http.MethodPost))
	mux.HandleFunc("/api/circuit", withMethods(handleCircuit, http.MethodGet, http.MethodPost))
	mux.HandleFunc("/api/circuit/newnym", withMethod(handleNewNym, http.MethodPost))
	mux.HandleFunc("/api/log", handleLogSSE)

	// Serve static UI
	fs := http.FileServer(http.Dir(staticDir))
	mux.Handle("/", fs)

	log.Printf("Tor4SNI web UI listening on %s (static: %s)", addr, staticDir)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func circuitRotator(stop chan struct{}) {
	rotatorMu.Lock()
	rotatorRunning = true
	rotatorMu.Unlock()
	defer func() {
		rotatorMu.Lock()
		rotatorRunning = false
		rotatorMu.Unlock()
	}()

	for {
		enabled, interval := readCircuitConfig()
		if enabled == "1" && interval != "" {
			sec, err := strconv.Atoi(interval)
			if err == nil && sec > 0 {
				select {
				case <-stop:
					return
				case <-time.After(time.Duration(sec) * time.Second):
					// Trigger rotation
					sendNewNym()
				}
				continue
			}
		}
		// Check every 5 seconds if config changed
		select {
		case <-stop:
			return
		case <-time.After(5 * time.Second):
		}
	}
}

func sendNewNym() {
	log.Printf("[circuit] Automatic circuit rotation triggered")
	// Send HUP to tor watchdog process which forwards to tor
	pidData, err := os.ReadFile(filepath.Join(modPath, "work", "tor.pid"))
	if err != nil {
		// Fallback: find tor pid via ss
		out, err := exec.Command("ss", "-ltnp").Output()
		if err != nil {
			log.Printf("[circuit] cannot get tor pid: %v", err)
			return
		}
		for _, line := range strings.Split(string(out), "\n") {
			if strings.Contains(line, "127.0.0.1:13337") {
				parts := strings.Fields(line)
				for _, p := range parts {
					if strings.HasPrefix(p, "pid=") {
						pidStr := strings.TrimPrefix(p, "pid=")
						if pid, err := strconv.Atoi(pidStr); err == nil {
							proc, err := os.FindProcess(pid)
							if err == nil {
								proc.Signal(syscallSignalHUP())
							}
						}
					}
				}
			}
			return
		}
		pidStr := strings.TrimSpace(string(pidData))
		if pidStr == "" {
			log.Printf("[circuit] tor.pid empty, cannot rotate")
			return
		}
		pid, err := strconv.Atoi(pidStr)
		if err != nil {
			log.Printf("[circuit] invalid tor.pid: %s", pidStr)
			return
		}
		proc, err := os.FindProcess(pid)
	if err != nil {
		log.Printf("[circuit] find process %d: %v", pid, err)
		return
	}
	proc.Signal(signal.Signal(1)) // SIGHUP
	log.Printf("[circuit] sent HUP to tor PID %d", pid)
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
	circuitEnabled, circuitInterval := readCircuitConfig()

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
		Circuit: circuitStatus{
			Enabled:  circuitEnabled,
			Interval: circuitInterval,
		},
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
		circEnabled, circInterval := readCircuitConfig()
		writeJSON(w, configResp{
			SocksPort:      socks,
			DNSServer:      dns,
			SNIEnabled:     sni,
			CircuitEnabled: circEnabled,
			CircuitInterval: circInterval,
		})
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
	if req.CircuitEnabled != "" {
		writeFile(filepath.Join(modPath, "config", "circuit-enabled.txt"), req.CircuitEnabled+"\n")
	}
	if req.CircuitInterval != "" {
		writeFile(filepath.Join(modPath, "config", "circuit-interval.txt"), req.CircuitInterval+"\n")
	}

	writeJSON(w, map[string]interface{}{"ok": true})
}

func handleCircuit(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		enabled, interval := readCircuitConfig()
		writeJSON(w, circuitResp{Enabled: enabled, Interval: interval})
		return
	}

	var req circuitReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if req.Enabled != "" {
		writeFile(filepath.Join(modPath, "config", "circuit-enabled.txt"), req.Enabled+"\n")
	}
	if req.Interval != "" {
		writeFile(filepath.Join(modPath, "config", "circuit-interval.txt"), req.Interval+"\n")
	}

	writeJSON(w, map[string]interface{}{"ok": true})
}

type circuitResp struct {
	Enabled  string `json:"enabled"`
	Interval string `json:"interval"`
}

func handleNewNym(w http.ResponseWriter, r *http.Request) {
	sendNewNym()
	writeJSON(w, map[string]interface{}{"ok": true, "message": "NEWNYM signal sent"})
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
	out, err := exec.Command("ss", "-ltnp").Output()
	if err != nil {
		return false, ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, target) {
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
	if parts := strings.Fields(socks); len(parts) == 2 {
		socks = parts[1]
	}
	dns = readFirstLine(filepath.Join(modPath, "config", "dns-server.txt"))
	sni = readFirstLine(filepath.Join(modPath, "config", "sni-enabled.txt"))
	return
}

func readCircuitConfig() (enabled, interval string) {
	enabled = readFirstLine(filepath.Join(modPath, "config", "circuit-enabled.txt"))
	interval = readFirstLine(filepath.Join(modPath, "config", "circuit-interval.txt"))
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
