package assets

import "crypto/sha256"
import "encoding/hex"
import "os"
import "strings"
import "testing"

func TestEmbeddedPackMatchesGoldenHash(t *testing.T) {

	data, err := os.ReadFile("pack/gokeen.sha256")
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(EmbeddedPack())
	got := hex.EncodeToString(sum[:])
	if got != strings.TrimSpace(string(data)) {
		t.Fatalf("embedded pack hash %s does not match golden %s", got, strings.TrimSpace(string(data)))
	}

}
