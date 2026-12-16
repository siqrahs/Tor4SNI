#!/system/bin/sh
MODPATH="/data/adb/modules/Tor4SNI"
LOG_FILE="$MODPATH/work/unkillable.log"

log_msg() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $*" >> "$LOG_FILE"
}

log_msg "make-unkillable.sh started"

sleep 5

PIDS="$(ss -ltnp 2>/dev/null | grep -E '127\.0\.0\.1:13337|127\.0\.0\.3:(53|80|443)' | grep -oP 'pid=\K[0-9]+' | sort -u)"

for pid in $PIDS; do
    [ -d "/proc/$pid" ] || continue
    if renice -n -20 -p "$pid" 2>/dev/null; then
        log_msg "Set nice -20 for PID $pid"
    else
        log_msg "Failed to set nice for PID $pid"
    fi
    if [ -w "/proc/$pid/oom_score_adj" ]; then
        echo -1000 > "/proc/$pid/oom_score_adj" 2>/dev/null && log_msg "Set oom_score_adj=-1000 for PID $pid" || log_msg "Failed to set oom_score_adj for PID $pid"
    else
        log_msg "Cannot write oom_score_adj for PID $pid"
    fi
done

log_msg "make-unkillable.sh completed"
