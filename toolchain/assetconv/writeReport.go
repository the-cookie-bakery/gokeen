package main

import "encoding/json"
import "os"
import "path/filepath"

func writeReport(path string, report assetReport) error {

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err == nil {

		data, err := json.MarshalIndent(report, "", "\t")
		if err == nil {

			data = append(data, '\n')
			return writeFileAtomic(path, data, 0o644)

		} else {
			return err
		}

	} else {
		return err
	}

}
