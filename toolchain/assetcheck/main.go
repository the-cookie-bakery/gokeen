package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gokeen/assets"
	"gokeen/levels"
	"gokeen/toolchain/internal/blenderasset"
)

func main() {
	packPath := flag.String("pack", "assets/pack/gokeen.gkp", "asset pack to verify")
	levelDir := flag.String("levels", "levels/data", "level JSON directory")
	sourceDir := flag.String("sources", "assets", "embedded source asset root directory")
	rawDir := flag.String("raw", "", "raw authored asset root (defaults to repository assets/)")
	flag.Parse()
	if err := run(*packPath, *levelDir, *sourceDir, *rawDir); err != nil {
		fmt.Fprintln(os.Stderr, "asset check failed:", err)
		os.Exit(1)
	}
}

func run(packPath, levelDir, sourcesRoot, rawRoot string) error {
	if rawRoot == "" {
		rawRoot = discoverRawRoot(sourcesRoot)
	}
	packData, err := os.ReadFile(packPath)
	if err != nil {
		return err
	}
	if err := verifyGoldenHash(packPath, packData); err != nil {
		return err
	}
	pack, err := assets.ReadPack(packData)
	if err != nil {
		return fmt.Errorf("read pack: %w", err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		return fmt.Errorf("validate pack: %w", err)
	}
	fmt.Printf("pack: %d meshes, %d materials, %d textures, %d skeletons, %d clips, %d styles\n",
		len(pack.Meshes), len(pack.Materials), len(pack.Textures), len(pack.Skeletons), len(pack.Clips), len(pack.Styles))

	styleDirs := make(map[assets.StyleID]string)
	for _, entry := range sortedDirEntries(sourcesRoot) {
		if !entry.IsDir() || entry.Name() == "pack" || entry.Name() == "manifests" {
			continue
		}
		dir := filepath.Join(sourcesRoot, entry.Name())
		if _, err := os.Stat(filepath.Join(dir, "style.json")); err != nil {
			continue
		}
		style, err := assets.LoadStyleFile(filepath.Join(dir, "style.json"))
		if err != nil {
			return err
		}
		if _, ok := pack.Styles[style.ID]; !ok {
			return fmt.Errorf("pack is missing style %q", style.ID)
		}
		styleDirs[style.ID] = dir
		if err := checkNoGeneratedMirrors(dir); err != nil {
			return err
		}
	}
	if len(styleDirs) == 0 {
		return fmt.Errorf("no style source directories found in %s", sourcesRoot)
	}
	for id := range pack.Styles {
		if _, ok := styleDirs[id]; !ok {
			return fmt.Errorf("pack style %q has no source style directory", id)
		}
	}

	manifestDir := filepath.Join(rawRoot, "manifests")
	manifestEntries, err := os.ReadDir(manifestDir)
	if err != nil {
		return fmt.Errorf("read raw manifests: %w", err)
	}
	seenRaw := make(map[string]bool)
	seenAssetIDs := make(map[string]bool)
	rawAssets := 0
	manifestStyles := make(map[string]bool)
	for _, entry := range manifestEntries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(manifestDir, entry.Name()))
		if err != nil {
			return err
		}
		manifest, err := assets.LoadSourceManifest(data)
		if err != nil {
			return fmt.Errorf("raw manifest %s: %w", entry.Name(), err)
		}
		if _, ok := styleDirs[assets.StyleID(manifest.Style)]; !ok {
			return fmt.Errorf("raw manifest %s references unknown style %q", entry.Name(), manifest.Style)
		}
		manifestStyles[manifest.Style] = true
		for _, asset := range manifest.Assets {
			if seenAssetIDs[asset.ID] {
				return fmt.Errorf("duplicate source asset id %q", asset.ID)
			}
			seenAssetIDs[asset.ID] = true
			if filepath.Ext(asset.Path) != ".blend" {
				return fmt.Errorf("source asset %q path %q must be a .blend file", asset.ID, asset.Path)
			}
			fullPath := filepath.Join(rawRoot, filepath.FromSlash(asset.Path))
			rel, err := filepath.Rel(rawRoot, fullPath)
			if err != nil || strings.HasPrefix(rel, "..") {
				return fmt.Errorf("source asset %q escapes raw asset root", asset.ID)
			}
			info, err := os.Stat(fullPath)
			if err != nil {
				return fmt.Errorf("source asset %q: %w", asset.ID, err)
			}
			if info.Size() == 0 {
				return fmt.Errorf("source asset %q is empty", asset.ID)
			}
			if err := verifyBlendHeader(fullPath); err != nil {
				return fmt.Errorf("source asset %q: %w", asset.ID, err)
			}
			meshID := asset.MeshID
			if meshID == "" {
				meshID = asset.ID
			}
			if _, ok := pack.Meshes[assets.MeshID(meshID)]; !ok {
				return fmt.Errorf("source manifest references missing mesh %q", meshID)
			}
			seenRaw[filepath.ToSlash(rel)] = true
			rawAssets++
		}
	}
	for style := range pack.Styles {
		if !manifestStyles[string(style)] {
			return fmt.Errorf("style %q has no raw source manifest", style)
		}
	}
	blendFiles, err := blenderasset.BlendFiles(rawRoot)
	if err != nil {
		return fmt.Errorf("scan raw assets: %w", err)
	}
	for _, rel := range blendFiles {
		if !seenRaw[rel] {
			return fmt.Errorf("raw .blend source %q is not listed in any source manifest", rel)
		}
	}
	fmt.Printf("raw assets: %d .blend files, %d manifests\n", rawAssets, len(manifestEntries))

	audioAssets := 0
	audioManifestPath := filepath.Join(sourcesRoot, "common", "assets.json")
	if data, err := os.ReadFile(audioManifestPath); err == nil {
		manifest, err := assets.LoadSourceManifest(data)
		if err != nil {
			return fmt.Errorf("audio source manifest: %w", err)
		}
		for _, asset := range manifest.Assets {
			fullPath := filepath.Join(sourcesRoot, "common", filepath.FromSlash(asset.Path))
			if _, err := os.Stat(fullPath); err != nil {
				return fmt.Errorf("source asset %q: %w", asset.ID, err)
			}
			if asset.Kind == "audio" {
				if _, ok := pack.Audio[assets.AudioClipID(asset.ID)]; !ok {
					return fmt.Errorf("source manifest references missing audio clip %q", asset.ID)
				}
				audioAssets++
			}
		}
	}
	if audioAssets == 0 {
		return fmt.Errorf("no generated audio sources found")
	}
	fmt.Printf("audio sources: %d WAV files\n", audioAssets)

	if err := checkLevels(levelDir, store); err != nil {
		return err
	}
	fmt.Printf("verified %d raw assets and %d audio sources\n", rawAssets, audioAssets)
	return nil
}

func checkLevels(levelDir string, store *assets.Store) error {
	entries, err := os.ReadDir(levelDir)
	if err != nil {
		return err
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	if len(names) == 0 {
		return fmt.Errorf("no levels found in %s", levelDir)
	}
	verified := 0
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(levelDir, name))
		if err != nil {
			return err
		}
		lvl, err := levels.Load(data, levels.StoreResolver{Store: store}, levels.BuiltinRegistry())
		if err != nil {
			return fmt.Errorf("level %s: %w", name, err)
		}
		if err := levels.ValidateMeshesOnGrid(lvl, store); err != nil {
			return fmt.Errorf("level %s: %w", lvl.ID, err)
		}
		fmt.Printf("level: %s style=%s geometry=%d entities=%d\n", lvl.ID, lvl.Style, len(lvl.Geometry), len(lvl.Entities))
		verified++
	}
	if verified == 0 {
		return fmt.Errorf("no levels verified")
	}
	return nil
}

func verifyGoldenHash(packPath string, packData []byte) error {
	hashPath := strings.TrimSuffix(packPath, filepath.Ext(packPath)) + ".sha256"
	data, err := os.ReadFile(hashPath)
	if err != nil {
		return fmt.Errorf("read golden pack hash %s: %w", hashPath, err)
	}
	want := strings.TrimSpace(string(data))
	sum := sha256.Sum256(packData)
	got := hex.EncodeToString(sum[:])
	if got != want {
		return fmt.Errorf("pack hash %s does not match golden %s", got, want)
	}
	return nil
}

func verifyBlendHeader(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var header [7]byte
	if _, err := f.Read(header[:]); err != nil {
		return fmt.Errorf("read header: %w", err)
	}
	if string(header[:]) == "BLENDER" || (header[0] == 0x28 && header[1] == 0xb5 && header[2] == 0x2f && header[3] == 0xfd) {
		return nil
	}
	return fmt.Errorf("invalid .blend header %q", string(header[:]))
}

func checkNoGeneratedMirrors(styleDir string) error {
	return filepath.Walk(styleDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if info.Name() == "textures" {
				return fmt.Errorf("generated texture mirror directory is not allowed: %s", path)
			}
			return nil
		}
		switch strings.ToLower(filepath.Ext(info.Name())) {
		case ".gltf", ".glb", ".bin", ".png":
			return fmt.Errorf("generated asset mirror is not allowed under source assets: %s", path)
		}
		return nil
	})
}

func sortedDirEntries(root string) []os.DirEntry {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	return entries
}

func discoverRawRoot(sourcesRoot string) string {
	dir, err := filepath.Abs(sourcesRoot)
	if err == nil {
		for {
			if _, statErr := os.Stat(filepath.Join(dir, ".git")); statErr == nil {
				return filepath.Join(dir, "assets")
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return "assets"
}
