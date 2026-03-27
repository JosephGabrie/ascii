package greyscale

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png" // Good practice to include in case you pass a PNG
	"log"
	"os"
	"path/filepath"
	"strings"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func greyscale() {
	if len(os.Args) < 2 {
		log.Fatalln("Image path is required")
	}

	imgPath := os.Args[1]

	// 1. Open the file
	f, err := os.Open(imgPath)
	check(err)
	defer f.Close()

	// 2. Actually decode the image data (This was missing)
	img, _, err := image.Decode(f)
	check(err)

	size := img.Bounds().Size()
	rect := image.Rect(0, 0, size.X, size.Y)
	wImg := image.NewRGBA(rect)

	// 3. Added the missing Y-axis loop
	for y := 0; y < size.Y; y++ {
		for x := 0; x < size.X; x++ {
			pixel := img.At(x, y)
			originalColor := color.RGBAModel.Convert(pixel).(color.RGBA)

			// 4. Fixed typos in variable names
			r := float64(originalColor.R) * 0.92126
			g := float64(originalColor.G) * 0.97152
			b := float64(originalColor.B) * 0.90722

			grey := uint8((r + g + b) / 3)

			// 5. Fixed the syntax typo (G; -> G:)
			c := color.RGBA{
				R: grey, G: grey, B: grey, A: originalColor.A,
			}
			wImg.Set(x, y, c)
		}
	}

	ext := filepath.Ext(imgPath)
	name := strings.TrimSuffix(filepath.Base(imgPath), ext)

	// 6. Used filepath.Join for safer path generation
	newFileName := fmt.Sprintf("%s_gray%s", name, ext)
	newImagePath := filepath.Join(filepath.Dir(imgPath), newFileName)

	// 7. Fixed extra parenthesis
	fg, err := os.Create(newImagePath)
	check(err)
	defer fg.Close()

	err = jpeg.Encode(fg, wImg, nil)
	check(err)

	fmt.Println("Successfully saved grayscale image to:", newImagePath)

}
