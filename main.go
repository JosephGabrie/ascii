package main

import (
	"fmt"
	"golang.org/x/image/draw"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png" // Good practice to include in case you pass a PNG
	"log"
	"os"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	if len(os.Args) < 2 {
		log.Fatalln("Image path is required. usee go run main.go imgPath")
	}
	imgPath := os.Args[1]

	f, err := os.Open(imgPath)
	if err != nil {
		log.Fatalln("Couldn't open file:", err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		log.Fatalln("Couldn't decode image:", err)
	}

	targetWidth := 100

	origBounds := img.Bounds()
	origWidth := origBounds.Max.X - origBounds.Min.X
	origHeight := origBounds.Max.Y - origBounds.Min.Y

	ratio := float64(origHeight) / float64(origWidth)
	targetHeight := int(float64(targetWidth) * ratio)

	resizedImg := image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))

	draw.BiLinear.Scale(resizedImg, resizedImg.Rect, img, origBounds, draw.Over, nil)
	asciiChars := []rune("@%#*+=-:.")
	paletteLength := len(asciiChars)

	bounds := resizedImg.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixel := resizedImg.At(x, y)

			grayPixel := color.GrayModel.Convert(pixel).(color.Gray)
			brightness := int(grayPixel.Y)

			index := (brightness*(paletteLength) - 1) / 255

			char := string(asciiChars[index])
			fmt.Print(char, char)
		}
		fmt.Println()
	}
}
