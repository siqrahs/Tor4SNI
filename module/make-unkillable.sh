#!/system/bin/sh
sleep 9
PIDS="$(ss -ltnp | grep -E '127.0.0.1:13337|127.0.0.3:53' | grep -oP 'pid=\K[0-9]+')"
for pid in $PIDS; do
  [ -d "/proc/$pid" ] || continue
  renice -n -20 -p "$pid" 2>/dev/null
  [ -w "/proc/$pid/oom_score_adj" ] && echo -1000 > "/proc/$pid/oom_score_adj"
done
