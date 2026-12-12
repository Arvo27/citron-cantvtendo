# Reenvía MatchmakeExtension 58 (param u32 7) como Smash y muestra la respuesta.
import anyio, ssl
from anynet import tls as _tls
_o = _tls.TLSContext._make_client_context
def _nv(self):
    c=_o(self); c.check_hostname=False; c.verify_mode=ssl.CERT_NONE; return c
_tls.TLSContext._make_client_context=_nv
from nintendo.nex import backend, settings, authentication
async def main():
    s = settings.load("switch"); s.configure("9587602b", 40603, 40)
    async with backend.connect(s, "127.0.0.1", 443) as be:
        info = authentication.AuthenticationInfo(); info.token="x"; info.ngs_version=4; info.token_type=2; info.server_version=0
        async with be.login("333333333333333", auth_info=info) as client:
            r = await client.request(109, 58, bytes.fromhex("07000000"))
            print("MM58 ->", r.get().hex() if hasattr(r,'get') else r)
anyio.run(main)
