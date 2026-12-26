package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"gokeen/assets"
	"gokeen/levels"
)

func main() {
	packPath := flag.String("pack", "assets/pack/gokeen.gkp", "asset pack referenced by levels")
	levelDir := flag.String("levels", "levels/data", "level JSON directory")
	backportPath := flag.String("backport", "levels/backport.json", "backport manifest")
	flag.Parse()

	if err := run(*packPath, *levelDir, *backportPath); err != nil {
		fmt.Fprintln(os.Stderr, "level check failed:", err)
		os.Exit(1)
	}
}

func run(packPath, levelDir, backportPath string) error {
	packData, err := os.ReadFile(packPath)
	if err != nil {
		return err
	}
	pack, err := assets.ReadPack(packData)
	if err != nil {
		return fmt.Errorf("read pack: %w", err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		return err
	}
	manifestData, err := os.ReadFile(backportPath)
	if err != nil {
		return err
	}
	manifest, err := levels.LoadBackport(manifestData)
	if err != nil {
		return err
	}
	count := 0
	checked := make(map[string]bool)
	for _, entry := range manifest.Levels {
		if entry.Status == levels.BackportMissingSource {
			continue
		}
		path := filepath.Join(filepath.Dir(backportPath), filepath.FromSlash(entry.JSONPath))
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("level %s: %w", entry.ID, err)
		}
		lvl, err := levels.Load(data, levels.StoreResolver{Store: store}, levels.BuiltinRegistry())
		if err != nil {
			return fmt.Errorf("level %s: %w", entry.ID, err)
		}
		if lvl.ID != entry.ID {
			return fmt.Errorf("manifest id %q does not match JSON id %q", entry.ID, lvl.ID)
		}
		if err := levels.ValidateMeshesOnGrid(lvl, store); err != nil {
			return fmt.Errorf("level %s: %w", entry.ID, err)
		}
		fmt.Printf("%s: %s (%d geometry, %d entities)\n", entry.ID, entry.Status, len(lvl.Geometry), len(lvl.Entities))
		checked[string(entry.ID)] = true
		count++
	}
	// Also validate every editable level in the level directory (arena and
	// feature test levels are not necessarily listed in the backport manifest).
	if entries, err := os.ReadDir(levelDir); err == nil {
		for _, de := range entries {
			if de.IsDir() || filepath.Ext(de.Name()) != ".json" {
				continue
			}
			data, err := os.ReadFile(filepath.Join(levelDir, de.Name()))
			if err != nil {
				return err
			}
			lvl, err := levels.Load(data, levels.StoreResolver{Store: store}, levels.BuiltinRegistry())
			if err != nil {
				return fmt.Errorf("level %s: %w", de.Name(), err)
			}
			if checked[string(lvl.ID)] {
				continue
			}
			if err := levels.ValidateMeshesOnGrid(lvl, store); err != nil {
				return fmt.Errorf("level %s: %w", lvl.ID, err)
			}
			fmt.Printf("%s: playable (%d geometry, %d entities, %d tiles)\n", lvl.ID, len(lvl.Geometry), len(lvl.Entities), len(lvl.Tiles))
			checked[string(lvl.ID)] = true
			count++
		}
	}
	if count == 0 {
		return fmt.Errorf("no levels checked")
	}
	fmt.Printf("checked %d levels from %s\n", count, levelDir)
	return nil
}
