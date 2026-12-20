package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gokeen/assets"
	"gokeen/levels"
	"gokeen/tools/content/arena"
	"gokeen/tools/content/sfx"
	"gokeen/tools/legacy/gltf"
	"gokeen/tools/legacy/importer"
)

type modelJob struct {
	meshID   string
	category string
	group    string
	dir      string
	baseName string
}

var styleDirs = map[string]string{
	"shared": "common",
	"arena":  "arena",
}

func main() {
	packPath := flag.String("pack", "assets/pack/gokeen.gkp", "asset pack path")
	levelDir := flag.String("levels", "levels/data", "output directory for level JSON")
	sourceDir := flag.String("sources", "assets", "source asset root directory")
	reportPath := flag.String("report", "build/asset-report.json", "asset report path")
	backportPath := flag.String("backport", "levels/backport.json", "backport manifest path")
	force := flag.Bool("force", false, "overwrite existing level JSON")
	flag.Parse()

	if err := run(*packPath, *levelDir, *sourceDir, *reportPath, *backportPath, *force); err != nil {
		fmt.Fprintln(os.Stderr, "asset conversion failed:", err)
		os.Exit(1)
	}
}

func run(packPath, levelDir, sourcesRoot, reportPath, backportPath string, force bool) error {
	_ = backportPath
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
	if err := pack.Validate(); err != nil {
		return err
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		return fmt.Errorf("validate generated pack: %w", err)
	}

	modelJobs := []modelJob{
		{meshID: "shared/mesh/character/keen", category: "character", group: "keen", dir: "characters/keen", baseName: "keen"},
		{meshID: "shared/mesh/enemy/yorp", category: "enemy", group: "yorp", dir: "enemies/yorp", baseName: "yorp"},
		{meshID: "shared/mesh/enemy/garg", category: "enemy", group: "garg", dir: "enemies/garg", baseName: "garg"},
		{meshID: "shared/mesh/item/pogo", category: "item", group: "pogo", dir: "items/pogo", baseName: "pogo"},
		{meshID: "shared/mesh/item/gun", category: "item", group: "gun", dir: "items/gun", baseName: "gun"},
		{meshID: "shared/mesh/item/key", category: "item", group: "key", dir: "items/key", baseName: "key"},
		{meshID: "shared/mesh/item/pizza", category: "item", group: "pizza", dir: "items/pizza", baseName: "pizza"},
		{meshID: "shared/mesh/item/soda", category: "item", group: "soda", dir: "items/soda", baseName: "soda"},
		{meshID: "shared/mesh/prop/exit_sign", category: "prop", group: "exit_sign", dir: "props/exit_sign", baseName: "exit_sign"},
	}

	manifests := make(map[string][]assets.SourceAsset)
	addSource := func(style string, entry assets.SourceAsset) {
		entry.Style = style
		manifests[style] = append(manifests[style], entry)
	}

	// Export model sources into their category/group directories.
	for _, job := range modelJobs {
		root := filepath.Join(sourcesRoot, styleDirs["shared"])
		outDir := filepath.Join(root, filepath.FromSlash(job.dir))
		if _, err := gltf.ExportMeshAt(pack, assets.MeshID(job.meshID), outDir, job.baseName); err != nil {
			return fmt.Errorf("export glTF for %s: %w", job.meshID, err)
		}
		addSource("shared", assets.SourceAsset{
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
