#!/system/bin/sh
MODPATH="/data/adb/modules/Tor4SNI"
nohup sh "$MODPATH/tor-project.sh" > /dev/null 2>&1 &
. "$MODPATH/sni-proxy.sh"
