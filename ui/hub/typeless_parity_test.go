package hub

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/webaction"
	"github.com/yohoia/mygo-sayrel/ui/locale"
)

func TestOriginalLanguageCatalogSwitchesSettingsAndGuide(t *testing.T) {
	if len(mygo.App.Languages()) != 58 || len(interfaceLanguages()) != 58 {
		t.Fatal("original interface languages missing")
	}
	a := NewApp()
	a.SetRoute(RouteHistory)
	a.SetSettings(SettingsView{Language: "en"})
	a.OpenMenu(MenuSettings)
	tt := ui.NewTester(a.View, 1080, 750)
	for _, code := range []string{"ja", "de", "zh-TW", "ar-SA"} {
		a.settings.Language = code
		matched := i18n.Match([]string{code}, mygo.App.Languages())
		tt.SetLocale(matched)
		tt.Frame()
		for _, key := range []string{"hub__settings__title", "hub__settings__language__set_interfaced_language__title", "hub__history__title"} {
			if !tt.HasText(locale.Text(code, key)) {
				t.Fatalf("%s: missing source translation %s", code, key)
			}
		}
		guide := ui.NewTester(func(c *ui.Context) { ui.Text(c, guideT(c, "base__button__continue")) }, 300, 100)
		guide.SetLocale(matched)
		guide.Frame()
		if !guide.HasText(locale.Text(code, "onboarding__base__button__continue")) {
			t.Fatal("missing guide catalog")
		}
		save(t, os.Getenv("SAYREL_SHOTS"), "settings-source-"+code, tt)
	}
}

func TestAskTourFollowsOriginalFourScenarios(t *testing.T) {
	a, _, fixture := newGuideFixture(t)
	a.beginTour("ask")
	for i := 0; i < 4; i++ {
		a.setTourStep(i + 2)
		if a.guideStep() != "example" || fixture.target == nil {
			t.Fatalf("scenario %d has no practice target", i)
		}
		switch i {
		case 0:
			if fixture.target.Kind != "rewrite" || fixture.target.SelectedText != "" || !strings.Contains(practiceExample("ask", i, "zh-CN").prompt, "Emma") {
				t.Fatal("missing original help-me-write scenario")
			}
		case 1:
			if fixture.target.Kind != "rewrite" || !strings.Contains(fixture.target.SelectedText, "4x faster") {
				t.Fatal("rewrite did not use the original source example")
			}
		case 2:
			if fixture.target.Kind != "question" || !strings.Contains(fixture.target.SelectedText, "遥拝") {
				t.Fatal("read-only example missing the full original text")
			}
		case 3:
			if fixture.target.Kind != "question" || fixture.target.SelectedText != "" {
				t.Fatal("quick answer/action scenario must have no selection")
			}
		}
	}
	a.setTourStep(6)
	if a.guideStep() != "done" {
		t.Fatal("four Ask scenarios must lead to the end page")
	}
	if sample := practiceExample("ask", 2, "ja"); !strings.Contains(sample.selected, "Mount Fuji") || sample.prompt != "日本語に翻訳して" {
		t.Fatal("Japanese example must reverse the source and target")
	}
}

func TestAskHistoryShowsPromptAndOpensExternalWithoutAnswerText(t *testing.T) {
	a := NewApp()
	a.SetRoute(RouteHistory)
	meta := history.Meta{Transcript: "原始问题", AIResult: &history.AIResult{UserPrompt: "打开示例网页🙂", Delivery: "external", ExternalAction: &webaction.Action{Type: "open_url", Target: "https://example.com/page"}}}
	meta.Transcript = "打开 https://example.com/page"
	raw, _ := json.Marshal(meta)
	a.records = []history.Record{{ID: "external", Mode: "voice_command", Status: history.StatusCompleted, CreatedAt: "2026-11-07T00:00:00Z", ModeMeta: raw}}
	opened := 0
	a.SetHistoryActions(HistoryActions{OpenURL: func(string) error { opened++; return nil }})
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	if !tt.HasText("打开示例网页🙂") || !tt.HasText("查看答案") || opened != 0 {
		t.Fatal("external history must show the spoken request and its explicit action")
	}
	if err := tt.Click("查看答案"); err != nil {
		t.Fatal(err)
	}
	if opened != 1 || a.answerDialog {
		t.Fatal("external history should open the URL on click")
	}
	r := history.Record{Mode: "voice_command", RefinedText: "旧答案"}
	if got := historyDisplayText(r, history.Meta{Transcript: "旧问题"}); got != "旧问题" {
		t.Fatalf("legacy ask prompt=%q", got)
	}
}
