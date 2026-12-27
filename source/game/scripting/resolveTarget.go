package scripting

import "gokeen/engine/ecs"
import "gokeen/engine/script"

// resolveTarget resolves an entity handle from args["entity"] or args["id"].
func resolveTarget(ctx script.Context, args script.Args) (ecs.EntityID, bool) {

	source_id := args.String("id", "")
	if source_id != "" && ctx != nil {
		return ctx.Resolve(source_id)
	} else if entity_id, ok := args.Entity("entity"); ok == true {
		return entity_id, true
	} else {
		return 0, false
	}

}
