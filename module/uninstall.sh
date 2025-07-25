#!/system/bin/sh
sleep 3
PIDS="$( { ss -ltnp | grep -E '127\.0\.0\.1:13337|127\.0\.0\.3:(53|80|443)' | grep -oP 'pid=\K[0-9]+'; pgrep -f '/data/adb/modules/Tor4SNI'; } | sort -u )"
for pid in $PIDS; do
  [ -d "/proc/$pid" ] || continue
  renice -n 0 -p "$pid" 2>/dev/null
  [ -w "/proc/$pid/oom_score_adj" ] && echo 0 > "/proc/$pid/oom_score_adj"
  kill -9 "$pid"
done