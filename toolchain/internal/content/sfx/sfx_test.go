package sfx

import "gokeen/assets"
import "os"
import "path/filepath"
import "testing"

func TestGeneratedClipsAreValid(t *testing.T) {

	defs := Clips()
	if len(defs) < 35 {
		t.Fatalf("expected full sound set, got %d clips", len(defs))
	}
	seen := make(map[assets.AudioClipID]bool)
	for _, def := range defs {

		if def.ID == "" || seen[def.ID] {
			t.Fatalf("missing or duplicate clip ID %q", def.ID)
		}
		seen[def.ID] = true
		pcm := toPCM(def.Samples)
		if len(pcm) < 100 {
			t.Fatalf("%s: too short", def.ID)
		}
		peak := 0
		for i := 0; i+1 < len(pcm); i += 2 {

			v := int(int16(uint16(pcm[i]) | uint16(pcm[i+1])<<8))
			if v < 0 {
				v = -v
			}
			if v > peak {
				peak = v
			}

		}
		if peak < 3000 || peak > 32767 {
			t.Fatalf("%s: unexpected peak %d", def.ID, peak)
		}

	}
	p := assets.NewPack()
	if err := AddToPack(p); err != nil {
		t.Fatal(err)
	}
	if err := p.Validate(); err != nil {
		t.Fatalf("pack with audio invalid: %v", err)
	}
	if len(p.Audio) != len(defs) {
		t.Fatalf("pack audio count %d want %d", len(p.Audio), len(defs))
	}

}

func TestWriteSources(t *testing.T) {

	dir := t.TempDir()
	assetsList, err := WriteSources(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(assetsList) != len(Clips()) {
		t.Fatalf("source count %d", len(assetsList))
	}
	for _, a := range assetsList {

		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(a.Path)))
		if err != nil {
			t.Fatalf("%s: %v", a.ID, err)
		}
		if info.Size() <= 44 {
			t.Fatalf("%s: WAV has no payload", a.ID)
		}

	}

}
