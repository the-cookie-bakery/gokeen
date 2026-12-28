package gameharness

import "strings"

func matchesQuery(query string, fields ...string) bool {

	query = strings.ToLower(strings.TrimSpace(query))
	if query != "" {

		for _, field := range fields {
			if strings.Contains(strings.ToLower(field), query) == true {
				return true
			}
		}
		return false

	} else {
		return true
	}

}
