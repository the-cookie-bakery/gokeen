package session

import "fmt"
import "gokeen/engine/script"

// scriptEventArgs converts a gameplay event into script arguments.
func scriptEventArgs(event Event) script.Args {
	return script.Args{
		"actor":     int(event.Actor),
		"actor_id":  fmt.Sprintf("actor:%d", event.Actor),
		"target":    int(event.Target),
		"target_id": fmt.Sprintf("actor:%d", event.Target),
		"slot":      event.Slot,
		"team":      int(event.Team),
		"amount":    event.Amount,
		"headshot":  event.Headshot,
		"score":     event.Score,
		"x":         event.Point.X,
		"y":         event.Point.Y,
		"z":         event.Point.Z,
		"ox":        event.Origin.X,
		"oy":        event.Origin.Y,
		"oz":        event.Origin.Z,
		"dx":        event.Direction.X,
		"dy":        event.Direction.Y,
		"dz":        event.Direction.Z,
	}
}
