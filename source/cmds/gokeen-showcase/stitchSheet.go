package main

import "image"
import "image/draw"
import "image/png"
import "os"

func stitchSheet(paths []string, out_path string) error {

	images := make([]image.Image, 0, len(paths))
	for _, path := range paths {

		f, err := os.Open(path)
		if err == nil {

			img, _, derr := image.Decode(f)
			f.Close()
			if derr == nil {
				images = append(images, img)
			}

		}

	}
	if len(images) > 0 {

		width := 0
		height := 0
		for _, img := range images {

			b := img.Bounds()
			width += b.Dx()
			if b.Dy() > height {
				height = b.Dy()
			}

		}
		sheet := image.NewRGBA(image.Rect(0, 0, width, height))
		xoff := 0
		for _, img := range images {

			b := img.Bounds()
			draw.Draw(sheet, image.Rect(xoff, 0, xoff+b.Dx(), b.Dy()), img, b.Min, draw.Src)
			xoff += b.Dx()

		}
		f, err := os.Create(out_path)
		if err == nil {

			defer f.Close()
			return png.Encode(f, sheet)

		} else {
			return err
		}

	} else {
		return nil
	}

}
