# Prueba de extremo a extremo: login NEX de Switch contra SmashNet, como lo haría Smash.
import anyio, logging, sys
from nintendo.nex import backend, settings, authentication, secure, matchmaking
logging.basicConfig(level=logging.WARNING)

# El emulador no verifica el certificado del servidor; el cliente de prueba sí. Lo desactivamos.
import ssl
from anynet import tls as _tls
_orig = _tls.TLSContext._make_client_context
def _noverify(self):
    c = _orig(self); c.check_hostname = False; c.verify_mode = ssl.CERT_NONE; return c
_tls.TLSContext._make_client_context = _noverify

HOST, PORT = "127.0.0.1", 443
NEX_VERSION = int(sys.argv[1]) if len(sys.argv) > 1 else 40600

async def main():
    s = settings.load("switch")
    s.configure("9587602b", NEX_VERSION, 0)
    async with backend.connect(s, HOST, PORT) as be:
        info = authentication.AuthenticationInfo()
        info.token = "eyJhbGciOiJSUzI1NiJ9.e30.firma-falsa"
        info.ngs_version = 4
        info.token_type = 2
        info.server_version = 0
        async with be.login("123456789012345", auth_info=info) as client:
            print("LOGIN OK — PID", client.pid())
            mm = matchmaking.MatchmakeExtensionClient(client)
            try:
                await mm.get_simple_playing_session([client.pid()], False)
            except Exception as e:
                print("Llamada de matchmaking (esperado: no implementado):", type(e).__name__, e)
    print("FIN OK")

anyio.run(main)
