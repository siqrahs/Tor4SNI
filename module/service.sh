#!/system/bin/sh
MODPATH="/data/adb/modules/Tor4SNI"
LOG_FILE="$MODPATH/work/service.log"

log_msg() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $*" | tee -a "$LOG_FILE"
}

log_msg "Starting Tor4SNI service"

# Ensure work directory exists
mkdir -p "$MODPATH/work"

# Start Tor watchdog in background
nohup sh "$MODPATH/tor-project.sh" >> "$LOG_FILE" 2>&1 &
TOR_WATCHDOG_PID=$!
log_msg "Tor watchdog started (PID: $TOR_WATCHDOG_PID)"

# Start SNI proxy watchdog (runs in foreground, but we background it)
sh "$MODPATH/sni-proxy.sh" >> "$LOG_FILE" 2>&1 &
SNI_WATCHDOG_PID=$!
log_msg "SNI proxy watchdog started (PID: $SNI_WATCHDOG_PID)"

# Start web server watchdog (serves Web UI on 127.0.0.1:8080)
nohup sh "$MODPATH/web-server.sh" >> "$LOG_FILE" 2>&1 &
WEB_WATCHDOG_PID=$!
log_msg "Web server watchdog started (PID: $WEB_WATCHDOG_PID)"

log_msg "Tor4SNI service started successfully"
