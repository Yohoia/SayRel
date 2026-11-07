package hub

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// Use the application's declared languages, just as mygo.SetLocale does.
// Forcing Tester.SetLocale("zh-CN") would bypass the production failure.
func TestInterfaceLanguageClickUsesDeclaredAppLanguages(t *testing.T) {
	a := NewApp()
	saved := SettingsView{Language: "en"}
	a.SetSettings(saved)
	a.SetOnChange(func(v SettingsView) error { saved = v; return nil })
	tt := ui.NewTester(a.View, 1080, 750)
	apply := func() {
		languages := mygo.App.Languages()
		locale := i18n.Match([]string{saved.Language}, languages)
		if locale == "" {
			locale = languages[0]
		}
		tt.SetLocale(locale)
		tt.Frame()
	}
	apply()
	for _, step := range []struct{ trigger, choice, code, home string }{{"Interface language: English", "简体中文（中国大陆）", "zh-CN", "首页"}, {"界面语言: 简体中文（中国大陆）", "English", "en", "Home"}, {"Interface language: English", "简体中文（中国大陆）", "zh-CN", "首页"}} {
		a.OpenMenu(MenuSettings)
		tt.Frame()
		if err := tt.Click(step.trigger); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if a.languageDialog != "" {
			t.Fatal("interface language must use an inline dropdown")
		}
		tt.Type(step.code)
		tt.Frame()
		if err := tt.Click(step.choice); err != nil {
			t.Fatal(err)
		}
		if saved.Language != step.code {
			t.Fatalf("language not saved: %q", saved.Language)
		}
		apply()
		if !tt.HasText(step.home) {
			t.Fatalf("saved %q, app supports %v, but UI did not switch to %q", saved.Language, mygo.App.Languages(), step.home)
		}
	}
}
