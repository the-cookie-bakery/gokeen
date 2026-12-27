package menu

import "gokeen/game/netplay"

type discoveryResult struct {
	sessions []netplay.DiscoveryInfo
	err      error
}
