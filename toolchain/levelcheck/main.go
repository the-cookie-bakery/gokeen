package main

import "flag"
import "fmt"
import "gokeen/assets"
import "gokeen/levels"
import "os"
import "path/filepath"
import "sort"

func main() {

	pack_path := flag.String("pack", "assets/pack/gokeen.gkp", "asset pack referenced by levels")
	level_dir := flag.String("levels", "levels/data", "level JSON directory")
	flag.Parse()
	result := run(*pack_path, *level_dir)
	if result != nil {

		fmt.Fprintln(os.Stderr, "level check failed:", result)
		os.Exit(1)

	}

}

func run(pack_path, level_dir string) error {

	pack_data, read_err := os.ReadFile(pack_path)
	if read_err == nil {

		pack, pack_err := assets.ReadPack(pack_data)
		if pack_err == nil {

			store, store_err := assets.NewStore(pack)
			if store_err == nil {

				entries, entries_err := os.ReadDir(level_dir)
				if entries_err == nil {

					names := make([]string, 0, len(entries))
					for _, de := range entries {

						if de.IsDir() == false && filepath.Ext(de.Name()) == ".json" {

							names = append(names, de.Name())
						}
					}

					sort.Strings(names)
					checked := make(map[string]bool)
					count := 0
					var check_err error
					for _, name := range names {

						data, file_err := os.ReadFile(filepath.Join(level_dir, name))
						if file_err == nil {

							lvl, load_err := levels.Load(data, levels.StoreResolver{Store: store}, levels.BuiltinRegistry())
							if load_err == nil {

								if checked[string(lvl.ID)] == true {

									check_err = fmt.Errorf("levelcheck.Run: Duplicate level id %q", lvl.ID)
									break

								}

								grid_err := levels.ValidateMeshesOnGrid(lvl, store)
								if grid_err == nil {

									fmt.Printf("%s: playable (%d geometry, %d entities, %d tiles)\n", lvl.ID, len(lvl.Geometry), len(lvl.Entities), len(lvl.Tiles))
									checked[string(lvl.ID)] = true
									count++

								} else {

									check_err = fmt.Errorf("levelcheck.Run: Validating level %s: %w", lvl.ID, grid_err)
									break

								}

							} else {

								check_err = fmt.Errorf("levelcheck.Run: Loading level %s: %w", name, load_err)
								break

							}

						} else {

							check_err = file_err
							break

						}

					}

					if check_err == nil {

						if count == 0 {

							return fmt.Errorf("levelcheck.Run: No levels checked in %s", level_dir)
						} else {

							fmt.Printf("checked %d levels from %s\n", count, level_dir)
							return nil

						}
					} else {

						return check_err
					}

				} else {

					return entries_err
				}

			} else {

				return fmt.Errorf("levelcheck.Run: Building asset store: %w", store_err)
			}

		} else {

			return fmt.Errorf("levelcheck.Run: Reading asset pack: %w", pack_err)
		}

	} else {

		return read_err
	}

}
