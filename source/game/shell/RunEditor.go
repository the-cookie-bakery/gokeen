package shell

import "gokeen/levels"

// RunEditor configures the shared shell for standalone editor execution.
func RunEditor(cfg Config, start levels.LevelID) error {

	cfg.Menu = false
	cfg.Edit = true
	return Run(cfg, start)

}
