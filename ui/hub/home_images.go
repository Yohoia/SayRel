package hub

import (
	"embed"
	"fmt"

	"github.com/egoist/mygo/ui"
)

// Typeless home and banner backgrounds, converted from WebP to PNG for mygo.

// Source asset: assets/CctUgWqj.png
//
//go:embed assets/home-background-light.png
var homeBackgroundLight []byte

// Source asset: assets/DWOE8C79.png
//
//go:embed assets/home-background-dark.png
var homeBackgroundDark []byte

var homeImages = loadHomeImages()

func loadHomeImages() map[string]ui.ImageSource {
	out := make(map[string]ui.ImageSource)
	for key, data := range map[string][]byte{
		"home-light": homeBackgroundLight,
		"home-dark":  homeBackgroundDark,
	} {
		src, err := ui.DecodeImage(data)
		if err != nil {
			panic(fmt.Sprintf("hub: decode %s background: %v", key, err))
		}
		out[key] = src
	}
	return out
}

//go:embed assets/tour-*.webp assets/tour-translate.svg
var tourAssets embed.FS
var tourImages = func() map[string]ui.ImageSource {
	images := map[string]ui.ImageSource{}
	for _, key := range []string{"dictate", "translate", "ask"} {
		raw, err := tourAssets.ReadFile("assets/tour-" + key + ".webp")
		if err != nil {
			panic(err)
		}
		src, err := ui.DecodeImage(raw)
		if err != nil {
			panic(err)
		}
		images[key] = src
	}
	return images
}()
var tourTranslateIcon = func() *ui.SVG {
	raw, err := tourAssets.ReadFile("assets/tour-translate.svg")
	if err != nil {
		panic(err)
	}
	return ui.MustParseSVG(raw)
}()

// Lo (DyuUATRn.js:2772): the translation-target preview background.
//
//go:embed assets/settings-translation.webp
var translationPreviewData []byte
var translationPreviewImage = func() ui.ImageSource {
	image, err := ui.DecodeImage(translationPreviewData)
	if err != nil {
		panic(err)
	}
	return image
}()
