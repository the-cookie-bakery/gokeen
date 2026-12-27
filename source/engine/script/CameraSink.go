package script

import "gokeen/engine/camera"

// CameraSink accepts camera requests emitted by scripts.
type CameraSink func(request camera.Request)
