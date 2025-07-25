#!/system/bin/sh
MODPATH="/data/adb/modules/Tor4SNI"
cd $MODPATH
if ss -ltnp 2>/dev/null | grep -qE '127.0.0.1:13337'; then
    . "$MODPATH/uninstall.sh"
    echo "- Service stopped"
else
    . "$MODPATH/service.sh"
    echo "- Service started"
fi