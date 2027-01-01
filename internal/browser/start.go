package browser

import (
	"context"
	"embed"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

const startURL = "chrome://newtab/"

//go:embed start/*
var startFiles embed.FS

func prepareStartPage(profile string, picker bool) (string, error) {
	dir := filepath.Join(profile, "start-extension")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	files, err := startFiles.ReadDir("start")
	if err != nil {
		return "", err
	}
	for _, file := range files {
		if !picker && file.Name() == "resume.js" {
			continue
		}
		data, err := startFiles.ReadFile("start/" + file.Name())
		if err != nil {
			return "", err
		}
		if picker && file.Name() == "manifest.json" {
			var manifest map[string]json.RawMessage
			if err = json.Unmarshal(data, &manifest); err != nil {
				return "", err
			}
			manifest["content_scripts"] = json.RawMessage(`[{"matches":["http://*/*","https://*/*"],"js":["resume.js"],"run_at":"document_start"}]`)
			data, err = json.Marshal(manifest)
			if err != nil {
				return "", err
			}
		}
		if err = os.WriteFile(filepath.Join(dir, file.Name()), data, 0600); err != nil {
			return "", err
		}
	}
	return dir, nil
}

func showStartPage(ctx context.Context) error {
	if _, err := chromedp.Run(ctx, chromedp.Navigate(startURL)); err != nil {
		return err
	}
	if _, err := chromedp.Run(ctx, chromedp.WaitReady(chromedp.CSS("form[role=search] input[name=q]"))); err != nil {
		return err
	}
	_, err := chromedp.Call(ctx, page.ResetNavigationHistory, cdp.Empty{})
	return err
}
