package engine_test

import "os/exec"
import "strings"
import "testing"

func TestEngine_ImportBoundary(t *testing.T) {

	cmd := exec.Command("go", "list", "-f", "{{.ImportPath}} {{join .Imports \" \"}}", "./...")
	cmd.Dir = "."
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list engine packages: %v\n%s", err, string(output))
	}
	forbidden := []string{
		"gokeen/assets",
		"gokeen/levels",
		"gokeen/game/",
		"gokeen/cmds/",
		"gokeen/toolchain",
	}
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {

		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		package_path := fields[0]
		for _, dependency := range fields[1:] {
			for _, prefix := range forbidden {
				if dependency == prefix || strings.HasPrefix(dependency, prefix) {
					t.Fatalf("engine package %s must not import %s", package_path, dependency)
				}
			}
		}

	}

}

func TestContent_ImportBoundary(t *testing.T) {

	cmd := exec.Command("go", "list", "-f", "{{.ImportPath}} {{join .Imports \" \"}}", "./assets", "./levels")
	cmd.Dir = ".."
	output, err := cmd.CombinedOutput()
	if err != nil {

		t.Fatalf("go list content packages: %v\n%s", err, string(output))
	}
	forbidden := []string{
		"gokeen/game/",
		"gokeen/cmds/",
		"gokeen/toolchain",
	}
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {

		fields := strings.Fields(line)
		if len(fields) == 0 {

			continue
		}
		package_path := fields[0]
		for _, dependency := range fields[1:] {

			for _, prefix := range forbidden {

				if dependency == prefix || strings.HasPrefix(dependency, prefix) {

					t.Fatalf("content package %s must not import %s", package_path, dependency)
				}
			}
		}

	}

}

func TestGame_ImportBoundary(t *testing.T) {

	cmd := exec.Command("go", "list", "-f", "{{.ImportPath}} {{join .Imports \" \"}}", "./game/...")
	cmd.Dir = ".."
	output, err := cmd.CombinedOutput()
	if err != nil {

		t.Fatalf("go list game packages: %v\n%s", err, string(output))
	}
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {

		fields := strings.Fields(line)
		if len(fields) == 0 {

			continue
		}
		package_path := fields[0]
		if package_path == "gokeen/game/shell" {

			continue
		}
		for _, dependency := range fields[1:] {

			if dependency == "gokeen/game/shell" || strings.HasPrefix(dependency, "gokeen/game/shell/") || strings.HasPrefix(dependency, "gokeen/cmds/") {

				t.Fatalf("reusable game package %s must not import %s", package_path, dependency)
			}
		}

	}

}
