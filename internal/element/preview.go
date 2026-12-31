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

// Keep the original PNG resolution, including on high-DPI displays.
func capturePreview(ctx context.Context, r Report) (string, error) {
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
	img := image.NewRGBA(src.Bounds())
	draw.Draw(img, img.Bounds(), src, src.Bounds().Min, draw.Src)
	sx, sy := float64(img.Bounds().Dx())/width, float64(img.Bounds().Dy())/height
	box := image.Rect(
		int((r.X-x-r.Width/2)*sx), int((r.Y-y-r.Height/2)*sy),
		int(math.Ceil((r.X-x+r.Width/2)*sx)), int(math.Ceil((r.Y-y+r.Height/2)*sy)),
	).Intersect(img.Bounds())
	border := box.Inset(max(1, int(math.Round(2*sx))))
	for py := range box.Dy() {
		for px := range box.Dx() {
			p := box.Min.Add(image.Pt(px, py))
			if !p.In(border) {
				img.SetRGBA(p.X, p.Y, color.RGBA{0, 120, 212, 255})
			}
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(out.Bytes()), nil
}
