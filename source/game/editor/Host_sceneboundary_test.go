package editor_test

import "os/exec"
import "strings"
import "testing"

func TestReusablePresentationAndScenesDoNotImportShell(t *testing.T) {

	cmd := exec.Command("go", "list", "-f", "{{.ImportPath}} {{join .Imports \" \"}}", "./game/editor", "./game/presentation/...", "./game/scenes/...")
	cmd.Dir = "../.."
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list reusable packages: %v\n%s", err, string(output))
	}
	forbidden := []string{"gokeen/game/shell", "gokeen/cmds/"}
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {

		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		package_path := fields[0]
		for _, dependency := range fields[1:] {
			for _, prefix := range forbidden {
				if dependency == prefix || strings.HasPrefix(dependency, prefix) {
					t.Fatalf("reusable package %s must not import %s", package_path, dependency)
				}
			}
		}

	}

}
