package arena

import "gokeen/assets"
import "gokeen/engine/animations"
import "gokeen/game/session"

func alienDeathDuration(store *assets.Store, kind session.ActorKind) float32 {

	id := animations.ClipID("shared/clip/enemy/yorp_die")
	if kind == session.KindGarg {
		id = "shared/clip/enemy/garg_die"
	} else if kind.IsVorticon() == true {
		id = animations.ClipID("shared/clip/enemy/" + kind.String() + "_die")
	}
	if store != nil {
		if clip, err := store.Clip(id); err == nil && clip.Duration > 0 {
			return clip.Duration
		}
	}
	return 0.333

}
