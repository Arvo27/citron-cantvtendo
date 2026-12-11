import anyio, ssl, socket, struct
from anynet import tls as _tls
_o = _tls.TLSContext._make_client_context
def _nv(self):
    c=_o(self); c.check_hostname=False; c.verify_mode=ssl.CERT_NONE; return c
_tls.TLSContext._make_client_context=_nv
from nintendo.nex import backend, settings, authentication, secure, common

async def main():
    s = settings.load("switch"); s.configure("9587602b", 40600, 0)
    async with backend.connect(s, "127.0.0.1", 443) as be:
        info = authentication.AuthenticationInfo(); info.token="x"; info.ngs_version=4; info.token_type=2; info.server_version=0
        async with be.login("987654321098765", auth_info=info) as client:
            sc = secure.SecureConnectionClient(client)
            url = common.StationURL(scheme="prudp", address="192.168.1.50", port=12345, natf=0, natm=0, type=2, pl=2, sid=15, stream=10, PID=0, CID=0)
            res = await sc.register([url])
            print("REGISTER OK — URL pública:", res.public_station)
    # Prueba de NAT (tipo 1 y tipo 3)
    for t, port in ((1, 10025), (3, 10025)):
        u = socket.socket(socket.AF_INET, socket.SOCK_DGRAM); u.settimeout(2)
        u.sendto(struct.pack(">IIII", t, 0, 0, 0), ("127.0.0.1", port))
        data, src = u.recvfrom(64)
        typ, eport, eip, sip = struct.unpack(">IIII", data)
        print(f"NAT tipo {typ}: respuesta desde puerto {src[1]}, mi puerto externo {eport}")
anyio.run(main)
