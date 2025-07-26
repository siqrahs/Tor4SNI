#!/system/bin/sh
MODPATH="/data/adb/modules/Tor4SNI"
DNS_SERVER=$(cat "$MODPATH/config/dns-server.txt" 2>/dev/null || echo "45.90.28.0")
SOCKS_PORT=$(awk '/SocksPort/ {print $2}' "$MODPATH/config/proxy-port.txt" 2>/dev/null)
cat <<EOF > "$MODPATH/sni.sh"
while true; do
  PID=\$(ss -ltnp 2>/dev/null | grep -E "127\\.0\\.0\\.3:(53|80|443)" | grep -oP "pid=\\K[0-9]+")
  if [ -z "\$PID" ]; then
    cd "${MODPATH}"
    "${MODPATH}/make-unkillable.sh" &
    export LD_LIBRARY_PATH="${MODPATH}/work:\${LD_LIBRARY_PATH:-}"
    "${MODPATH}/work/sniproxy" --dns-address=127.0.0.3 --dns-port=53 --http-address=127.0.0.3 --tls-address=127.0.0.3 --dns-redirect-ipv4-to="${DNS_SERVER}" --forward-proxy="socks5://127.0.0.1:${SOCKS_PORT}"
  fi
  sleep 5
done
EOF
nohup sh "$MODPATH/sni.sh" > /dev/null 2>&1 &
