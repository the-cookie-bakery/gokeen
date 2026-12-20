package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gokeen/assets"
	"gokeen/levels"
	"gokeen/tools/legacy/gltf"
	"gokeen/tools/legacy/verify"
)

func main() {
	packPath := flag.String("pack", "assets/pack/gokeen.gkp", "asset pack to verify")
	levelDir := flag.String("levels", "levels/data", "level JSON directory")
	backportPath := flag.String("backport", "levels/backport.json", "backport manifest")
	sourceDir := flag.String("sources", "assets", "source asset root directory")
	flag.Parse()

	if err := run(*packPath, *levelDir, *backportPath, *sourceDir); err != nil {
		fmt.Fprintln(os.Stderr, "asset check failed:", err)
		os.Exit(1)
	}
}

func run(packPath, levelDir, backportPath, sourcesRoot string) error {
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
		return fmt.Errorf("validate pack: %w", err)
	}
	fmt.Printf("pack: %d meshes, %d materials, %d textures, %d skeletons, %d clips, %d styles\n",
		len(pack.Meshes), len(pack.Materials), len(pack.Textures), len(pack.Skeletons), len(pack.Clips), len(pack.Styles))

	entries, err := os.ReadDir(sourcesRoot)
	if err != nil {
		return err
	}
	var styleDirs []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(sourcesRoot, entry.Name())
		if _, err := os.Stat(filepath.Join(dir, "style.json")); err == nil {
			styleDirs = append(styleDirs, dir)
		}
	}
	sort.Strings(styleDirs)
	if len(styleDirs) == 0 {
		return fmt.Errorf("no source asset categories found in %s", sourcesRoot)
	}
	seenStyles := make(map[assets.StyleID]bool)
	totalAssets := 0
	seenAssetIDs := make(map[string]bool)
	for _, styleDir := range styleDirs {
		name := filepath.Base(styleDir)
		style, err := assets.LoadStyleFile(filepath.Join(styleDir, "style.json"))
		if err != nil {
			return err
		}
		if _, ok := pack.Styles[style.ID]; !ok {
			return fmt.Errorf("pack is missing style %q", style.ID)
		}
		seenStyles[style.ID] = true
		manifestData, err := os.ReadFile(filepath.Join(styleDir, "assets.json"))
		if err != nil {
			return fmt.Errorf("style %s: %w", style.ID, err)
		}
		manifest, err := assets.LoadSourceManifest(manifestData)
		if err != nil {
			return fmt.Errorf("style %s: %w", style.ID, err)
		}
		if manifest.Style != string(style.ID) {
			return fmt.Errorf("style %s manifest declares style %q", style.ID, manifest.Style)
		}
		for _, asset := range manifest.Assets {
			if seenAssetIDs[asset.ID] {
				return fmt.Errorf("duplicate source asset id %q across categories", asset.ID)
			}
			seenAssetIDs[asset.ID] = true
			fullPath := filepath.Join(styleDir, filepath.FromSlash(asset.Path))
			rel, err := filepath.Rel(styleDir, fullPath)
			if err != nil || strings.HasPrefix(rel, "..") {
				return fmt.Errorf("source asset %q escapes source category %s", asset.ID, name)
			}
			if _, err := os.Stat(fullPath); err != nil {
				return fmt.Errorf("source asset %q: %w", asset.ID, err)
			}
			switch asset.Kind {
			case "mesh":
				if _, ok := pack.Meshes[assets.MeshID(asset.ID)]; !ok {
					return fmt.Errorf("source manifest references missing mesh %q", asset.ID)
				}
				base := filepath.Base(filepath.Dir(asset.Path))
				if filepath.Base(asset.Path) != base+".gltf" {
					return fmt.Errorf("source asset %q gltf filename must be %q", asset.ID, base+".gltf")
				}
				if err := checkSourceGLTFTextures(fullPath, base); err != nil {
					return fmt.Errorf("source asset %q: %w", asset.ID, err)
				}
			case "audio":
				if _, ok := pack.Audio[assets.AudioClipID(asset.ID)]; !ok {
					return fmt.Errorf("source manifest references missing audio clip %q", asset.ID)
				}
			}
			totalAssets++
		}
	}
	for id := range pack.Styles {
		if !seenStyles[id] {
			return fmt.Errorf("pack style %q has no source asset category directory", id)
		}
	}
	fmt.Printf("categories: %d, source assets: %d\n", len(styleDirs), totalAssets)

	var gltfs []string
	for _, styleDir := range styleDirs {
		if err := filepath.Walk(styleDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() && strings.HasSuffix(strings.ToLower(info.Name()), ".gltf") {
				gltfs = append(gltfs, path)
			}
			return nil
		}); err != nil {
			return err
		}
	}
	if len(gltfs) == 0 {
		return fmt.Errorf("no glTF source files found in %s", sourcesRoot)
	}
	sort.Strings(gltfs)
	totalVerts, totalTris := 0, 0
	for _, path := range gltfs {
		rep, err := verify.VerifyGLTF(path)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		fmt.Printf("gltf: %s vertices=%d triangles=%d primitives=%d\n", strings.TrimPrefix(path, sourcesRoot+string(os.PathSeparator)), rep.Vertices, rep.Triangles, rep.Primitives)
		totalVerts += rep.Vertices
		totalTris += rep.Triangles
	}
	if totalVerts == 0 || totalTris == 0 {
		return fmt.Errorf("glTF sources contain no geometry")
	}

	manifestData, err := os.ReadFile(backportPath)
	if err != nil {
		return err
	}
	backport, err := levels.LoadBackport(manifestData)
	if err != nil {
		return err
	}
	verifiedLevels := 0
	for _, entry := range backport.Levels {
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
		fmt.Printf("level: %s (%s) style=%s geometry=%d entities=%d\n", lvl.ID, entry.Status, lvl.Style, len(lvl.Geometry), len(lvl.Entities))
		verifiedLevels++
	}
	if verifiedLevels == 0 {
		return fmt.Errorf("no levels verified")
	}
	_ = levelDir
	fmt.Printf("verified %d levels, %d glTF files, %d vertices, %d triangles\n", verifiedLevels, len(gltfs), totalVerts, totalTris)
	return nil
}

func checkSourceGLTFTextures(gltfPath, baseName string) error {
	data, err := os.ReadFile(gltfPath)
	if err != nil {
		return err
	}
	var doc gltf.Document
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("parse glTF: %w", err)
	}
	if len(doc.Buffers) != 1 || doc.Buffers[0].URI != baseName+".bin" {
		return fmt.Errorf("buffer URI must be %q", baseName+".bin")
	}
	expected := make(map[string]bool, len(doc.Images))
	for i, img := range doc.Images {
		want := fmt.Sprintf("textures/%s%d.png", baseName, i+1)
		if img.URI != want {
			return fmt.Errorf("image %d URI %q, want %q", i, img.URI, want)
		}
		expected[fmt.Sprintf("%s%d.png", baseName, i+1)] = true
	}
	entries, err := os.ReadDir(filepath.Join(filepath.Dir(gltfPath), "textures"))
	if err != nil {
		if os.IsNotExist(err) && len(doc.Images) == 0 {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !expected[entry.Name()] {
			return fmt.Errorf("unexpected texture file %q", entry.Name())
		}
	}
	return nil
}
