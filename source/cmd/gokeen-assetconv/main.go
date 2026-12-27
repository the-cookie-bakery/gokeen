package main

import (
	"context"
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
	"gokeen/tools/blenderasset"
	"gokeen/tools/content/arena"
	"gokeen/tools/content/sfx"
	"gokeen/tools/legacy/gltf"
	"gokeen/tools/legacy/importer"
)

type modelJob struct {
	style    string
	meshID   string
	category string
	group    string
	dir      string
	baseName string
}

var styleDirs = map[string]string{
	"shared": "common",
	"arena":  "arena",
	"keen1":  "keen1",
}

func main() {
	packPath := flag.String("pack", "assets/pack/gokeen.gkp", "asset pack path")
	levelDir := flag.String("levels", "levels/data", "output directory for level JSON")
	sourceDir := flag.String("sources", "assets", "embedded source asset root directory")
	rawDir := flag.String("raw", "", "raw authored asset root (defaults to <sources>/../../assets)")
	blenderPath := flag.String("blender", "blender", "Blender executable for .blend enemies")
	reportPath := flag.String("report", "build/asset-report.json", "asset report path")
	backportPath := flag.String("backport", "levels/backport.json", "backport manifest path")
	force := flag.Bool("force", false, "overwrite existing level JSON")
	flag.Parse()

	if err := run(*packPath, *levelDir, *sourceDir, *rawDir, *blenderPath, *reportPath, *backportPath, *force); err != nil {
		fmt.Fprintln(os.Stderr, "asset conversion failed:", err)
		os.Exit(1)
	}
}

func run(packPath, levelDir, sourcesRoot, rawRoot, blenderPath, reportPath, backportPath string, force bool) error {
	_ = backportPath
	if rawRoot == "" {
		rawRoot = discoverRawRoot(sourcesRoot)
	}
	packData, err := os.ReadFile(packPath)
	if err != nil {
		return fmt.Errorf("read existing asset pack: %w", err)
	}
	pack, err := assets.ReadPack(packData)
	if err != nil {
		return fmt.Errorf("parse existing asset pack: %w", err)
	}
	if err := arena.AddToPack(pack); err != nil {
		return fmt.Errorf("build arena assets: %w", err)
	}
	if err := sfx.AddToPack(pack); err != nil {
		return fmt.Errorf("build sound effects: %w", err)
	}
	if err := loadStyles(sourcesRoot, pack); err != nil {
		return err
	}
	pruneLegacyEnemies(pack)
	if err := compileRawEnemies(rawRoot, blenderPath, pack); err != nil {
		return err
	}
	if err := pack.Validate(); err != nil {
		return err
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		return fmt.Errorf("validate generated pack: %w", err)
	}

	modelJobs := []modelJob{
		{style: "shared", meshID: "shared/mesh/character/keen", category: "character", group: "keen", dir: "characters/keen", baseName: "keen"},
		{style: "shared", meshID: "shared/mesh/item/pogo", category: "item", group: "pogo", dir: "items/pogo", baseName: "pogo"},
		{style: "shared", meshID: "shared/mesh/item/gun", category: "item", group: "gun", dir: "items/gun", baseName: "gun"},
		{style: "shared", meshID: "shared/mesh/item/key", category: "item", group: "key", dir: "items/key", baseName: "key"},
		{style: "shared", meshID: "shared/mesh/item/pizza", category: "item", group: "pizza", dir: "items/pizza", baseName: "pizza"},
		{style: "shared", meshID: "shared/mesh/item/soda", category: "item", group: "soda", dir: "items/soda", baseName: "soda"},
		{style: "shared", meshID: "shared/mesh/prop/exit_sign", category: "prop", group: "exit_sign", dir: "props/exit_sign", baseName: "exit_sign"},

		{style: "keen1", meshID: "keen1/mesh/block/blue_column_2x2", category: "block", group: "blue-column-2x2", dir: "blocks/blue-column-2x2", baseName: "blue-column-2x2"},
		{style: "keen1", meshID: "keen1/mesh/block/blue_platform", category: "block", group: "blue-platform", dir: "blocks/blue-platform", baseName: "blue-platform"},
		{style: "keen1", meshID: "keen1/mesh/block/level0", category: "block", group: "level0", dir: "blocks/level0", baseName: "level0"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_platform_1a", category: "block", group: "level1-platform-1a", dir: "blocks/level1-platform-1a", baseName: "level1-platform-1a"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_platform_1", category: "block", group: "level1-platform-1", dir: "blocks/level1-platform-1", baseName: "level1-platform-1"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_platform_2", category: "block", group: "level1-platform-2", dir: "blocks/level1-platform-2", baseName: "level1-platform-2"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_platform_3", category: "block", group: "level1-platform-3", dir: "blocks/level1-platform-3", baseName: "level1-platform-3"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_column_pyramid", category: "block", group: "level1-column-pyramid", dir: "blocks/level1-column-pyramid", baseName: "level1-column-pyramid"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_pillar_platform", category: "block", group: "level1-pillar-platform", dir: "blocks/level1-pillar-platform", baseName: "level1-pillar-platform"},
		{style: "keen1", meshID: "keen1/mesh/block/level3_platform_2", category: "block", group: "level3-platform-2", dir: "blocks/level3-platform-2", baseName: "level3-platform-2"},
		{style: "keen1", meshID: "keen1/mesh/block/octpurple_platform_3x3", category: "block", group: "octpurple-platform-3x3", dir: "blocks/octpurple-platform-3x3", baseName: "octpurple-platform-3x3"},
		{style: "keen1", meshID: "keen1/mesh/block/purple_platform", category: "block", group: "purple-platform", dir: "blocks/purple-platform", baseName: "purple-platform"},
		{style: "keen1", meshID: "keen1/mesh/block/round_block_1a", category: "block", group: "round-block-1a", dir: "blocks/round-block-1a", baseName: "round-block-1a"},
		{style: "keen1", meshID: "keen1/mesh/block/round_block_2", category: "block", group: "round-block-2", dir: "blocks/round-block-2", baseName: "round-block-2"},
		{style: "keen1", meshID: "keen1/mesh/block/round_block_exit_1a", category: "block", group: "round-block-exit-1a", dir: "blocks/round-block-exit-1a", baseName: "round-block-exit-1a"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_shoe", category: "block", group: "level1-shoe", dir: "blocks/level1-shoe", baseName: "level1-shoe"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_octpurple", category: "block", group: "level1-octpurple", dir: "blocks/level1-octpurple", baseName: "level1-octpurple"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_exit_blue", category: "block", group: "level1-exit-blue", dir: "blocks/level1-exit-blue", baseName: "level1-exit-blue"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_exit_purple", category: "block", group: "level1-exit-purple", dir: "blocks/level1-exit-purple", baseName: "level1-exit-purple"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_shine1", category: "block", group: "level1-shine1", dir: "blocks/level1-shine1", baseName: "level1-shine1"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_blockblue", category: "block", group: "level1-blockblue", dir: "blocks/level1-blockblue", baseName: "level1-blockblue"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_funkyblue", category: "block", group: "level1-funkyblue", dir: "blocks/level1-funkyblue", baseName: "level1-funkyblue"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_pillar", category: "block", group: "level1-pillar", dir: "blocks/level1-pillar", baseName: "level1-pillar"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_redtile", category: "block", group: "level1-redtile", dir: "blocks/level1-redtile", baseName: "level1-redtile"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_funkyred", category: "block", group: "level1-funkyred", dir: "blocks/level1-funkyred", baseName: "level1-funkyred"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_purple1", category: "block", group: "level1-purple1", dir: "blocks/level1-purple1", baseName: "level1-purple1"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_water", category: "block", group: "level1-water", dir: "blocks/level1-water", baseName: "level1-water"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_shinepurple2", category: "block", group: "level1-shinepurple2", dir: "blocks/level1-shinepurple2", baseName: "level1-shinepurple2"},
		{style: "keen1", meshID: "keen1/mesh/block/level1_mars1a", category: "block", group: "level1-mars1a", dir: "blocks/level1-mars1a", baseName: "level1-mars1a"},
		{style: "keen1", meshID: "keen1/mesh/special/exit", category: "special", group: "exit", dir: "specials/exit", baseName: "exit"},
	}

	manifests := make(map[string][]assets.SourceAsset)
	addSource := func(style string, entry assets.SourceAsset) {
		entry.Style = style
		manifests[style] = append(manifests[style], entry)
	}

	// Export model sources into their category/group directories.
	for _, job := range modelJobs {
		root := filepath.Join(sourcesRoot, styleDirs[job.style])
		outDir := filepath.Join(root, filepath.FromSlash(job.dir))
		if _, err := gltf.ExportMeshAt(pack, assets.MeshID(job.meshID), outDir, job.baseName); err != nil {
			return fmt.Errorf("export glTF for %s: %w", job.meshID, err)
		}
		addSource(job.style, assets.SourceAsset{
			ID: job.meshID, Kind: "mesh", Category: job.category, Group: job.group,
			Path: job.dir + "/" + job.baseName + ".gltf", MeshID: job.meshID,
		})
	}
	// Export split arena block/prop sources.
	arenaRoot := filepath.Join(sourcesRoot, styleDirs["arena"])
	for _, asset := range arena.VisualAssets() {
		outDir := filepath.Join(arenaRoot, asset.Dir, asset.Name)
		if _, err := gltf.ExportMeshAt(pack, asset.MeshID, outDir, asset.Name); err != nil {
			return fmt.Errorf("export glTF for arena asset %s: %w", asset.Name, err)
		}
		addSource("arena", assets.SourceAsset{
			ID: string(asset.MeshID), Kind: "mesh", Category: asset.Category, Group: asset.Name,
			Path: asset.Dir + "/" + asset.Name + "/" + asset.Name + ".gltf", MeshID: string(asset.MeshID),
		})
	}
	if err := arena.WriteLevel(filepath.Join(levelDir, string(arena.LevelID)+".json"), levels.StoreResolver{Store: store}); err != nil {
		return fmt.Errorf("write arena level: %w", err)
	}
	// Audio sources live under common alongside their matching asset groups.
	audioSources, err := sfx.WriteSources(filepath.Join(sourcesRoot, styleDirs["shared"]))
	if err != nil {
		return fmt.Errorf("write audio sources: %w", err)
	}
	for _, src := range audioSources {
		addSource(src.Style, src)
	}
	packData, err = assets.WritePack(pack)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(packPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(packPath, packData, 0o644); err != nil {
		return err
	}
	if err := writeReport(reportPath, pack, manifests, sourcesRoot); err != nil {
		return err
	}
	if err := writeStyleManifests(sourcesRoot, pack, manifests); err != nil {
		return err
	}
	fmt.Printf("wrote %s (%d bytes), %d meshes, %d materials, %d textures, %d styles\n",
		packPath, len(packData), len(pack.Meshes), len(pack.Materials), len(pack.Textures), len(pack.Styles))
	return nil
}

// discoverRawRoot finds the repository root by walking up from the embedded
// source tree, then returns its raw assets folder. This keeps build scripts
// independent of parent-directory relative paths.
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

// pruneLegacyEnemies removes old generated records for enemies that are now
// authored exclusively as raw .blend files. The pack is rebuilt incrementally
// from the previous pack, so records that are no longer generated must be
// deleted explicitly.
func pruneLegacyEnemies(pack *assets.Pack) {
	delete(pack.Meshes, "shared/mesh/enemy/yorp_skinned")
	assetsWithBlend := []string{"yorp", "garg", "vorticon"}
	for id := range pack.Materials {
		for _, asset := range assetsWithBlend {
			if strings.HasPrefix(string(id), "shared/material/enemy/"+asset+"_") {
				delete(pack.Materials, id)
			}
		}
	}
	for id := range pack.Textures {
		s := string(id)
		if strings.HasPrefix(s, "shared/texture/enemy/npc_yorp") || strings.HasPrefix(s, "shared/texture/enemy/npc_garg2") {
			delete(pack.Textures, id)
			continue
		}
		for _, asset := range assetsWithBlend {
			if strings.HasPrefix(s, "shared/texture/enemy/"+asset+"_") {
				delete(pack.Textures, id)
			}
		}
	}
	for id := range pack.Meshes {
		for _, asset := range assetsWithBlend {
			if strings.HasPrefix(string(id), "shared/mesh/enemy/"+asset) {
				delete(pack.Meshes, id)
			}
		}
	}
	// Some legacy helper materials (for example the old .3ds template
	// materials) are unreferenced by meshes but still point at the old enemy
	// textures. Remove any unreferenced material with a missing texture.
	usedMaterial := make(map[assets.MaterialID]bool)
	for _, mesh := range pack.Meshes {
		for _, sub := range mesh.Submeshes {
			usedMaterial[sub.Material] = true
		}
	}
	for id, mat := range pack.Materials {
		if usedMaterial[id] {
			continue
		}
		missing := false
		for _, layer := range mat.Layers {
			if layer.Texture == "" {
				continue
			}
			if _, ok := pack.Textures[layer.Texture]; !ok {
				missing = true
				break
			}
		}
		if missing {
			delete(pack.Materials, id)
		}
	}
}

// compileRawEnemies reads the authored .blend files from the raw asset tree
// and compiles them directly into runtime pack records. No glTF or loose
// texture files are generated in the embedded source tree.
func compileRawEnemies(rawRoot, blenderPath string, pack *assets.Pack) error {
	enemyRoot := filepath.Join(rawRoot, "enemies")
	files, err := blenderasset.BlendFiles(enemyRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("scan raw enemies in %s: %w", enemyRoot, err)
	}
	for _, rel := range files {
		path := filepath.Join(enemyRoot, filepath.FromSlash(rel))
		work, err := os.MkdirTemp("", "gokeen-assetconv-blend-*")
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		cap, err := blenderasset.Extract(ctx, blenderPath, path, work)
		cancel()
		if err != nil {
			os.RemoveAll(work)
			return fmt.Errorf("extract %s: %w", path, err)
		}
		report := blenderasset.Lint(cap)
		if report.HasErrors() {
			os.RemoveAll(work)
			return fmt.Errorf("lint %s:%s", path, report.Error())
		}
		compiled, err := blenderasset.Compile(cap, work)
		os.RemoveAll(work)
		if err != nil {
			return fmt.Errorf("compile %s: %w", path, err)
		}
		blenderasset.MergeInto(pack, compiled)
		fmt.Printf("compiled blend enemy %s (%d meshes, %d clips)\n", cap.Asset, len(compiled.Meshes), len(compiled.Clips))
	}
	return nil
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

func writeStyleManifests(sourcesRoot string, pack *assets.Pack, manifests map[string][]assets.SourceAsset) error {
	styleIDs := make([]string, 0, len(pack.Styles))
	for id := range pack.Styles {
		styleIDs = append(styleIDs, string(id))
	}
	sort.Strings(styleIDs)
	for _, style := range styleIDs {
		assetsList := manifests[style]
		if assetsList == nil {
			assetsList = []assets.SourceAsset{}
		}
		sort.Slice(assetsList, func(i, j int) bool { return assetsList[i].ID < assetsList[j].ID })
		manifest := assets.SourceManifest{
			FormatVersion: assets.SourceManifestVersion,
			Style:         style,
			Assets:        assetsList,
		}
		data, err := manifest.Marshal()
		if err != nil {
			return err
		}
		dirName, ok := styleDirs[style]
		if !ok {
			return fmt.Errorf("style %q has no source directory mapping", style)
		}
		dir := filepath.Join(sourcesRoot, dirName)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "assets.json"), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func writeReport(path string, pack *assets.Pack, manifests map[string][]assets.SourceAsset, sourcesRoot string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	report := importer.Report{}
	styleIDs := make([]string, 0, len(manifests))
	for id := range manifests {
		styleIDs = append(styleIDs, id)
	}
	sort.Strings(styleIDs)
	for _, style := range styleIDs {
		items := append([]assets.SourceAsset(nil), manifests[style]...)
		sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
		for _, src := range items {
			if src.Kind != "mesh" {
				continue
			}
			mesh, ok := pack.Meshes[assets.MeshID(src.MeshID)]
			if !ok {
				continue
			}
			dirName := styleDirs[style]
			report.Assets = append(report.Assets, importer.AssetReport{
				ID:        src.ID,
				Source:    filepath.ToSlash(filepath.Join(dirName, filepath.FromSlash(src.Path))),
				Meshes:    1,
				Vertices:  len(mesh.Vertices),
				Triangles: len(mesh.Indices) / 3,
				Materials: len(mesh.Submeshes),
			})
		}
	}
	_ = sourcesRoot
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}
