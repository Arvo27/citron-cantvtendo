// Package globals is a minimal stand-in for nex-protocols-common-go/v2/globals,
// providing only what the vendored secure-connection and nat-traversal packages use.
//
// Derived from PretendoNetwork/nex-protocols-common-go (AGPL-3.0). See internal/LICENSE-pretendo-common.
package globals

import (
	"github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/types"
	"github.com/PretendoNetwork/plogger-go"
)

// Logger is shared by the vendored protocol implementations.
var Logger = plogger.NewLogger()

// ValidatePNLoginData is only used by ConfigurePNValidation (Pretendo Network tokens),
// which SmashNet never calls. Kept so the vendored code compiles unchanged.
func ValidatePNLoginData(pid types.PID, loginData types.DataHolder, gameServerIDs []string) *nex.Error {
	return nil
}
