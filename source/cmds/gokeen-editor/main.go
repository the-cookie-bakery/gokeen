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
	title := flag.String("title", "GoKeen Editor", "window title")
	levelID := flag.String("level", "arena", "embedded level id")
	levels_dir := flag.String("levels-dir", "", "directory containing level JSON files")
	flag.Parse()

	cfg := shell.Config{
		Width: *width, Height: *height, Fullscreen: *fullscreen,
		Frames: *frames, Title: *title, LevelsDir: *levels_dir, Edit: true,
	}
	if err := shell.RunEditor(cfg, levels.LevelID(*levelID)); err != nil {

		fmt.Fprintln(os.Stderr, "gokeen-editor:", err)
		os.Exit(1)

	}

}
