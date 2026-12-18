#!/system/bin/sh
MODPATH="/data/adb/modules/Tor4SNI"
LOG_FILE="$MODPATH/work/tor-watchdog.log"
PID_FILE="$MODPATH/work/tor.pid"

log_msg() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $*" | tee -a "$LOG_FILE"
}

get_tor_pid() {
    ss -ltnp 2>/dev/null | grep '127.0.0.1:13337' | sed 's/.*pid=\([0-9][0-9]*\).*/\1/' | head -1
}

rotate_circuits() {
    TOR_PID=$(cat "$PID_FILE" 2>/dev/null || get_tor_pid)
    if [ -n "$TOR_PID" ] && [ -d "/proc/$TOR_PID" ]; then
        log_msg "Rotating Tor circuits (NEWNYM via SIGHUP) PID=$TOR_PID"
        kill -HUP "$TOR_PID" 2>/dev/null && log_msg "Circuit rotation signal sent" || log_msg "Failed to send rotation signal"
    else
        log_msg "Tor not running, cannot rotate circuits"
    fi
}

# Handle rotation request from web UI / API
trap 'rotate_circuits' HUP USR1

log_msg "Tor watchdog started"

while true; do
    PID=$(get_tor_pid)
    if [ -z "$PID" ] || [ ! -d "/proc/$PID" ]; then
        log_msg "Tor not running, starting..."
        "$MODPATH/make-unkillable.sh" &
        cd "$MODPATH"
        export LD_LIBRARY_PATH="${MODPATH}/work:${LD_LIBRARY_PATH:-}"
        "$MODPATH/work/tor" -f config/torrc.txt >> "$LOG_FILE" 2>&1 &
        TOR_PID=$!
        echo "$TOR_PID" > "$PID_FILE"
        log_msg "Tor started with PID $TOR_PID (saved to $PID_FILE)"
        sleep 3
    else
        echo "$PID" > "$PID_FILE"
        if ! kill -0 "$PID" 2>/dev/null; then
            log_msg "Tor PID $PID died, will restart"
            rm -f "$PID_FILE"
        fi
    fi
    sleep 10
done
