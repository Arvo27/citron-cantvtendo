// SmashNet — answers the Nintendo account services a real (CFW) Switch talks to before it
// can log in to the game server. Citron fakes all of this inside the emulator; a console
// asks the network, and with the Atmosphère hosts file those requests land here.
//
// Flow on a console (system versions up to 19.x):
//  1. dauth  : POST /v8/challenge, then /v8/device_auth_tokens  → device token
//  2. aauth  : POST /vN/application_auth_token                   → application token
//  3. BaaS   : POST /1.0.0/application/token (device token)      → access token
//     POST /1.0.0/login (device account id/password)    → idToken + user
//  4. NEX    : the game logs in with the user id (NSA id) as its PID.
//
// Nothing here is verified (no MACs, no certificates): it only has to look right to the
// console. Online play policy is "FREE", so no Nintendo Switch Online check is involved.
// Documentation used: nintendo-wiki.pretendo.network (dauth, aauth, baas, tokens pages).
package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const baasHost = "e0d67c509fb203858ebcb2fe3f88c2aa.baas.nintendo.com"

var (
	snapshotLogOnce sync.Once
	jwtKeyOnce      sync.Once
	jwtKey          *rsa.PrivateKey
)

// signingKey is an in-memory RSA key for the tokens we hand out. Nobody verifies them
// (the console doesn't, and our own NEX server ignores the token), so it can change on
// every restart.
func signingKey() *rsa.PrivateKey {
	jwtKeyOnce.Do(func() {
		k, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			panic(err)
		}
		jwtKey = k
	})
	return jwtKey
}

func b64url(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func makeJWT(jku string, payload map[string]any) string {
	header := map[string]any{"alg": "RS256", "typ": "JWT", "jku": jku, "kid": "smashnet-1"}
	h, _ := json.Marshal(header)
	p, _ := json.Marshal(payload)
	signing := b64url(h) + "." + b64url(p)
	sum := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, signingKey(), crypto.SHA256, sum[:])
	if err != nil {
		panic(err)
	}
	return signing + "." + b64url(sig)
}

func uuid4() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// nsaIDFor turns a console's device account id into a stable Network Service Account id,
// which the game then uses as its NEX PID. Same console account → same PID every time,
// without having to store anything. Kept within 63 bits and above the reserved range.
func nsaIDFor(deviceAccountID string) uint64 {
	sum := sha256.Sum256([]byte("smashnet-nsa:" + strings.ToLower(deviceAccountID)))
	id := binary.BigEndian.Uint64(sum[:8]) & 0x7fffffffffffffff
	if id <= 0xffff {
		id += 0x10000
	}
	return id
}

// requestParams reads a form-encoded or JSON body into flat string values.
func requestParams(r *http.Request) (map[string]string, string) {
	raw, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	out := map[string]string{}
	body := string(raw)
	if strings.HasPrefix(strings.TrimSpace(body), "{") {
		var m map[string]any
		if json.Unmarshal(raw, &m) == nil {
			for k, v := range m {
				switch t := v.(type) {
				case string:
					out[k] = t
				default:
					b, _ := json.Marshal(t)
					out[k] = string(b)
				}
			}
		}
		return out, body
	}
	if vals, err := url.ParseQuery(body); err == nil {
		for k := range vals {
			out[k] = vals.Get(k)
		}
	}
	return out, body
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// shortBody hides secrets (passwords, tokens, MACs) before a request body is logged.
func shortBody(params map[string]string) string {
	var parts []string
	for k, v := range params {
		switch k {
		case "password", "assertion", "device_auth_token", "mac", "idToken", "appAuthNToken", "challenge", "gvt", "cert":
			v = fmt.Sprintf("<%d caracteres>", len(v))
		default:
			if len(v) > 80 {
				v = v[:80] + "…"
			}
		}
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, " ")
}

// handleConsoleServices answers the account services. It returns false for hosts/paths it
// doesn't know, so the caller can log them and answer 404.
func handleConsoleServices(w http.ResponseWriter, r *http.Request) bool {
	host := strings.ToLower(strings.Split(r.Host, ":")[0])
	path := r.URL.Path
	now := time.Now().Unix()

	switch {
	// ------------------------------------------------------------------ dauth
	case strings.HasPrefix(host, "dauth-") || strings.HasPrefix(host, "dauth."):
		params, _ := requestParams(r)
		switch {
		case strings.HasSuffix(path, "/challenge"):
			challenge := make([]byte, 35)
			data := make([]byte, 16)
			rand.Read(challenge)
			rand.Read(data)
			logf("CONSOLA", "dauth: reto para una consola (%s)", maskIP(net.ParseIP(remoteIP(r))))
			writeJSON(w, 200, map[string]any{"challenge": b64url(challenge), "data": b64url(data)})
			return true

		case strings.HasSuffix(path, "/device_auth_tokens") || strings.HasSuffix(path, "/edge_token") ||
			strings.HasSuffix(path, "/edge_tokens") || strings.HasSuffix(path, "/device_auth_token"):
			edge := strings.Contains(path, "edge_token")
			deviceToken := func(clientID string) string {
				return makeJWT("https://dcert-lp1.ndas.srv.nintendo.net/keys", map[string]any{
					"sub": randHex(8), "aud": clientID, "iat": now, "exp": now + 86400,
					"iss": "dauth-lp1.ndas.srv.nintendo.net", "jti": uuid4(),
					"nintendo": map[string]any{"sn": "XAW00000000000", "pc": "HAC", "dt": "NX Prod 1", "ist": false},
				})
			}
			// v8: several tokens in one JSON request ("token_requests").
			if reqs, ok := params["token_requests"]; ok {
				var list []map[string]any
				json.Unmarshal([]byte(reqs), &list)
				var results []map[string]any
				for _, tr := range list {
					cid := fmt.Sprint(tr["client_id"])
					item := map[string]any{"client_id": cid, "expires_in": 86400}
					if edge {
						item["vendor_id"] = tr["vendor_id"]
						item["dtoken"] = deviceToken(cid)
					} else {
						item["device_auth_token"] = deviceToken(cid)
					}
					results = append(results, item)
				}
				logf("CONSOLA", "dauth: %d token(s) de dispositivo entregados (%s)", len(results), path)
				writeJSON(w, 200, map[string]any{"results": results})
				return true
			}
			// v7 and older: one token, form-encoded.
			cid := params["client_id"]
			logf("CONSOLA", "dauth: token de dispositivo entregado (%s)", path)
			if edge {
				writeJSON(w, 200, map[string]any{"expires_in": 86400, "dtoken": deviceToken(cid)})
			} else {
				writeJSON(w, 200, map[string]any{"expires_in": 86400, "device_auth_token": deviceToken(cid)})
			}
			return true
		}

	// ------------------------------------------------------------------ aauth
	case strings.HasPrefix(host, "aauth-") || strings.HasPrefix(host, "aauth."):
		params, _ := requestParams(r)
		switch {
		case strings.HasSuffix(path, "/time"):
			writeJSON(w, 200, map[string]any{"value": now, "ip": remoteIP(r)})
			return true
		case strings.HasSuffix(path, "/challenge"):
			writeJSON(w, 200, map[string]any{"value": randHex(16), "challenge": randHex(16), "challenge_src": randHex(16), "seed": randHex(16)})
			return true
		case strings.HasSuffix(path, "/application_auth_token"):
			appID := params["application_id"]
			var ver uint64
			fmt.Sscanf(params["application_version"], "%x", &ver)
			av := fmt.Sprintf("%04x", ver>>16)
			token := makeJWT("https://acert-lp1.ndas.srv.nintendo.net/keys", map[string]any{
				"sub": appID, "iat": now, "exp": now + 86400, "iss": "aauth-lp1.ndas.srv.nintendo.net", "jti": uuid4(),
				"nintendo": map[string]any{"ai": appID, "av": av, "at": now, "edi": randHex(16), "opp": "FREE"},
			})
			logf("CONSOLA", "aauth: token de aplicación para %s (v%s)", appID, av)
			// "FREE": online play without a Nintendo Switch Online check.
			writeJSON(w, 200, map[string]any{
				"expires_in": 86400, "application_auth_token": token, "settings": []any{}, "online_play_policy": "FREE",
			})
			return true
		}

	// ------------------------------------------------------------------ BaaS
	case strings.HasSuffix(host, ".baas.nintendo.com"):
		params, _ := requestParams(r)
		iss := "https://" + baasHost
		switch {
		case path == "/1.0.0/application/token":
			token := makeJWT(iss+"/1.0.0/internal_certificates", map[string]any{
				"sub": "ed9e2f05d286f7b8", "aud": "ed9e2f05d286f7b8", "iat": now, "exp": now + 10800, "iss": iss,
				"jti": uuid4(), "typ": "token", "bs:grt": 1, "bs:sts": []int{385},
			})
			logf("CONSOLA", "BaaS: token de acceso de la consola")
			writeJSON(w, 200, map[string]any{"accessToken": token, "tokenType": "Bearer", "expiresIn": 10800})
			return true

		case path == "/1.0.0/login" || path == "/1.0.0/federation":
			deviceAccount := params["id"]
			nsa := nsaIDFor(deviceAccount)
			user := baasUser(nsa, deviceAccount, now)
			idPayload := map[string]any{
				"sub": fmt.Sprintf("%016x", nsa), "aud": "ed9e2f05d286f7b8", "iat": now, "exp": now + 10800,
				"iss": iss, "jti": uuid4(), "typ": "id_token", "bs:did": deviceAccount,
			}
			if params["appAuthNToken"] != "" {
				idPayload["nintendo"] = map[string]any{"ai": "", "av": "", "at": now, "edi": randHex(16)}
			}
			logf("CONSOLA", "BaaS: login de cuenta → jugador %s", maskPID(fmt.Sprint(nsa)))
			writeJSON(w, 200, map[string]any{
				"expiresIn": 10800, "user": user, "tokenType": "Bearer",
				"idToken":     makeJWT(iss+"/1.0.0/certificates", idPayload),
				"accessToken": makeJWT(iss+"/1.0.0/internal_certificates", map[string]any{"sub": fmt.Sprintf("%016x", nsa), "aud": "ed9e2f05d286f7b8", "iat": now, "exp": now + 10800, "iss": iss, "jti": uuid4(), "typ": "token"}),
			})
			return true

		case path == "/1.0.0/users" && r.Method == http.MethodPost:
			deviceAccount := randHex(8)
			nsa := nsaIDFor(deviceAccount)
			user := baasUser(nsa, deviceAccount, now)
			user["deviceAccounts"] = []map[string]any{{"id": deviceAccount, "password": randHex(20)}}
			logf("CONSOLA", "BaaS: cuenta nueva registrada → jugador %s", maskPID(fmt.Sprint(nsa)))
			writeJSON(w, 201, user)
			return true

		case strings.HasPrefix(path, "/1.0.0/users/"):
			// GET/PATCH of the user: answer with the user the URL names.
			rest := strings.TrimPrefix(path, "/1.0.0/users/")
			idHex := strings.Split(rest, "/")[0]
			var nsa uint64
			fmt.Sscanf(idHex, "%x", &nsa)
			if strings.Contains(rest, "/") {
				logf("CONSOLA", "BaaS: %s %s (respuesta vacía)", r.Method, path)
				writeJSON(w, 200, map[string]any{})
				return true
			}
			logf("CONSOLA", "BaaS: %s datos de la cuenta %s", r.Method, maskPID(fmt.Sprint(nsa)))
			writeJSON(w, 200, baasUser(nsa, "", now))
			return true

		case path == "/1.0.0/devices/snapshot":
			// Firmware 21+ (m-lp1.baas.nintendo.com) reports a device snapshot after login and
			// retries non-stop until it is accepted. Undocumented: accept it with an empty object
			// and log the request once per server run to learn its shape.
			snapshotLogOnce.Do(func() {
				logf("CONSOLA", "BaaS: snapshot del dispositivo (primera vez): %s", shortBody(params))
			})
			writeJSON(w, 200, map[string]any{})
			return true

		case strings.HasSuffix(path, "/certificates") || strings.HasSuffix(path, "/internal_certificates"):
			writeJSON(w, 200, map[string]any{"keys": []any{}})
			return true
		}
		_ = params
	}
	return false
}

func baasUser(nsa uint64, deviceAccount string, now int64) map[string]any {
	user := map[string]any{
		"id": fmt.Sprintf("%016x", nsa), "etag": "\"" + randHex(8) + "\"", "nickname": "", "country": "",
		"birthday": "1990-01-01", "thumbnailUrl": "", "links": map[string]any{},
		"permissions": map[string]any{
			"personalAnalytics": false, "personalNotification": false, "friendRequestReception": false,
			"friends": "EVERYONE", "presence": "FRIENDS",
			"personalAnalyticsUpdatedAt": now, "personalNotificationUpdatedAt": now, "friendRequestReceptionUpdatedAt": now,
			"friendsUpdatedAt": now, "presenceUpdatedAt": now,
		},
		"extras":   map[string]any{"self": map[string]any{}, "favoriteFriends": map[string]any{}, "friends": map[string]any{}, "foaf": map[string]any{}, "everyone": map[string]any{}},
		"presence": map[string]any{"state": "OFFLINE", "extras": map[string]any{"friends": map[string]any{}, "favoriteFriends": map[string]any{}}, "updatedAt": now, "logoutAt": now},
		"deleted":  false, "blocksUpdatedAt": now, "friendsUpdatedAt": now, "createdAt": now, "updatedAt": now,
	}
	if deviceAccount != "" {
		user["deviceAccounts"] = []map[string]any{{"id": deviceAccount}}
	} else {
		user["deviceAccounts"] = []any{}
	}
	return user
}

func remoteIP(r *http.Request) string {
	host := r.RemoteAddr
	if i := strings.LastIndex(host, ":"); i > 0 {
		host = host[:i]
	}
	return host
}
