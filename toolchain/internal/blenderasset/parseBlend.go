package blenderasset

import "gokeen/assets"

func parseBlend(v string) assets.BlendMode {
	switch v {

	case "", "replace":
		return assets.BlendReplace

	case "alpha":
		return assets.BlendAlpha

	case "multiply":
		return assets.BlendMultiply

	case "add":
		return assets.BlendAdd

	case "multiply2":
		return assets.BlendMultiply2

	default:
		return assetsBlendInvalid

	}
}
