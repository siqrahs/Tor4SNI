#!/system/bin/sh
MODPATH="/data/adb/modules/Tor4SNI"
LOG_FILE="$MODPATH/work/action.log"

log_msg() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $*" | tee -a "$LOG_FILE"
}

log_msg "Action script triggered"

# Check if Tor is running (SOCKS port)
TOR_RUNNING=$(ss -ltnp 2>/dev/null | grep -qE '127\.0\.0\.1:13337' && echo 1 || echo 0)

if [ "$TOR_RUNNING" = "1" ]; then
    log_msg "Service running, stopping..."
    . "$MODPATH/uninstall.sh"
    log_msg "Service stopped"
    echo "- Service stopped"
else
    log_msg "Service not running, starting..."
    . "$MODPATH/service.sh"
    log_msg "Service started"
    echo "- Service started"
fi
