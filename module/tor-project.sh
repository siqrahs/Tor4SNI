#!/system/bin/sh
MODPATH="/data/adb/modules/Tor4SNI"
while true; do
  PID=$(ss -ltnp 2>/dev/null | grep -E '127.0.0.3:13337' | grep -oP 'pid=\K[0-9]+')
  if [ -z "$PID" ]; then
    "$MODPATH/make-unkillable.sh" &
    cd $MODPATH
    "$MODPATH/work/tor" -f config/torrc.txt
  fi
  sleep 5
done