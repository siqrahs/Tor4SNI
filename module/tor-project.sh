#!/system/bin/sh
MODPATH="/data/adb/modules/Tor4SNI"
LOG_FILE="$MODPATH/work/tor-watchdog.log"

log_msg() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $*" | tee -a "$LOG_FILE"
}

get_tor_pid() {
    ss -ltnp 2>/dev/null | grep '127.0.0.1:13337' | sed 's/.*pid=\([0-9][0-9]*\).*/\1/' | head -1
}

log_msg "Tor watchdog started"

while true; do
    PID=$(get_tor_pid)
    if [ -z "$PID" ] || [ ! -d "/proc/$PID" ]; then
        log_msg "Tor not running, starting..."
        "$MODPATH/make-unkillable.sh" &
        cd "$MODPATH"
        export LD_LIBRARY_PATH="${MODPATH}/work:${LD_LIBRARY_PATH:-}"
        # Start Tor in background, redirect output to log
        "$MODPATH/work/tor" -f config/torrc.txt >> "$LOG_FILE" 2>&1 &
        TOR_PID=$!
        log_msg "Tor started with PID $TOR_PID"
        # Give Tor time to bind
        sleep 3
    else
        # Verify process is still alive
        if ! kill -0 "$PID" 2>/dev/null; then
            log_msg "Tor PID $PID died, will restart"
        fi
    fi
    sleep 10
done
