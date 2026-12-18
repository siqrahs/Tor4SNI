MODPATH="/data/adb/modules/Tor4SNI"
MODUPDATEPATH="/data/adb/modules_update/Tor4SNI"
ui_print "- Mounting /data"
mount -o remount,rw /data
binary_by_architecture() {
  ABI=$(grep_get_prop ro.product.cpu.abi)
  case "$ABI" in
    arm64-v8a)    FOLDERARCH="aarch64" ;;
    x86_64)       FOLDERARCH="x86_64" ;;
    armeabi-v7a)  FOLDERARCH="arm" ;;
    x86)          FOLDERARCH="i686" ;;
    *)            abort "! Unsupported Architecture: $ABI" ;;
  esac
  ui_print "- Device Architecture: $ABI"
}
SCRIPT_DIRS="$MODPATH $MODUPDATEPATH"
for DIR in $SCRIPT_DIRS; do
  for FILE in "$DIR"/*.sh; do
    [ -f "$FILE" ] && sed -i 's/\r$//' "$FILE"
  done
done
if [ -f "$MODPATH/uninstall.sh" ]; then
    "$MODPATH/uninstall.sh"
fi
check_requirements
binary_by_architecture
mkdir -p "$MODPATH"
mkdir -p "$MODPATH/config"
mkdir -p "$MODPATH/work"

# Create default config files if missing
[ -f "$MODPATH/config/proxy-port.txt" ] || echo "SocksPort 13337" > "$MODPATH/config/proxy-port.txt"
[ -f "$MODPATH/config/dns-server.txt" ] || echo "45.90.28.0" > "$MODPATH/config/dns-server.txt"
[ -f "$MODPATH/config/sni-enabled.txt" ] || echo "1" > "$MODPATH/config/sni-enabled.txt"
[ -f "$MODPATH/config/bridges.txt" ] || touch "$MODPATH/config/bridges.txt"
[ -f "$MODPATH/config/circuit-interval.txt" ] || echo "300" > "$MODPATH/config/circuit-interval.txt"
[ -f "$MODPATH/config/circuit-enabled.txt" ] || echo "0" > "$MODPATH/config/circuit-enabled.txt"

# Create symlinks for shared libraries Tor needs (libz.so.1, liblzma.so.5)
[ -f "$MODPATH/work/libz.so.1.4" ] && [ ! -e "$MODPATH/work/libz.so.1" ] && ln -sf libz.so.1.4 "$MODPATH/work/libz.so.1" 2>/dev/null || true
[ -f "$MODPATH/work/liblzma.so.5.8.5" ] && [ ! -e "$MODPATH/work/liblzma.so.5" ] && ln -sf liblzma.so.5.8.5 "$MODPATH/work/liblzma.so.5" 2>/dev/null || true

# Copy libandroid-execinfo.so needed by Tor (not included in Termux Tor package)
[ -f "/data/data/com.androidharness.app/files/linux/lib/libandroid-execinfo.so" ] && [ ! -e "$MODPATH/work/libandroid-execinfo.so" ] && cp "/data/data/com.androidharness.app/files/linux/lib/libandroid-execinfo.so" "$MODPATH/work/libandroid-execinfo.so" 2>/dev/null || true

if [ -d "$MODUPDATEPATH" ]; then
  ui_print "- Updating module"
  mkdir -p "$MODUPDATEPATH/config"
  [ -d "$MODPATH/config" ] && cp -rf "$MODPATH/config" "$MODUPDATEPATH/"
  mv -f "$MODUPDATEPATH/arch/$FOLDERARCH/"* "$MODUPDATEPATH/work/"
  rm -rf "$MODUPDATEPATH/arch"
  set_perm_recursive "$MODUPDATEPATH" 0 2000 0755 0755
else
  mv -f "$MODPATH/arch/$FOLDERARCH/"* "$MODPATH/work/"
  rm -rf "$MODPATH/arch"
  set_perm_recursive "$MODPATH" 0 2000 0755 0755
fi
ui_print "* sevcator.t.me ! sevcator.github.io *"
ui_print "* サポートありがとうございます!!"
if [ -d "$MODUPDATEPATH" ]; then
  ui_print "- Please reboot the device to continue use module"
fi
