package menu

import "gokeen/assets"

func availableLevelStyles(g Host) []assets.Style {

	if g != nil {
		return stylesFromStore(g.Store())
	} else {
		return nil
	}

}
