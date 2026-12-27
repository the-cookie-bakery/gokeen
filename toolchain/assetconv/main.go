package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gokeen/assets"
	"gokeen/levels"
	"gokeen/toolchain/internal/blenderasset"
	"gokeen/toolchain/internal/content/arena"
	"gokeen/toolchain/internal/content/sfx"
)

var styleDirs = map[string]string{
	"shared": "common",
	"arena":  "arena",
	"keen1":  "keen1",
}

type reportAsset struct {
	ID        string `json:"id"`
	Source    string `json:"source"`
	Meshes    int    `json:"meshes"`
	Vertices  int    `json:"vertices"`
	Triangles int    `json:"triangles"`
	Materials int    `json:"materials"`
	Textures  int    `json:"textures"`
}

type assetReport struct {
	Assets []reportAsset `json:"assets"`
}

func main() {
	packPath := flag.String("pack", "assets/pack/gokeen.gkp", "asset pack path")
	levelDir := flag.String("levels", "levels/data", "output directory for level JSON")
	sourceDir := flag.String("sources", "assets", "embedded source asset root directory")
	rawDir := flag.String("raw", "", "raw authored asset root (defaults to <sources>/../../assets)")
	blenderPath := flag.String("blender", "blender", "Blender executable for .blend assets")
	reportPath := flag.String("report", "build/asset-report.json", "asset report path")
	force := flag.Bool("force", false, "overwrite existing generated files")
	flag.Parse()

	if err := run(*packPath, *levelDir, *sourceDir, *rawDir, *blenderPath, *reportPath, *force); err != nil {
		fmt.Fprintln(os.Stderr, "asset conversion failed:", err)
		os.Exit(1)
	}
}

func run(packPath, levelDir, sourcesRoot, rawRoot, blenderPath, reportPath string, force bool) error {
	_ = force
	if rawRoot == "" {
		rawRoot = discoverRawRoot(sourcesRoot)
	}
	pack := assets.NewPack()
	if err := loadStyles(sourcesRoot, pack); err != nil {
		return err
	}
	rawManifests := make(map[string][]assets.SourceAsset)
	report := assetReport{}
	blendFiles, err := blenderasset.BlendFiles(rawRoot)
	if err != nil {
		return fmt.Errorf("scan raw assets in %s: %w", rawRoot, err)
	}
	sort.Strings(blendFiles)
	if len(blendFiles) == 0 {
		return fmt.Errorf("no raw .blend assets found in %s", rawRoot)
	}
	for _, rel := range blendFiles {
		path := filepath.Join(rawRoot, filepath.FromSlash(rel))
		work, err := os.MkdirTemp("", "gokeen-assetconv-blend-*")
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		cap, extractErr := blenderasset.Extract(ctx, blenderPath, path, work)
		cancel()
		if extractErr != nil {
			os.RemoveAll(work)
			return fmt.Errorf("extract %s: %w", path, extractErr)
		}
		lintReport := blenderasset.Lint(cap)
		if lintReport.HasErrors() {
			os.RemoveAll(work)
			return fmt.Errorf("lint %s:%s", path, lintReport.Error())
		}
		manifest, diags := blenderasset.ParseManifest(cap)
		if len(diags) > 0 {
			os.RemoveAll(work)
			return fmt.Errorf("manifest %s: %v", path, diags)
		}
		compiled, compileErr := blenderasset.Compile(cap, work)
		os.RemoveAll(work)
		if compileErr != nil {
			return fmt.Errorf("compile %s: %w", path, compileErr)
		}
		blenderasset.MergeInto(pack, compiled)
		meshID := manifest.MeshID
		if meshID == "" {
			meshID = fmt.Sprintf("%s/mesh/%s/%s", manifest.Style, manifest.Category, manifest.Group)
		}
		mesh, ok := compiled.Meshes[assets.MeshID(meshID)]
		if !ok {
			return fmt.Errorf("asset %s compiled no mesh with id %s", path, meshID)
		}
		rawManifests[manifest.Style] = append(rawManifests[manifest.Style], assets.SourceAsset{
			ID: meshID, Kind: "mesh", Style: manifest.Style, Category: manifest.Category,
			Group: manifest.Group, Path: filepath.ToSlash(rel), MeshID: meshID,
		})
		report.Assets = append(report.Assets, reportAsset{
			ID: meshID, Source: filepath.ToSlash(rel), Meshes: 1,
			Vertices: len(mesh.Vertices), Triangles: len(mesh.Indices) / 3,
			Materials: len(mesh.Submeshes), Textures: len(compiled.Textures),
		})
		fmt.Printf("compiled blend %s (%d verts, %d tris, %d clips)\n",
			rel, len(mesh.Vertices), len(mesh.Indices)/3, len(compiled.Clips))
	}

	if err := arena.AddToPack(pack); err != nil {
		return fmt.Errorf("build arena layout: %w", err)
	}
	if err := sfx.AddToPack(pack); err != nil {
		return fmt.Errorf("build sound effects: %w", err)
	}
	if err := pack.Validate(); err != nil {
		return fmt.Errorf("validate generated pack: %w", err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		return fmt.Errorf("create pack store: %w", err)
	}
	if err := arena.WriteLevel(filepath.Join(levelDir, string(arena.LevelID)+".json"), levels.StoreResolver{Store: store}); err != nil {
		return fmt.Errorf("write arena level: %w", err)
	}
	audioSources, err := sfx.WriteSources(filepath.Join(sourcesRoot, styleDirs["shared"]))
	if err != nil {
		return fmt.Errorf("write audio sources: %w", err)
	}
	if err := writeAudioManifest(sourcesRoot, audioSources); err != nil {
		return err
	}
	if err := writeRawManifests(rawRoot, pack, rawManifests); err != nil {
		return err
	}
	packData, err := assets.WritePack(pack)
	if err != nil {
		return err
	}
	if err := writeFileAtomic(packPath, packData, 0o644); err != nil {
		return err
	}
	hash := sha256.Sum256(packData)
	hashPath := strings.TrimSuffix(packPath, filepath.Ext(packPath)) + ".sha256"
	if err := writeFileAtomic(hashPath, []byte(hex.EncodeToString(hash[:])+"\n"), 0o644); err != nil {
		return err
	}
	sort.Slice(report.Assets, func(i, j int) bool { return report.Assets[i].ID < report.Assets[j].ID })
	if err := writeReport(reportPath, report); err != nil {
		return err
	}
	fmt.Printf("wrote %s (%d bytes, sha256 %s), %d meshes, %d materials, %d textures, %d styles\n",
		packPath, len(packData), hex.EncodeToString(hash[:]), len(pack.Meshes), len(pack.Materials), len(pack.Textures), len(pack.Styles))
	return nil
}

// discoverRawRoot finds the repository root by walking up from the embedded
// source tree, then returns its raw assets folder.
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

func loadStyles(sourcesRoot string, pack *assets.Pack) error {
	found := 0
	for styleID, dir := range styleDirs {
		stylePath := filepath.Join(sourcesRoot, dir, "style.json")
		style, err := assets.LoadStyleFile(stylePath)
		if err != nil {
			return err
		}
		if string(style.ID) != styleID {
			return fmt.Errorf("style directory %q declares id %q", dir, style.ID)
		}
		pack.Styles[style.ID] = *style
		found++
	}
	if found == 0 {
		return fmt.Errorf("no styles found in %s", sourcesRoot)
	}
	return nil
}

func writeRawManifests(rawRoot string, pack *assets.Pack, manifests map[string][]assets.SourceAsset) error {
	styleIDs := make([]string, 0, len(pack.Styles))
	for id := range pack.Styles {
		styleIDs = append(styleIDs, string(id))
	}
	sort.Strings(styleIDs)
	dir := filepath.Join(rawRoot, "manifests")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, style := range styleIDs {
		list := manifests[style]
		if list == nil {
			list = []assets.SourceAsset{}
		}
		sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
		manifest := assets.SourceManifest{
			FormatVersion: assets.SourceManifestVersion,
			Style:         style,
			Assets:        list,
		}
		data, err := manifest.Marshal()
		if err != nil {
			return err
		}
		if err := writeFileAtomic(filepath.Join(dir, style+".json"), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func writeAudioManifest(sourcesRoot string, audioSources []assets.SourceAsset) error {
	list := append([]assets.SourceAsset(nil), audioSources...)
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	manifest := assets.SourceManifest{
		FormatVersion: assets.SourceManifestVersion,
		Style:         "shared",
		Assets:        list,
	}
	data, err := manifest.Marshal()
	if err != nil {
		return err
	}
	dir := filepath.Join(sourcesRoot, styleDirs["shared"])
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(dir, "assets.json"), data, 0o644)
}

func writeReport(path string, report assetReport) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writeFileAtomic(path, data, 0o644)
}

func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
