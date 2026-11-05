package hub

import (
	"embed"
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/providers"
)

// Typeless home-page use-case logos. SVG assets are copied from the shipped
// renderer; the WebP logos were converted to PNG with macOS sips so mygo can
// decode them.
//
//go:embed assets/gmail.svg
var gmailSVG []byte

//go:embed assets/google_docs.svg
var googleDocsSVG []byte

//go:embed assets/gemini.svg
var geminiSVG []byte

//go:embed assets/chatgpt.svg
var chatGPTSVG []byte

var chatGPTIcon = ui.MustParseSVG(chatGPTSVG)

// Exact ly1/ny1 stat glyphs from Typeless 2.10.0 (DGFxDefo.js and
// DgIickWL.mjs), kept separate from the older shared icon collection.
//
//go:embed assets/home-stat-*.svg
var homeStatSVGs embed.FS

var homeStatIcons = loadHomeStatIcons()

//go:embed assets/settings-*.svg assets/provider-*.svg assets/preset-*.svg
var supplementalSVGs embed.FS

func init() {
	for _, name := range []string{"language", "hotkeys", "system", "audio", "chevron-down"} {
		data, err := supplementalSVGs.ReadFile("assets/settings-" + name + ".svg")
		if err != nil {
			panic(err)
		}
		referenceIcons[name] = ui.MustParseSVG(data)
	}
	// So's reset (WB, DGFxDefo.js) and clear (MUI Close Fc, mB0jywdG.js).
	// Translation targets: Do edit, Oo trash and pn's open-dropdown close.
	for name, file := range map[string]string{"shortcut-reset": "reset", "shortcut-clear": "close", "target-edit": "edit", "target-trash": "trash", "target-close": "close-small", "check-circle": "check-circle", "mic-chevron": "chevron-right", "expand-more": "expand-more", "expand-less": "expand-less"} {
		data, err := supplementalSVGs.ReadFile("assets/settings-" + file + ".svg")
		if err != nil {
			panic(err)
		}
		referenceIcons[name] = ui.MustParseSVG(data)
	}
}

var providerLogos = func() map[string]ui.ImageSource {
	out := map[string]ui.ImageSource{}
	for key, name := range map[string]string{"asr-aliyun_qwen": "qwen", "llm-deepseek": "deepseek"} {
		data, err := supplementalSVGs.ReadFile("assets/provider-" + name + ".svg")
		if err != nil {
			panic(err)
		}
		src, err := ui.DecodeImage(data)
		if err != nil {
			panic(err)
		}
		out[key] = src
	}
	return out
}()

var allProviderLogos = func() map[string]ui.ImageSource {
	out := map[string]ui.ImageSource{}
	for _, preset := range providers.Presets {
		data, err := supplementalSVGs.ReadFile("assets/preset-" + preset.ID + ".svg")
		if err != nil {
			panic(err)
		}
		src, err := ui.DecodeImage(data)
		if err != nil {
			panic(err)
		}
		out[preset.ID] = src
	}
	return out
}()

func loadHomeStatIcons() map[string]*ui.SVG {
	out := make(map[string]*ui.SVG)
	for _, name := range []string{"clock", "mic", "bolt", "hourglass", "personal"} {
		data, err := homeStatSVGs.ReadFile("assets/home-stat-" + name + ".svg")
		if err != nil {
			panic(err)
		}
		out[name] = ui.MustParseSVG(data)
	}
	return out
}

//go:embed assets/claude.png
var claudePNG []byte

//go:embed assets/slack.png
var slackPNG []byte

//go:embed assets/whatsapp.png
var whatsappPNG []byte

//go:embed assets/notion.png
var notionPNG []byte

//go:embed assets/line.png
var linePNG []byte

var useCaseIcons = loadUseCaseIcons()

func loadUseCaseIcons() map[string]ui.ImageSource {
	out := make(map[string]ui.ImageSource)
	for key, data := range map[string][]byte{
		"gmail":      gmailSVG,
		"googleDocs": googleDocsSVG,
		"gemini":     geminiSVG,
		"chatgpt":    chatGPTSVG,
		"claude":     claudePNG,
		"slack":      slackPNG,
		"whatsapp":   whatsappPNG,
		"notion":     notionPNG,
		"line":       linePNG,
	} {
		src, err := ui.DecodeImage(data)
		if err != nil {
			panic(fmt.Sprintf("hub: decode %s logo: %v", key, err))
		}
		out[key] = src
	}
	return out
}
