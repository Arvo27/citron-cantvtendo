# Métodos propios de Smash: 55 (dar ID de sala), 56 (buscar por ID), 51 (salas de amigos).
import anyio, struct, sys
import test_arenas as T
from nintendo.nex import matchmaking, common, streams

async def raw(client, method, body):
    return await client.request(109, method, body)

async def main():
    async with T.backend.connect(T.cfg(), T.HOST, 443) as beA, T.backend.connect(T.cfg(), T.HOST, 443) as beB:
        async with beA.login(str(T.PID_A), auth_info=T.auth()) as A, beB.login(str(T.PID_B), auth_info=T.auth()) as B:
            await T.register(A, "10.0.0.1", 50001); await T.register(B, "10.0.0.2", 50002)
            mA = matchmaking.MatchmakeExtensionClient(A)
            p = matchmaking.CreateMatchmakeSessionParam()
            p.session.min_participants = 2; p.session.max_participants = 2; p.session.game_mode = 7; p.session.description = "x"; p.session.flags = 0xA00
            p.additional_participants = []; p.gid_for_participation_check = 0; p.options = 0; p.join_message = ""; p.num_participants = 1
            s = await mA.create_matchmake_session_with_param(p)
            r = await raw(A, 55, struct.pack("<I", s.id))
            ver, ln = r[0], struct.unpack("<I", r[1:5])[0]
            slen = struct.unpack("<H", r[5:7])[0]; code = r[7:7+slen-1].decode()
            assert ver == 0 and ln == len(r) - 5 and code == s.codeword, (r.hex(), s.codeword)
            print("55 ✔ ID", code, r.hex())
            body = code.lower().encode() + b"\0"
            inner = struct.pack("<H", len(body)) + body + b"\0" * 8
            r56 = await raw(B, 56, b"\0" + struct.pack("<I", len(inner)) + inner)
            st = streams.StreamIn(r56, B.settings)
            lst = st.list(matchmaking.MatchmakeSession)
            assert len(lst) == 1 and lst[0].id == s.id
            print("56 ✔ encontrada", lst[0].id)
            r51 = await raw(B, 51, bytes.fromhex("00110000000000000001000000000400000003000000"))
            assert r51 == b"\0\0\0\0"; print("51 ✔ lista vacía")
            print("TODO OK")
import traceback
try:
    anyio.run(main)
except BaseException as e:
    while isinstance(e, BaseExceptionGroup):
        e = e.exceptions[0]
    print("FALLO:", type(e).__name__, e); traceback.print_tb(e.__traceback__, limit=-3); sys.exit(1)
