# Utility::GetIntegerSettings(0), como lo pide Smash tras el login.
import anyio, ssl
from anynet import tls as _tls
_o = _tls.TLSContext._make_client_context
def _nv(self):
    c=_o(self); c.check_hostname=False; c.verify_mode=ssl.CERT_NONE; return c
_tls.TLSContext._make_client_context=_nv
from nintendo.nex import backend, settings, authentication, utility

async def main():
    s = settings.load("switch"); s.configure("9587602b", 40603, 40)
    async with backend.connect(s, "127.0.0.1", 443) as be:
        info = authentication.AuthenticationInfo(); info.token="x"; info.ngs_version=4; info.token_type=2; info.server_version=0
        async with be.login("555555555555555", auth_info=info) as client:
            u = utility.UtilityClient(client)
            print("GetIntegerSettings(0) ->", await u.get_integer_settings(0))
anyio.run(main)
