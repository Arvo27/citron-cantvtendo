package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/types"
)

// Player accounts are created automatically the first time a PID logs in
// ("cuenta invisible"). The emulator picks a random PID once and keeps it.
//
// NOTE: like Nextendo, the PID is effectively the player's identity. Anyone who
// learns another player's PID could log in as them. Acceptable for a private
// community server; a later version can bind PIDs to the emulator's signing key.

type PlayerAccount struct {
	PID       uint64    `json:"pid"`
	Name      string    `json:"name"`
	FirstSeen time.Time `json:"first_seen"`
	LastSeen  time.Time `json:"last_seen"`
	Logins    int       `json:"logins"`
}

var (
	accountsMu   sync.Mutex
	accounts     = map[uint64]*PlayerAccount{}
	accountsPath string

	// Special server-side accounts used by Kerberos.
	authServerAccount   *nex.Account
	secureServerAccount *nex.Account
)

const (
	pidAuthServer   = 1
	pidSecureServer = 2
	// 0xcafe is what the Citron fork reports when no PID is set or the game
	// version doesn't match. It must never be accepted as a real player.
	pidRejected = 0xcafe
)

func loadAccounts(dir string) error {
	accountsPath = filepath.Join(dir, "accounts.json")
	if b, err := os.ReadFile(accountsPath); err == nil {
		var list []*PlayerAccount
		if err := json.Unmarshal(b, &list); err != nil {
			return err
		}
		for _, a := range list {
			accounts[a.PID] = a
		}
	}
	logf("INFO", "Cuentas registradas: %d", len(accounts))

	authServerAccount = nex.NewAccount(types.NewPID(pidAuthServer), "Quazal Authentication", randomPassword(), false)
	secureServerAccount = nex.NewAccount(types.NewPID(pidSecureServer), "Quazal Rendez-Vous", randomPassword(), false)
	return nil
}

func saveAccounts() {
	accountsMu.Lock()
	list := make([]*PlayerAccount, 0, len(accounts))
	for _, a := range accounts {
		list = append(list, a)
	}
	accountsMu.Unlock()
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return
	}
	tmp := accountsPath + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		os.Rename(tmp, accountsPath)
	}
}

// touchAccount registers (or updates) a player account and reports whether it is new.
func touchAccount(pid uint64) (*PlayerAccount, bool) {
	accountsMu.Lock()
	now := time.Now()
	a, ok := accounts[pid]
	if !ok {
		a = &PlayerAccount{PID: pid, FirstSeen: now}
		accounts[pid] = a
	}
	a.LastSeen = now
	a.Logins++
	accountsMu.Unlock()
	go saveAccounts()
	return a, !ok
}

func accountDetailsByPID(pid types.PID) (*nex.Account, *nex.Error) {
	switch uint64(pid) {
	case pidAuthServer:
		return authServerAccount, nil
	case pidSecureServer:
		return secureServerAccount, nil
	case pidRejected, 0:
		return nil, nex.NewError(nex.ResultCodes.RendezVous.InvalidUsername, "invalid PID")
	}
	// Player accounts have no password on Switch: the ticket is protected by
	// a random source key handed out at login instead.
	return nex.NewAccount(pid, pidString(uint64(pid)), "", true), nil
}

func accountDetailsByUsername(username string) (*nex.Account, *nex.Error) {
	switch username {
	case authServerAccount.Username:
		return authServerAccount, nil
	case secureServerAccount.Username:
		return secureServerAccount, nil
	}
	pid, ok := parsePID(username)
	if !ok {
		return nil, nex.NewError(nex.ResultCodes.RendezVous.InvalidUsername, "invalid username")
	}
	return accountDetailsByPID(types.NewPID(pid))
}

func randomPassword() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}
