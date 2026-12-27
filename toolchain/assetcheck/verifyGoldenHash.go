package main

import "crypto/sha256"
import "encoding/hex"
import "fmt"
import "os"
import "path/filepath"
import "strings"

func verifyGoldenHash(pack_path string, pack_data []byte) error {

	hash_path := strings.TrimSuffix(pack_path, filepath.Ext(pack_path)) + ".sha256"
	data, err := os.ReadFile(hash_path)
	if err == nil {

		want := strings.TrimSpace(string(data))
		sum := sha256.Sum256(pack_data)
		got := hex.EncodeToString(sum[:])
		if got == want {
			return nil
		} else {
			return fmt.Errorf("main.VerifyGoldenHash: Pack hash %s does not match golden %s", got, want)
		}

	} else {
		return fmt.Errorf("main.VerifyGoldenHash: Read golden pack hash %s: %w", hash_path, err)
	}

}
