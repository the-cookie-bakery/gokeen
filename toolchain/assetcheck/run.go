package main

import "gokeen/assets"
import "gokeen/toolchain/internal/blenderasset"
import "fmt"
import "os"
import "path/filepath"
import "sort"
import "strings"

func run(pack_path, level_dir, sources_root, raw_root string) error {

	if raw_root == "" {
		raw_root = discoverRawRoot(sources_root)
	}
	pack_data, err := os.ReadFile(pack_path)
	if err == nil {
		if err := verifyGoldenHash(pack_path, pack_data); err == nil {

			pack, err := assets.ReadPack(pack_data)
			if err == nil {

				store, err := assets.NewStore(pack)
				if err == nil {

					fmt.Printf("pack: %d meshes, %d materials, %d textures, %d skeletons, %d clips, %d styles\n",
						len(pack.Meshes), len(pack.Materials), len(pack.Textures), len(pack.Skeletons), len(pack.Clips), len(pack.Styles))

					style_dirs := make(map[assets.StyleID]string)
					for _, entry := range sortedDirEntries(sources_root) {

						if entry.IsDir() == false || entry.Name() == "pack" || entry.Name() == "manifests" {
							continue
						}
						dir := filepath.Join(sources_root, entry.Name())
						if _, err := os.Stat(filepath.Join(dir, "style.json")); err == nil {

							style, err := assets.LoadStyleFile(filepath.Join(dir, "style.json"))
							if err == nil {
								if _, ok := pack.Styles[style.ID]; ok == false {
									return fmt.Errorf("main.Run: Pack is missing style %q", style.ID)
								} else {

									style_dirs[style.ID] = dir
									if err := checkNoGeneratedMirrors(dir); err != nil {
										return err
									}

								}
							} else {
								return err
							}

						} else {
							continue
						}

					}
					if len(style_dirs) != 0 {

						for id := range pack.Styles {
							if _, ok := style_dirs[id]; ok == false {
								return fmt.Errorf("main.Run: Pack style %q has no source style directory", id)
							}
						}

						var manifest_paths []string
						for style := range pack.Styles {

							if pack_dir, ok := rawPackDirs[string(style)]; ok == true {
								manifest_paths = append(manifest_paths, filepath.Join(raw_root, pack_dir, "manifest.json"))
							}

						}
						sort.Strings(manifest_paths)
						if len(manifest_paths) != 0 {

							seen_raw := make(map[string]bool)
							seen_asset_i_ds := make(map[string]bool)
							raw_assets := 0
							raw_fonts := 0
							manifest_styles := make(map[string]bool)
							for _, manifest_path := range manifest_paths {

								data, err := os.ReadFile(manifest_path)
								if err == nil {

									manifest, err := assets.LoadSourceManifest(data)
									if err == nil {
										if _, ok := style_dirs[assets.StyleID(manifest.Style)]; ok == false {
											return fmt.Errorf("main.Run: Raw manifest %s references unknown style %q", manifest_path, manifest.Style)
										} else {

											manifest_styles[manifest.Style] = true
											for _, asset := range manifest.Assets {

												if seen_asset_i_ds[asset.ID] == false {

													seen_asset_i_ds[asset.ID] = true
													full_path := filepath.Join(raw_root, filepath.FromSlash(asset.Path))
													rel, err := filepath.Rel(raw_root, full_path)
													if err == nil && strings.HasPrefix(rel, "..") == false {

														pack_dir := rawPackDirs[manifest.Style]
														if strings.HasPrefix(filepath.ToSlash(rel), pack_dir+"/") == false {
															return fmt.Errorf("main.Run: Source asset %q is outside raw asset pack %q", asset.ID, pack_dir)
														}
														if filepath.Ext(asset.Path) == ".blend" {

															info, stat_err := os.Stat(full_path)
															if stat_err == nil {

																if info.Size() == 0 {
																	return fmt.Errorf("main.Run: Source asset %q is empty", asset.ID)
																} else if blend_err := verifyBlendHeader(full_path); blend_err == nil {

																	meshID := asset.MeshID
																	if meshID == "" {
																		meshID = asset.ID
																	}
																	if _, ok := pack.Meshes[assets.MeshID(meshID)]; ok == true {

																		seen_raw[filepath.ToSlash(rel)] = true
																		raw_assets++

																	} else {
																		return fmt.Errorf("main.Run: Source manifest references missing mesh %q", meshID)
																	}

																} else {
																	return fmt.Errorf("main.Run: Source asset %q: %w", asset.ID, blend_err)
																}

															} else {
																return fmt.Errorf("main.Run: Source asset %q: %w", asset.ID, stat_err)
															}

														} else if asset.Kind == "font" && (strings.EqualFold(filepath.Ext(asset.Path), ".otf") || strings.EqualFold(filepath.Ext(asset.Path), ".ttf")) {

															info, stat_err := os.Stat(full_path)
															if stat_err == nil {

																if info.Size() == 0 {
																	return fmt.Errorf("main.Run: Source asset %q is empty", asset.ID)
																} else {

																	dir := filepath.Dir(full_path)
																	missing := ""
																	for _, companion := range []string{"license.txt", "readme.txt"} {

																		ci, ce := os.Stat(filepath.Join(dir, companion))
																		if ce != nil || ci.Size() == 0 {

																			missing = companion
																			break

																		}

																	}
																	if missing == "" {

																		seen_raw[filepath.ToSlash(rel)] = true
																		raw_fonts++

																	} else {
																		return fmt.Errorf("main.Run: Font source asset %q is missing non-empty %s", asset.ID, missing)
																	}

																}

															} else {
																return fmt.Errorf("main.Run: Source asset %q: %w", asset.ID, stat_err)
															}

														} else {
															return fmt.Errorf("main.Run: Source asset %q path %q must be a .blend file (or an .otf/.ttf font with kind font)", asset.ID, asset.Path)
														}

													} else {
														return fmt.Errorf("main.Run: Source asset %q escapes raw asset root", asset.ID)
													}

												} else {
													return fmt.Errorf("main.Run: Duplicate source asset id %q", asset.ID)
												}

											}

										}
									} else {
										return fmt.Errorf("main.Run: Raw manifest %s: %w", manifest_path, err)
									}

								} else {
									return err
								}

							}
							for style := range pack.Styles {
								if manifest_styles[string(style)] == false {
									return fmt.Errorf("main.Run: Style %q has no raw source manifest", style)
								}
							}
							blend_files, err := blenderasset.BlendFiles(raw_root)
							if err == nil {

								for _, rel := range blend_files {
									if seen_raw[rel] == false {
										return fmt.Errorf("main.Run: Raw .blend source %q is not listed in any source manifest", rel)
									}
								}
								fmt.Printf("raw assets: %d .blend files, %d font files, %d manifests\n", raw_assets, raw_fonts, len(manifest_paths))

								audio_assets := 0
								audio_manifest_path := filepath.Join(sources_root, "common", "assets.json")
								if data, err := os.ReadFile(audio_manifest_path); err == nil {

									manifest, err := assets.LoadSourceManifest(data)
									if err == nil {
										for _, asset := range manifest.Assets {

											full_path := filepath.Join(sources_root, "common", filepath.FromSlash(asset.Path))
											if _, err := os.Stat(full_path); err == nil {
												if asset.Kind == "audio" {

													if _, ok := pack.Audio[assets.AudioClipID(asset.ID)]; ok == true {
														audio_assets++
													} else {
														return fmt.Errorf("main.Run: Source manifest references missing audio clip %q", asset.ID)
													}

												}
											} else {
												return fmt.Errorf("main.Run: Source asset %q: %w", asset.ID, err)
											}

										}
									} else {
										return fmt.Errorf("main.Run: Audio source manifest: %w", err)
									}

								}
								if audio_assets != 0 {

									fmt.Printf("audio sources: %d WAV files\n", audio_assets)

									if err := checkLevels(level_dir, store); err == nil {

										fmt.Printf("verified %d raw assets and %d audio sources\n", raw_assets, audio_assets)
										return nil

									} else {
										return err
									}

								} else {
									return fmt.Errorf("main.Run: No generated audio sources found")
								}

							} else {
								return fmt.Errorf("main.Run: Scan raw assets: %w", err)
							}

						} else {
							return fmt.Errorf("main.Run: Read raw manifests: %w", err)
						}

					} else {
						return fmt.Errorf("main.Run: No style source directories found in %s", sources_root)
					}

				} else {
					return fmt.Errorf("main.Run: Validate pack: %w", err)
				}

			} else {
				return fmt.Errorf("main.Run: Read pack: %w", err)
			}

		} else {
			return err
		}
	} else {
		return err
	}

}
