#!/system/bin/sh
MODPATH="/data/adb/modules/Tor4SNI"
LOG_FILE="$MODPATH/work/uninstall.log"

log_msg() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $*" | tee -a "$LOG_FILE"
}

log_msg "Uninstall/stop script started"

sleep 2

PIDS="$({
    ss -ltnp 2>/dev/null | grep -E '127\.0\.0\.1:13337|127\.0\.0\.3:(53|80|443)' | grep -oP 'pid=\K[0-9]+'
    pgrep -f "$MODPATH"
} | sort -u)"

for pid in $PIDS; do
    [ -d "/proc/$pid" ] || continue
    log_msg "Stopping PID $pid"
    renice -n 0 -p "$pid" 2>/dev/null
    [ -w "/proc/$pid/oom_score_adj" ] && echo 0 > "/proc/$pid/oom_score_adj" 2>/dev/null
    kill -9 "$pid" 2>/dev/null && log_msg "Killed PID $pid" || log_msg "Failed to kill PID $pid"
done

log_msg "Uninstall/stop completed"
