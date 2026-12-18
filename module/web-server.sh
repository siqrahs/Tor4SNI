#!/system/bin/sh
MODPATH="/data/adb/modules/Tor4SNI"
LOG_FILE="$MODPATH/work/web-server.log"

log_msg() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $*" | tee -a "$LOG_FILE"
}

log_msg "Web server watchdog started"

# Detect architecture
ARCH=$(uname -m)
case "$ARCH" in
    aarch64) BINARY="webserver" ;;
    armv7l|armv8) BINARY="webserver" ;;
    arm*) BINARY="webserver" ;;
    i686) BINARY="webserver" ;;
    x86_64) BINARY="webserver" ;;
    *) log_msg "Unsupported architecture: $ARCH"; exit 1 ;;
esac

WEB_BIN="$MODPATH/work/$BINARY"

if [ ! -x "$WEB_BIN" ]; then
    log_msg "Web server binary not found at $WEB_BIN"
    exit 1
fi

export TOR4SNI_ADDR="127.0.0.1:8080"
export TOR4SNI_STATIC="$MODPATH/web/static"

log_msg "Starting web server on 127.0.0.1:8080"
exec "$WEB_BIN" >> "$LOG_FILE" 2>&1
