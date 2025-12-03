package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"image/png"
	"math/rand"
	"os"
	"time"

	"github.com/fogleman/gg"
	"golang.org/x/image/font/basicfont"
)

var a, b, width, height int
var out, fontPath string

func init() {
	flag.IntVar(&a, "a", 0, "first number")
	flag.IntVar(&b, "b", 0, "second number")

	flag.IntVar(&width, "w", 160, "image width")
	flag.IntVar(&height, "h", 60, "image height")

	flag.StringVar(&out, "out", "base64", "base64 atau png")

	flag.StringVar(&fontPath, "fontpath", "", "path to ttf font")

	flag.Parse()
}

func main() {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	dc := gg.NewContext(width, height)

	setBackgound(dc)

	if fontPath != "" {
		if err := dc.LoadFontFace(fontPath, float64(height/2)); err != nil {
			dc.SetFontFace(basicfont.Face7x13)
		}
	} else {
		dc.SetFontFace(basicfont.Face7x13)
	}

	// init text
	text := fmt.Sprintf("%d  +  %d", a, b)

	// set random text color but still bright
	dc.SetRGB(
		0.7+rng.Float64()*0.5,
		0.7+rng.Float64()*0.5,
		0.7+rng.Float64()*0.5,
	)

	// a bit rotation to make seem like captcha
	// angle := float64(rng.Intn(25) - 12) // between -12 to 12 deg
	angle := float64(rng.Intn(35) - 25) // between -12 to 12 deg
	dc.RotateAbout(gg.Radians(angle), float64(width/2), float64(height/2))

	// write text
	if fontPath == "" {
		scale := float64(height) / 20
		dc.Scale(scale, scale)
		dc.DrawStringAnchored(text,
			(float64(width)/2)/scale,
			(float64(height)/2)/scale,
			0.5, 0.5,
		)
		dc.Identity()
	} else {
		// scale := float64(height) / 20
		// dc.Scale(scale, scale)
		dc.DrawStringAnchored(text,
			float64(width)/2,
			float64(height)/2,
			0.5, 0.5,
		)
		dc.Identity()
	}

	// circle noise
	noiseCircle(dc, rng, 10) // before 40

	// line noise
	noiseLine(dc, rng, 5) // before 20

	switch out {
	case "base64":
		output := outputBase64(dc)
		fmt.Print(output) // output to stdout

	case "png":
		output := outputPng(dc, fmt.Sprintf("math_captcha_%d_%d.png", a, b))
		fmt.Printf("successfully generate : %s", output)

	default:
		fmt.Print("")
	}

}

func setBackgound(dc *gg.Context) {
	// dc.SetRGB(rng.Float64(), rng.Float64(), rng.Float64())
	dc.SetRGB(80, 80, 80)
	// dc.SetRGB(255, 255, 255)
	// dc.SetRGB(178, 190, 195)
	// dc.SetRGB(195, 190, 178)

	// r := 0.7 + rng.Float64()*0.3
	// g := 0.7 + rng.Float64()*0.3
	// bb := 0.7 + rng.Float64()*0.3
	// dc.SetRGB(r, g, bb)

	dc.Clear()
}

func noiseCircle(dc *gg.Context, rng *rand.Rand, loop int) {
	for i := 0; i < loop; i++ {
		dc.SetRGBA(rng.Float64(), rng.Float64(), rng.Float64(), rng.Float64()*0.3)
		x := rng.Float64() * float64(width)
		y := rng.Float64() * float64(height)
		// size := rng.Float64()*8 + 3
		size := rng.Float64()*8 + 9
		dc.DrawCircle(x, y, size)
		dc.Fill()
	}
}

func noiseLine(dc *gg.Context, rng *rand.Rand, loop int) {
	for i := 0; i < loop; i++ {
		dc.SetRGBA(rng.Float64(), rng.Float64(), rng.Float64(), 0.8)
		dc.SetLineWidth(float64(rng.Intn(3) + 1))
		x1 := rng.Float64() * float64(width)
		y1 := rng.Float64() * float64(height)
		x2 := rng.Float64() * float64(width)
		y2 := rng.Float64() * float64(height)
		dc.DrawLine(x1, y1, x2, y2)
		dc.Stroke()
	}
}

func outputBase64(dc *gg.Context) string {
	tmpFile, _ := os.CreateTemp("", "captcha_*.png")
	png.Encode(tmpFile, dc.Image())
	tmpFile.Close()
	// read back to base64
	data, _ := os.ReadFile(tmpFile.Name())
	encoded := base64.StdEncoding.EncodeToString(data)
	os.Remove(tmpFile.Name())
	return encoded
}

func outputPng(dc *gg.Context, filename string) string {
	file, err := os.Create(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	png.Encode(file, dc.Image())
	return filename
}
