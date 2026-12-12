# Reenvía la llamada DataStore 83 exacta que hace Smash y comprueba que responde DataStore::NotFound.
import anyio, ssl
from anynet import tls as _tls
_o = _tls.TLSContext._make_client_context
def _nv(self):
    c=_o(self); c.check_hostname=False; c.verify_mode=ssl.CERT_NONE; return c
_tls.TLSContext._make_client_context=_nv
from nintendo.nex import backend, settings, authentication, common
from anynet import streams

SMASH_PARAMS = bytes.fromhex("001f000000010008000000060075735f656e00000c000000010000010000010000010000")
async def main():
    s = settings.load("switch"); s.configure("9587602b", 40603, 40)
    async with backend.connect(s, "127.0.0.1", 443) as be:
        info = authentication.AuthenticationInfo(); info.token="x"; info.ngs_version=4; info.token_type=2; info.server_version=0
        async with be.login("444444444444444", auth_info=info) as client:
            try:
                await client.request(115, 83, SMASH_PARAMS)
            except common.RMCError as e:
                print("Respuesta a DataStore 83:", e)
anyio.run(main)
