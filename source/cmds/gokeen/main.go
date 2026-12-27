//go:build linux

package main

import "gokeen/game/shell"
import "gokeen/levels"
import "flag"
import "fmt"
import "os"

func main() {

	width := flag.Int("width", 1280, "window width")
	height := flag.Int("height", 720, "window height")
	fullscreen := flag.Bool("fullscreen", false, "start fullscreen")
	frames := flag.Int("frames", 0, "run this many frames then exit (0 = forever)")
	title := flag.String("title", "GoKeen", "window title")
	levelID := flag.String("level", "arena", "embedded level id")
	yorps := flag.Int("yorps", 8, "number of Yorp bots in the arena")
	gargs := flag.Int("gargs", 2, "number of Garg bots in the arena")
	vorticons := flag.Int("vorticons", 3, "number of Vorticon bots in the arena")
	levels_dir := flag.String("levels-dir", "", "directory containing level JSON files")
	edit := flag.Bool("edit", false, "open the level editor for the selected level")
	flag.Parse()
	direct := false
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {

		case "level", "frames", "edit":
			direct = true
		}
	})

	cfg := shell.Config{
		Width: *width, Height: *height, Fullscreen: *fullscreen,
		Frames: *frames, Title: *title, YorpCount: *yorps, GargCount: *gargs, VorticonCount: *vorticons,
		Menu: direct == false, LevelsDir: *levels_dir, Edit: *edit,
	}
	if err := shell.Run(cfg, levels.LevelID(*levelID)); err != nil {

		fmt.Fprintln(os.Stderr, "gokeen:", err)
		os.Exit(1)

	}

}
