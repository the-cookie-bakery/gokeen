package session

import "strings"

// keyCardPickupAlias maps key pickup item names (keycard_a, blue_key, key_blue,
// keycard_blue, etc.) to a canonical card id or color alias.
func keyCardPickupAlias(item string) string {

	if strings.HasPrefix(item, "keycard_") == true {

		return strings.TrimPrefix(item, "keycard_")
	} else if strings.HasSuffix(item, "_key") == true {

		return strings.TrimSuffix(item, "_key")
	} else if strings.HasPrefix(item, "key_") == true {

		return strings.TrimPrefix(item, "key_")
	} else {
		return item
	}

}
