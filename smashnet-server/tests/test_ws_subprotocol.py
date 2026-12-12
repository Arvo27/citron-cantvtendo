# Comprueba que el servidor confirma "Sec-WebSocket-Protocol: NEX" como exige un cliente NEX de Switch.
import socket, ssl, base64, os
ctx = ssl.create_default_context(); ctx.check_hostname = False; ctx.verify_mode = ssl.CERT_NONE
ctx.set_alpn_protocols(["http/1.1"])
s = ctx.wrap_socket(socket.create_connection(("127.0.0.1", 443)), server_hostname="g23380901-lp1.s.n.srv.nintendo.net")
key = base64.b64encode(os.urandom(16)).decode()
s.sendall((f"GET / HTTP/1.1\r\nHost: g23380901-lp1.s.n.srv.nintendo.net\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n"
           f"Sec-WebSocket-Key: {key}\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Protocol: NEX\r\n\r\n").encode())
resp = s.recv(4096).decode(errors="replace")
print("TLS:", s.version(), s.cipher()[0], "ALPN:", s.selected_alpn_protocol())
print(resp.split("\r\n\r\n")[0])
assert " 101 " in resp.split("\r\n")[0], "no hubo upgrade"
assert "sec-websocket-protocol: nex" in resp.lower(), "el servidor NO confirmó el subprotocolo NEX"
print("OK: subprotocolo NEX confirmado")
