# Prueba de salas con DOS jugadores simulados contra SmashNet:
# A crea una sala, B la busca y se une, A recibe el aviso, B pide la dirección de A,
# A se va y B recibe el aviso y queda como dueño.
import anyio, ssl, sys
from anynet import tls as _tls
_o = _tls.TLSContext._make_client_context
def _nv(self):
    c = _o(self); c.check_hostname = False; c.verify_mode = ssl.CERT_NONE; return c
_tls.TLSContext._make_client_context = _nv

from nintendo.nex import backend, settings, authentication, matchmaking, secure, common, notification

HOST = sys.argv[1] if len(sys.argv) > 1 else "127.0.0.1"
PID_A, PID_B = 111111111111111, 222222222222222

def cfg():
    s = settings.load("switch"); s.configure("9587602b", 40603, 40); return s

def auth():
    i = authentication.AuthenticationInfo(); i.token = "x"; i.ngs_version = 4; i.token_type = 2; i.server_version = 0; return i

class Notifs(notification.NotificationServer):
    def __init__(self, name):
        super().__init__(); self.name = name; self.events = []; self.ev = anyio.Event()
    async def process_notification_event(self, client, event):
        print(f"  [{self.name}] AVISO tipo={event.type} param1={event.param1} param2={event.param2}")
        self.events.append(event); self.ev.set()

async def register(client, ip, port):
    sc = secure.SecureConnectionClient(client)
    url = common.StationURL(scheme="prudp", address=ip, port=port, natf=0, natm=0, type=3, pl=2, sid=15, stream=10, PID=0, CID=0)
    await sc.register([url])

async def main():
    nA, nB = Notifs("A"), Notifs("B")
    async with backend.connect(cfg(), HOST, 443) as beA, backend.connect(cfg(), HOST, 443) as beB:
        async with beA.login(str(PID_A), auth_info=auth(), servers=[nA]) as A, \
                   beB.login(str(PID_B), auth_info=auth(), servers=[nB]) as B:
            await register(A, "10.0.0.1", 50001)
            await register(B, "10.0.0.2", 50002)
            mA, mB = matchmaking.MatchmakeExtensionClient(A), matchmaking.MatchmakeExtensionClient(B)

            # 1) A crea la sala
            p = matchmaking.CreateMatchmakeSessionParam()
            p.session.min_participants = 2; p.session.max_participants = 4
            p.session.game_mode = 2; p.session.description = "Stock - 7:00"
            p.session.flags = 0xA00  # como Smash: ChangeOwnerByOtherHost | NotifyParticipationEventsToAllParticipantsReproducibly
            p.additional_participants = []; p.gid_for_participation_check = 0
            p.options = 0; p.join_message = ""; p.num_participants = 1
            created = await mA.create_matchmake_session_with_param(p)
            gid = created.id
            print(f"1) A creó la sala {gid}: dueño={created.owner == PID_A} jugadores={created.num_participants} clave={len(created.session_key)}B")
            assert created.owner == PID_A and created.num_participants == 1
            with anyio.fail_after(3):
                await nA.ev.wait()
            print("   A recibió el aviso de su propia entrada (lo que esperaba Smash) ✔")
            nA.ev = anyio.Event()

            # 2) B busca salas y consulta la de A
            print("   ID de sala:", created.codeword); assert len(created.codeword) == 5
            c2 = matchmaking.MatchmakeSessionSearchCriteria(); c2.range = common.ResultRange(0, 10); c2.codeword = "ZZZZZ"
            assert len(await mB.browse_matchmake_session(c2, common.ResultRange(0, 10))) == 0
            c2.codeword = created.codeword.lower()
            assert len(await mB.browse_matchmake_session(c2, common.ResultRange(0, 10))) == 1
            print("   búsqueda por ID ✔")
            c3 = matchmaking.MatchmakeSessionSearchCriteria(); c3.range = common.ResultRange(0, 50); c3.game_mode = "2"
            nh = await mB.browse_matchmake_session_no_holder_no_result_range(c3)
            assert len(nh) == 1 and nh[0].id == created.id, nh
            print("   búsqueda pública (método 52, la de Smash) ✔", nh[0].id)
            crit = matchmaking.MatchmakeSessionSearchCriteria(); crit.range = common.ResultRange(0, 10)
            found = await mB.browse_matchmake_session(crit, common.ResultRange(0, 10))
            print(f"2) B ve {len(found)} sala(s): {[s.id for s in found]}")
            assert any(s.id == gid for s in found)
            detail = await mB.find_matchmake_session_by_gathering_id_detail(gid)
            print(f"   detalle: '{detail.description}', {detail.num_participants}/{detail.max_participants}")

            # 3) B se une
            j = matchmaking.JoinMatchmakeSessionParam()
            j.gid = gid; j.participants = []; j.gid_for_participation_check = 0; j.options = 0
            j.behavior = 0; j.user_password = ""; j.system_password = ""; j.join_message = "hola"
            j.num_participants = 1; j.extra_participants = 0
            joined = await mB.join_matchmake_session_with_param(j)
            print(f"3) B se unió: {joined.num_participants} jugadores")
            assert joined.num_participants == 2
            with anyio.fail_after(5):
                await nA.ev.wait()
            print("   A recibió el aviso de que B entró ✔")

            # 4) B pide la dirección del anfitrión
            urls = await matchmaking.MatchMakingClient(B).get_session_urls(gid)
            print(f"4) Dirección del anfitrión: {[str(u) for u in urls]}")
            assert any("10.0.0.1" in str(u) for u in urls)

            # 5) A se va
            nB.ev = anyio.Event()
            ok = await matchmaking.MatchMakingClientExt(A).end_participation(gid, "adios")
            with anyio.fail_after(5):
                await nB.ev.wait()
            print(f"5) A salió ({ok}); B recibió el aviso ✔")
            detail = await mB.find_matchmake_session_by_gathering_id_detail(gid)
            print(f"   la sala sigue con {detail.num_participants} jugador(es), dueño ahora B: {detail.owner == PID_B}")
            assert detail.owner == PID_B
    print("TODO OK")

if __name__ == "__main__":
    import traceback
    try:
        anyio.run(main)
    except BaseException as e:
        while isinstance(e, BaseExceptionGroup):
            e = e.exceptions[0]
        print("FALLO:", type(e).__name__, e)
        traceback.print_tb(e.__traceback__, limit=-4)
        sys.exit(1)
