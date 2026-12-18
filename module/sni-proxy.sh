#!/system/bin/sh
MODPATH="/data/adb/modules/Tor4SNI"
LOG_FILE="$MODPATH/work/sni-watchdog.log"

DNS_SERVER=$(cat "$MODPATH/config/dns-server.txt" 2>/dev/null || echo "45.90.28.0")
SOCKS_PORT=$(awk '/SocksPort/ {print $2}' "$MODPATH/config/proxy-port.txt" 2>/dev/null || echo "13337")
SNI_ENABLED=$(cat "$MODPATH/config/sni-enabled.txt" 2>/dev/null || echo "1")

log_msg() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $*" | tee -a "$LOG_FILE"
}

get_sni_pid() {
    ss -ltnp 2>/dev/null | grep '127.0.0.3:(53|80|443)' | sed 's/.*pid=\([0-9][0-9]*\).*/\1/' | head -1
}

log_msg "SNI proxy watchdog started (SNI_ENABLED=$SNI_ENABLED)"

if [ "$SNI_ENABLED" != "1" ]; then
    log_msg "SNI proxy disabled via config"
    exit 0
fi

while true; do
    PID=$(get_sni_pid)
    if [ -z "$PID" ] || [ ! -d "/proc/$PID" ]; then
        log_msg "SNI proxy not running, starting..."
        "$MODPATH/make-unkillable.sh" &
        cd "$MODPATH"
        export LD_LIBRARY_PATH="${MODPATH}/work:${LD_LIBRARY_PATH:-}"
        "$MODPATH/work/sniproxy" \
            --dns-address=127.0.0.3 \
            --dns-port=53 \
            --http-address=127.0.0.3 \
            --tls-address=127.0.0.3 \
            --dns-redirect-ipv4-to="${DNS_SERVER}" \
            --forward-proxy="socks5://127.0.0.1:${SOCKS_PORT}" \
            >> "$LOG_FILE" 2>&1 &
        SNI_PID=$!
        log_msg "SNI proxy started with PID $SNI_PID"
        sleep 3
    else
        if ! kill -0 "$PID" 2>/dev/null; then
            log_msg "SNI proxy PID $PID died, will restart"
        fi
    fi
    sleep 10
done
