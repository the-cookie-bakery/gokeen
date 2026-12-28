package menu

const (
	screenMain menuScreen = iota
	screenHostSetup
	screenJoin
	screenLobby
	screenOptions
	screenLevels
	screenLevelForm
	screenCampaign
)

const (
	actNone menuAction = iota
	actQuit
	actSolo
	actOpenHostSetup
	actOpenJoin
	actHostBegin
	actJoinConnect
	actRefreshLAN
	actStartHostGame
	actLeaveLobby
	actStartClientGame
	actOpenOptions
	actOpenLevels
	actPlayLevel
	actEditLevel
	actOpenLevelNew
	actOpenLevelDuplicate
	actOpenLevelRename
	actDeleteLevel
	actLevelFormSubmit
	actLevelFormCancel
	actCampaign
	actCourse
)

const optionRowCount = 10

// ---- level selection and editor entry -------------------------------------

// ---- layouts -------------------------------------------------------------

// ---- drawing -------------------------------------------------------------
