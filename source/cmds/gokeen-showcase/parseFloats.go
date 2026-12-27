package main

import "strconv"
import "strings"

func parseFloats(raw string) ([]float32, error) {

	parts := strings.Split(raw, ",")
	out := make([]float32, 0, len(parts))
	for _, part := range parts {

		v, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err == nil {

			out = append(out, float32(v))

		} else {
			return nil, err
		}

	}
	return out, nil

}
