package element

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// Only a coarse colour map and target outline leave the backend. Never retain raw pixels.
func maskedPreview(ctx context.Context, f *frame, r Report) (string, error) {
	var sensitive bool
	if err := f.call(f.ctx, "", `function(){
   const n=locator.node
   const privateFields='input,textarea,select,[contenteditable],img,video,canvas,[autocomplete],[type=password]'
   return !n?.isConnected || !!n.closest(privateFields) || !!n.querySelector(privateFields)
 }`, nil, &sensitive); err != nil {
		return "", err
	}
	metrics, err := chromedp.Call(ctx, page.GetLayoutMetrics, cdp.Empty{})
	if err != nil || metrics.CSSVisualViewport == nil {
		return "", errors.New("无法读取页面视口")
	}
	v := metrics.CSSVisualViewport
	width, height := min(320., v.ClientWidth), min(144., v.ClientHeight)
	x, y := max(0., min(r.X-width/2, v.ClientWidth-width)), max(0., min(r.Y-height/2, v.ClientHeight-height))
	clip := &page.Viewport{X: v.PageX + x, Y: v.PageY + y, Width: width, Height: height, Scale: 1}
	shot, err := chromedp.Call(ctx, page.CaptureScreenshot, page.CaptureScreenshotParams{Format: "png", Clip: clip})
	if err != nil {
		return "", err
	}
	src, err := png.Decode(bytes.NewReader(shot.Data))
	if err != nil {
		return "", err
	}
	img := image.NewRGBA(image.Rect(0, 0, int(width), int(height)))
	for py := 0; py < int(height); py += 12 {
		for px := 0; px < int(width); px += 12 {
			var red, green, blue, count uint32
			tile := image.Rect(px, py, px+12, py+12).Intersect(img.Bounds())
			for j := tile.Min.Y; j < tile.Max.Y; j++ {
				for i := tile.Min.X; i < tile.Max.X; i++ {
					a, b, c, _ := src.At(i*src.Bounds().Dx()/int(width), j*src.Bounds().Dy()/int(height)).RGBA()
					red += a
					green += b
					blue += c
					count++
				}
			}
			fill := color.RGBA{uint8(red / count >> 8), uint8(green / count >> 8), uint8(blue / count >> 8), 255}
			draw.Draw(img, tile, image.NewUniform(fill), image.Point{}, draw.Src)
		}
	}
	box := image.Rect(int(r.X-x-r.Width/2), int(r.Y-y-r.Height/2), int(math.Ceil(r.X-x+r.Width/2)), int(math.Ceil(r.Y-y+r.Height/2))).Intersect(img.Bounds())
	if sensitive {
		draw.Draw(img, box, image.NewUniform(color.RGBA{223, 228, 236, 255}), image.Point{}, draw.Src)
	}
	for p := range box.Dx() {
		for q := range box.Dy() {
			pt := image.Pt(box.Min.X+p, box.Min.Y+q)
			if !pt.In(box.Inset(2)) {
				img.SetRGBA(pt.X, pt.Y, color.RGBA{0, 120, 212, 255})
			}
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(out.Bytes()), nil
}
