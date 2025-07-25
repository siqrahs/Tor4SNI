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
SCRIPT_DIRS="$MODPATH $MODUPDATEPATH $MODPATH/config $MODUPDATEPATH/config"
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
echo "$WGET_CMD" > "$MODPATH/wgetpath"
if [ -d "$MODUPDATEPATH" ]; then
  ui_print "- Updating module"
  mkdir -p "$MODUPDATEPATH/config"
  cp -f "$MODPATH/config" "$MODUPDATEPATH/config"
  mv -f "$MODUPDATEPATH/arch/$FOLDERARCH" "$MODUPDATEPATH/work"
  rm -rf "$MODUPDATEPATH/arch"
  set_perm_recursive "$MODUPDATEPATH" 0 2000 0755 0755
else
  mv -f "$MODPATH/arch/$FOLDERARCH" "$MODPATH/work"
  rm -rf "$MODPATH/arch"
  set_perm_recursive "$MODPATH" 0 2000 0755 0755
fi
ui_print "* sevcator.t.me ! sevcator.github.io *"
ui_print "* サポートありがとうございます!!"
if [ -d "$MODUPDATEPATH" ]; then
  ui_print "- Please reboot the device to continue use module"
fi
