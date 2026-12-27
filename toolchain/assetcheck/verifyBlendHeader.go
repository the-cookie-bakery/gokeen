package main

import "fmt"
import "os"

func verifyBlendHeader(path string) error {

	f, err := os.Open(path)
	if err == nil {

		defer f.Close()
		var header [7]byte
		if _, err := f.Read(header[:]); err == nil {
			if string(header[:]) == "BLENDER" || (header[0] == 0x28 && header[1] == 0xb5 && header[2] == 0x2f && header[3] == 0xfd) {
				return nil
			} else {
				return fmt.Errorf("main.VerifyBlendHeader: Invalid .blend header %q", string(header[:]))
			}
		} else {
			return fmt.Errorf("main.VerifyBlendHeader: Read header: %w", err)
		}

	} else {
		return err
	}

}
