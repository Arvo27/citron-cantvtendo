package main

import (
	"encoding/hex"
	"testing"

	nex "github.com/PretendoNetwork/nex-go/v2"
	mm_types "github.com/PretendoNetwork/nex-protocols-go/v2/match-making/types"
)

func TestParse52(t *testing.T) {
	for _, h := range []string{
		"00500000000600000002003000010000020033000100000200310002003100020037000100000100000200310001010100000000010000040000000000000000010000000001000000080000000000000032000000",
		"004f00000006000000020030000100000100000100000200310002003100020037000100000100000200310001010100000000010000040000000000000000010000000001000000080000000000000032000000",
	} {
		b, _ := hex.DecodeString(h)
		lv := nex.NewLibraryVersions()
		lv.SetDefault(nex.NewLibraryVersion(4, 0, 0))
		st := nex.NewByteStreamSettings()
		st.PIDSize = 8
		st.UseStructureHeader = true
		in := nex.NewByteStreamIn(b, lv, st)
		c := mm_types.NewMatchmakeSessionSearchCriteria()
		if err := c.ExtractFrom(in); err != nil {
			t.Fatalf("parse: %v", err)
		}
		t.Logf("remaining=%d attribs=%v mode=%q min=%v max=%v code=%q rr=%v/%v exclpw=%v", in.Remaining(), c.Attribs, c.GameMode, c.MinParticipants, c.MaxParticipants, c.CodeWord, c.ResultRange.Offset, c.ResultRange.Length, c.ExcludeUserPasswordSet)
	}
}
