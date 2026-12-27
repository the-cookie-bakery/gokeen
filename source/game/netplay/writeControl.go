package netplay

import "encoding/json"
import "io"

func writeControl(w io.Writer, msg controlMessage) error {

	data, err := json.Marshal(msg)
	if err == nil {

		data = append(data, '\n')
		_, err = w.Write(data)
		return err

	} else {
		return err
	}

}
