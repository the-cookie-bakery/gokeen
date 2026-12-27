package editor

const (
	editorModalNone editorModal = iota
	editorModalProperties
	editorModalPause
	editorModalScripts
	editorModalObjectives
)

const (
	edFieldText edFieldKind = iota
	edFieldInt
	edFieldFloat
	edFieldOptionalFloat
	edFieldBool
)

const (
	editorKeyNone editorKeyAction = iota
	editorKeyPlaytest
	editorKeyPlaytestStop
	editorKeyPause
)

// ---- property editor -------------------------------------------------------

// ---- editor UI drawing -----------------------------------------------------
