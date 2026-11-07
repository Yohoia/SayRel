package hub

import (
	"os"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSettingsUseAnchoredDropdowns(t *testing.T) {
	a := NewApp()
	a.SetSettings(SettingsView{Language: "zh-CN", Appearance: AppearanceSystem, TranslationTargets: []string{"en"}})
	a.SetOnChange(func(SettingsView) error { return nil })
	a.OpenMenu(MenuSettings)
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click("界面语言: 简体中文（中国大陆）")
	if a.languageDialog != "" {
		t.Fatal("interface language opened a second dialog")
	}
	save(t, os.Getenv("SAYREL_SHOTS"), "interface-dropdown", tt)
	tt.Type("not-a-language")
	tt.Frame()
	if !tt.HasText("没有选项") {
		t.Fatal("language search did not filter choices")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !a.modalOpen || a.settings.Language != "zh-CN" {
		t.Fatal("Escape changed the choice or closed Settings")
	}
	click("翻译目标: 英语")
	if a.languageDialog != "translation" {
		t.Fatal("translation targets must retain their original modal")
	}
	for _, language := range []struct{ query, native, code string }{{"Japanese", "日本語", "ja"}, {"German", "Deutsch", "de"}} {
		click("翻译目标: 添加另一种语言")
		tt.Type(language.query)
		tt.Frame()
		save(t, os.Getenv("SAYREL_SHOTS"), "translation-dropdown-"+language.code, tt)
		click(language.native)
		if !slices.Contains(a.settings.TranslationTargets, language.code) {
			t.Fatalf("target not saved: %v", a.settings.TranslationTargets)
		}
	}
	click("翻译目标: 添加另一种语言")
	if a.addingTranslationTarget || len(a.settings.TranslationTargets) != 3 {
		t.Fatal("three-target limit not enforced")
	}
	save(t, os.Getenv("SAYREL_SHOTS"), "translation-targets", tt)
	// The list rows sit left of their remove buttons; the preview above
	// shows the same names, so locate the rows by their buttons.
	from, _ := tt.Find("移除 日语")
	to, _ := tt.Find("移除 英语")
	tt.Press(from.X-200, from.Y+15)
	tt.Move(from.X-200, from.Y+27)
	tt.Move(to.X-200, to.Y+15)
	tt.Release(to.X-200, to.Y+15)
	tt.Frame()
	if a.settings.TranslationTargets[0] != "ja" {
		t.Fatalf("drag did not reorder targets: %v", a.settings.TranslationTargets)
	}
	remove, _ := tt.Find("移除 德语")
	tt.Move(remove.X+10, remove.Y+10)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	click("移除 德语")
	if slices.Contains(a.settings.TranslationTargets, "de") {
		t.Fatal("hovered remove action did not save")
	}
	click("关闭")
	click("选择语言变体")
	click("英语: 英语（美国）")
	save(t, os.Getenv("SAYREL_SHOTS"), "variant-dropdown", tt)
	click("英语（英国）")
	if !slices.Contains(a.settings.PreferredLanguages, "en-GB") {
		t.Fatal("variant not saved")
	}
	tt.SetSize(750, 520)
	tt.Frame()
	tt.Scroll(500, 350, 0, 1000)
	tt.Frame()
	save(t, os.Getenv("SAYREL_SHOTS"), "variants-small", tt)
	if r, ok := tt.Find("葡萄牙语: 葡萄牙语（葡萄牙）"); !ok || r.Y+r.H > 500 {
		t.Fatalf("small variants dialog cannot reach last dropdown: %+v %v", r, ok)
	}
	tt.SetSize(1080, 750)
	tt.Frame()
	click("关闭语言设置")
	tt.Scroll(800, 500, 0, 3000)
	tt.Frame()
	click("外观: 系统")
	save(t, os.Getenv("SAYREL_SHOTS"), "appearance-dropdown", tt)
	click("黑暗")
	if a.settings.Appearance != AppearanceDark || !a.modalOpen {
		t.Fatal("appearance dropdown did not save inline")
	}
}

func TestInterfaceDropdownKeyboardAndDismissal(t *testing.T) {
	a := NewApp()
	a.SetSettings(SettingsView{Language: "zh-CN"})
	a.OpenMenu(MenuSettings)
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	if err := tt.Click("界面语言: 简体中文（中国大陆）"); err != nil {
		t.Fatal(err)
	}
	// Search the full original catalog, then choose English by keyboard.
	tt.Type("English")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.settings.Language != "en" || a.languageDialog != "" || !a.modalOpen {
		t.Fatalf("keyboard did not choose English inline: language=%q dialog=%q modal=%v", a.settings.Language, a.languageDialog, a.modalOpen)
	}
	tt.SetLocale("en")
	if err := tt.Click("Interface language: English"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Type("zh-CN")
	tt.Frame()
	if !tt.HasText("简体中文（中国大陆）") {
		t.Fatal("language popup did not reopen")
	}
	tt.ClickAt(600, 400)
	tt.Frame()
	if tt.HasText("简体中文（中国大陆）") || a.settings.Language != "en" || !a.modalOpen {
		t.Fatal("outside click did not dismiss only the dropdown")
	}
}
