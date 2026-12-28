package ui

import engineui "gokeen/engine/ui"

// Menu colours are linear; the final UI pass converts them to sRGB.
var (
	Ink     = engineui.RGB(.045, .012, .085)
	Gold    = engineui.RGB(1, .79, .18)
	Shadow  = engineui.RGB(.68, .16, .09)
	Panel   = engineui.RGBA(.058, .023, .11, .97)
	Button  = engineui.RGBA(.105, .052, .20, .97)
	Inset   = engineui.RGB(.027, .01, .058)
	Edge    = engineui.RGB(.32, .18, .49)
	Hint    = engineui.RGB(.73, .62, .92)
	Warning = engineui.RGB(1, .36, .29)
	Shade   = engineui.RGBA(.025, .01, .04, .62)
)
