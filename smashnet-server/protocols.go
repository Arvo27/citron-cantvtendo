package main

import "fmt"

// Human-readable NEX protocol names for the logs (IDs from kinnay/NintendoClients wiki).
var protocolNames = map[uint16]string{
	3:   "NATTraversal",
	10:  "TicketGranting",
	11:  "SecureConnection",
	14:  "Notifications",
	18:  "Health",
	19:  "Monitoring",
	20:  "Friends",
	21:  "MatchMaking",
	23:  "Messaging",
	24:  "PersistentStore",
	25:  "AccountManagement",
	27:  "MessageDelivery",
	50:  "MatchMakingExt",
	100: "Subscriber",
	101: "Ranking2",
	102: "AAUser",
	109: "MatchmakeExtension",
	110: "Utility",
	112: "Ranking",
	115: "DataStore",
	116: "DataStore(SSB4)",
	117: "Screening",
	118: "Monitoring2",
	120: "MatchmakeReferee",
	121: "Subscription",
	122: "ServiceItem",
	123: "Shop",
	124: "Storage",
	200: "?",
	201: "Tournament(SSBU)",
}

func protocolName(id uint16) string {
	if n, ok := protocolNames[id]; ok {
		return n
	}
	return fmt.Sprintf("Protocolo%d", id)
}
