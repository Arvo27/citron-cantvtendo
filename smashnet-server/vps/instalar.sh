#!/usr/bin/env bash
# SmashNet / Cantvtendo — instalador para el VPS (Ubuntu 22.04/24.04).
# Uso (como root):  bash instalar.sh IP_PRINCIPAL IP_SECUNDARIA
# Se puede volver a ejecutar para actualizar el servidor: conserva cuentas y certificado.
set -euo pipefail

REPO_RAW="https://raw.githubusercontent.com/lofyisback-web/citron-nextendo-android/smashnet"
BIN_URL="$REPO_RAW/smashnet-server/vps/smashnet-server-linux"

if [[ $EUID -ne 0 ]]; then echo "Ejecuta esto como root."; exit 1; fi
if [[ $# -ne 2 ]]; then echo "Uso: bash instalar.sh IP_PRINCIPAL IP_SECUNDARIA"; exit 1; fi
IP1="$1"; IP2="$2"
valid() { [[ $1 =~ ^([0-9]{1,3}\.){3}[0-9]{1,3}$ ]]; }
valid "$IP1" && valid "$IP2" || { echo "Las IPs no parecen válidas: $IP1 $IP2"; exit 1; }
[[ "$IP1" != "$IP2" ]] || { echo "Las dos IPs deben ser distintas."; exit 1; }

IFACE=$(ip -4 route show default | awk '{print $5; exit}')
[[ -n "$IFACE" ]] || { echo "No encuentro la tarjeta de red principal."; exit 1; }
echo "==> Tarjeta de red: $IFACE"

ADDRS=$(ip -4 addr show dev "$IFACE")
if ! grep -qwF "$IP1" <<<"$ADDRS"; then
  echo "AVISO: la IP principal $IP1 no aparece en $IFACE. ¿Seguro que es la de este servidor?"
  echo "$ADDRS"
  read -r -p "¿Continuar de todos modos? (s/N) " r; [[ "$r" == "s" || "$r" == "S" ]] || exit 1
fi

echo "==> Descargando el servidor"
install -d -m 755 /opt/smashnet
curl -fsSL "$BIN_URL" -o /opt/smashnet/smashnet-server.new
chmod 755 /opt/smashnet/smashnet-server.new
mv -f /opt/smashnet/smashnet-server.new /opt/smashnet/smashnet-server

echo "==> Usuario y carpeta de datos"
id smashnet >/dev/null 2>&1 || useradd --system --home /var/lib/smashnet --shell /usr/sbin/nologin smashnet
install -d -o smashnet -g smashnet -m 750 /var/lib/smashnet

echo "==> Servicio (arranca solo al encender el VPS)"
cat > /etc/systemd/system/smashnet.service <<UNIT
[Unit]
Description=SmashNet / Cantvtendo (servidor online de Smash Ultimate)
After=network-online.target
Wants=network-online.target

[Service]
User=smashnet
Group=smashnet
WorkingDirectory=/var/lib/smashnet
# La segunda IP (para la prueba de NAT) se activa aquí en cada arranque.
ExecStartPre=+-/usr/sbin/ip addr add $IP2/32 dev $IFACE
ExecStart=/opt/smashnet/smashnet-server -public-ip $IP1 -secondary-ip $IP2 -data /var/lib/smashnet
AmbientCapabilities=CAP_NET_BIND_SERVICE
CapabilityBoundingSet=CAP_NET_BIND_SERVICE
NoNewPrivileges=true
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
UNIT

if command -v ufw >/dev/null && ufw status | grep -q "Status: active"; then
  echo "==> Abriendo puertos en el cortafuegos (ufw)"
  ufw allow 22/tcp; ufw allow 80/tcp; ufw allow 443/tcp; ufw allow 10025/udp; ufw allow 10125/udp
fi

systemctl daemon-reload
systemctl enable smashnet >/dev/null 2>&1
systemctl restart smashnet
sleep 3

echo
if systemctl is-active --quiet smashnet; then
  echo "✅ SmashNet está funcionando."
else
  echo "❌ El servidor no arrancó. Esto es lo último que dijo:"
fi
journalctl -u smashnet -n 15 --no-pager -o cat
echo
echo "Ver el log en directo:   journalctl -u smashnet -f     (Ctrl+C para salir)"
echo "En Citron: Server IP = $IP1   NAT IP = $IP2"
