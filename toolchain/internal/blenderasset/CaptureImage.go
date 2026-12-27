package blenderasset

type CaptureImage struct {
	Packed     bool   `json:"packed"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	File       string `json:"file,omitempty"`
	FileFormat string `json:"file_format,omitempty"`
	Colorspace string `json:"colorspace,omitempty"`
	Size       int    `json:"size"`
	Source     string `json:"source,omitempty"`
}
