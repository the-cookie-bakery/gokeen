package main

import "gokeen/toolchain/internal/blenderasset"
import "gokeen/toolchain/internal/content/arena"
import "gokeen/toolchain/internal/content/sfx"
import "context"
import "crypto/sha256"
import "encoding/hex"
import "fmt"
import "gokeen/assets"
import "gokeen/levels"
import "os"
import "path/filepath"
import "sort"
import "strings"
import "time"

func run(pack_path, level_dir, sources_root, raw_root, blender_path, report_path string, is_force bool) error {

	_ = is_force
	if raw_root == "" {
		raw_root = discoverRawRoot(sources_root)
	}
	pack := assets.NewPack()
	if err := loadStyles(sources_root, pack); err == nil {

		raw_manifests := make(map[string][]assets.SourceAsset)
		report := assetReport{}
		blend_files, err := blenderasset.BlendFiles(raw_root)
		if err == nil {

			sort.Strings(blend_files)
			if len(blend_files) != 0 {

				for _, rel := range blend_files {

					path := filepath.Join(raw_root, filepath.FromSlash(rel))
					work, err := os.MkdirTemp("", "gokeen-assetconv-blend-*")
					if err == nil {

						ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
						cap, extract_err := blenderasset.Extract(ctx, blender_path, path, work)
						cancel()
						if extract_err == nil {

							lint_report := blenderasset.Lint(cap)
							if lint_report.HasErrors() == true {

								os.RemoveAll(work)
								return fmt.Errorf("main.Run: Lint %s:%s", path, lint_report.Error())

							}
							manifest, diags := blenderasset.ParseManifest(cap)
							if len(diags) > 0 {

								os.RemoveAll(work)
								return fmt.Errorf("main.Run: Manifest %s: %v", path, diags)

							}
							compiled, compile_err := blenderasset.Compile(cap, work)
							os.RemoveAll(work)
							if compile_err == nil {

								blenderasset.MergeInto(pack, compiled)
								meshID := manifest.MeshID
								if meshID == "" {
									meshID = fmt.Sprintf("%s/mesh/%s/%s", manifest.Style, manifest.Category, manifest.Group)
								}
								mesh, ok := compiled.Meshes[assets.MeshID(meshID)]
								if ok == true {

									raw_manifests[manifest.Style] = append(raw_manifests[manifest.Style], assets.SourceAsset{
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

								} else {
									return fmt.Errorf("main.Run: Asset %s compiled no mesh with id %s", path, meshID)
								}

							} else {
								return fmt.Errorf("main.Run: Compile %s: %w", path, compile_err)
							}

						} else {

							os.RemoveAll(work)
							return fmt.Errorf("main.Run: Extract %s: %w", path, extract_err)

						}

					} else {
						return err
					}

				}

				if err := arena.AddToPack(pack); err == nil {
					if err := sfx.AddToPack(pack); err == nil {
						if err := pack.Validate(); err == nil {

							store, err := assets.NewStore(pack)
							if err == nil {
								if err := arena.WriteLevel(filepath.Join(level_dir, string(arena.LevelID)+".json"), levels.StoreResolver{Store: store}); err == nil {

									audio_sources, err := sfx.WriteSources(filepath.Join(sources_root, styleDirs["shared"]))
									if err == nil {
										if err := writeAudioManifest(sources_root, audio_sources); err == nil {
											if err := writeRawManifests(raw_root, pack, raw_manifests); err == nil {

												pack_data, err := assets.WritePack(pack)
												if err == nil {
													if err := writeFileAtomic(pack_path, pack_data, 0o644); err == nil {

														hash := sha256.Sum256(pack_data)
														hash_path := strings.TrimSuffix(pack_path, filepath.Ext(pack_path)) + ".sha256"
														if err := writeFileAtomic(hash_path, []byte(hex.EncodeToString(hash[:])+"\n"), 0o644); err == nil {

															sort.Slice(report.Assets, func(i, j int) bool { return report.Assets[i].ID < report.Assets[j].ID })
															if err := writeReport(report_path, report); err == nil {

																fmt.Printf("wrote %s (%d bytes, sha256 %s), %d meshes, %d materials, %d textures, %d styles\n",
																	pack_path, len(pack_data), hex.EncodeToString(hash[:]), len(pack.Meshes), len(pack.Materials), len(pack.Textures), len(pack.Styles))
																return nil

															} else {
																return err
															}

														} else {
															return err
														}

													} else {
														return err
													}
												} else {
													return err
												}

											} else {
												return err
											}
										} else {
											return err
										}
									} else {
										return fmt.Errorf("main.Run: Write audio sources: %w", err)
									}

								} else {
									return fmt.Errorf("main.Run: Write arena level: %w", err)
								}
							} else {
								return fmt.Errorf("main.Run: Create pack store: %w", err)
							}

						} else {
							return fmt.Errorf("main.Run: Validate generated pack: %w", err)
						}
					} else {
						return fmt.Errorf("main.Run: Build sound effects: %w", err)
					}
				} else {
					return fmt.Errorf("main.Run: Build arena layout: %w", err)
				}

			} else {
				return fmt.Errorf("main.Run: No raw .blend assets found in %s", raw_root)
			}

		} else {
			return fmt.Errorf("main.Run: Scan raw assets in %s: %w", raw_root, err)
		}

	} else {
		return err
	}

}
