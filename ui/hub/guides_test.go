package hub

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/internal/settings"
)

type guideFixture struct {
	target                     *recording.PracticeTarget
	blocked                    bool
	starts, finishes, previews int
}

func newGuideFixture(t *testing.T) (*App, *ui.Tester, *guideFixture) {
	t.Helper()
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	a, f := NewApp(), &guideFixture{}
	a.SetVersion("0.1.0")
	a.SetSettings(SettingsView{Language: "zh-CN", MicPermission: true, Accessibility: true, TranslationTargets: []string{"en"}, ShortcutBindings: map[string][]string{"dictate": {"Fn"}, "translate": {"Fn+LeftShift"}, "ask": {"Fn+Space"}}, MicDevices: []MicDevice{{ID: "built-in", Label: "MacBook Pro Microphone", Transport: "builtin"}}})
	a.SetMicLevelFn(func() float32 { return .15 })
	a.SetOnMicTestToggle(func(enable bool, _ string) error {
		if enable {
			f.previews++
		}
		return nil
	})
	a.SetGuideActions(GuideActions{
		Scope: func(target *recording.PracticeTarget, blocked bool) error {
			f.target = nil
			f.blocked = blocked
			if target != nil {
				copy := *target
				f.target = &copy
			}
			return nil
		},
		Start: func(mode recording.Mode) {
			f.starts++
			a.SetGuideRecordingState(recording.State{Phase: recording.PhaseRecording, Context: recording.Context{Mode: mode}})
		},
		Finish: func() {
			f.finishes++
			if f.target == nil {
				t.Fatal("practice recording lost its target")
			}
			target := *f.target
			a.SetGuideRecordingState(recording.State{Phase: recording.PhaseFinishing, Context: recording.Context{Mode: target.Mode}})
			a.AcceptPracticeResult(&recording.Result{Practice: &recording.OwnedPracticeTarget{OwnerID: 1, Target: target}, Transcript: "原始口述", Refined: "练习返回的文字", RefinementKind: "completed"})
			a.SetGuideRecordingState(recording.State{Phase: recording.PhaseIdle, Context: recording.Context{Mode: target.Mode}})
		},
	})
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	return a, tt, f
}

func TestExploreFeaturesFromHelpCanEnterPractice(t *testing.T) {
	for _, feature := range []struct{ key, title string }{{"dictate", "口述"}, {"translate", "翻译"}, {"ask", "问任何问题"}} {
		t.Run(feature.key, func(t *testing.T) {
			a, tt, f := newGuideFixture(t)
			a.OpenMenu(MenuHelp)
			tt.Frame()
			if err := tt.Click("开始"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !a.tourOpen {
				t.Fatal("Help did not open Explore key features")
			}
			save(t, os.Getenv("SAYREL_SHOTS"), "m6-help-picker", tt)
			if err := tt.Click("开始: " + feature.title); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if a.guide.feature != feature.key {
				t.Fatal("Explore key features did not open the selected flow")
			}
			for _, key := range []string{"base__button__continue", "setup__hotkey_test__button_yes"} {
				if err := tt.Click(guideLocales["zh-CN"][key]); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
			}
			if feature.key == "translate" {
				if err := tt.Click(guideLocales["zh-CN"]["base__button__continue"]); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
			}
			if f.target == nil || a.guideStep() != "example" {
				t.Fatal("Continue was blocked on the flow opened from Help")
			}
			save(t, os.Getenv("SAYREL_SHOTS"), "m6-help-flow-"+feature.key, tt)
			if err := tt.Click(guideLocales["zh-CN"]["try_it__button__start_speaking"]); err != nil {
				t.Fatal(err)
			}
			if f.starts != 1 {
				t.Fatal("practice recording button was blocked")
			}
			if err := tt.Click("退出"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if err := tt.Click("关闭功能导览"); err != nil {
				t.Fatal(err)
			}
			if a.tourOpen || !a.modalOpen || a.menu != MenuHelp {
				t.Fatal("leaving the tour did not return to Help")
			}
		})
	}
}

func TestOnboardingPersistsStepsAndRetainsFailure(t *testing.T) {
	a, tt, f := newGuideFixture(t)
	path := filepath.Join(t.TempDir(), "settings.json")
	store := settings.NewStore(path)
	fail := false
	a.guideActions.SaveOnboarding = func(step int, done bool) error {
		if fail {
			return errors.New("保存失败")
		}
		next := store.Get()
		next.OnboardingCompleted = done
		next.OnboardingStep = &step
		if done {
			next.OnboardingStep = nil
		}
		return store.Save(next)
	}
	a.StartOnboarding(0)
	tt.Frame()
	fail = true
	if err := tt.Click(guideLocales["zh-CN"]["base__button__continue"]); err != nil {
		t.Fatal(err)
	}
	if a.setup.step != 0 || a.setup.err != "保存失败" {
		t.Fatal("save failure advanced the setup")
	}
	fail = false
	if err := tt.Click(guideLocales["zh-CN"]["base__button__continue"]); err != nil {
		t.Fatal(err)
	}
	if a.setup.step != 1 || !a.micTesting || f.previews != 1 {
		t.Fatal("microphone preview did not start")
	}
	if step := store.Get().OnboardingStep; step == nil || *step != 1 {
		t.Fatal("setup progress not saved")
	}
	tt.Frame()
	if err := tt.Click(guideLocales["zh-CN"]["setup__microphone_test__button_yes"]); err != nil {
		t.Fatal(err)
	}
	if a.micTesting || !a.guide.capturing {
		t.Fatal("preview leaked into shortcut trial")
	}
	if !a.GuideShortcutPressing("Fn") || !a.guide.pressed {
		t.Fatal("trial did not see configured shortcut")
	}
	a.GuideShortcutPressing("")
	if !a.guide.tested || a.guide.pressed {
		t.Fatal("trial did not retain successful press")
	}
	tt.Frame()
	if err := tt.Click(guideLocales["zh-CN"]["setup__hotkey_test__button_yes"]); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	fail = true
	if err := tt.Click(guideLocales["zh-CN"]["good_to_go__button__finish"]); err != nil {
		t.Fatal(err)
	}
	if !a.setup.active || store.Get().OnboardingCompleted {
		t.Fatal("failed completion was marked saved")
	}
	fail = false
	if err := tt.Click(guideLocales["zh-CN"]["good_to_go__button__finish"]); err != nil {
		t.Fatal(err)
	}
	loaded := settings.NewStore(path)
	if !loaded.Get().OnboardingCompleted || loaded.Get().OnboardingStep != nil {
		t.Fatal("setup completion was not readable after restart")
	}
	if a.setup.active || !store.Get().OnboardingCompleted || store.Get().OnboardingStep != nil || f.target != nil || f.blocked {
		t.Fatal("completion did not persist/release guide")
	}
}

func TestOnboardingPermissionAndSkip(t *testing.T) {
	a, tt, f := newGuideFixture(t)
	a.RefreshPermissions(false, false)
	a.StartOnboarding(0)
	tt.Frame()
	if err := tt.Click(guideLocales["zh-CN"]["base__button__continue"]); err == nil && a.setup.step != 0 {
		t.Fatal("ungranted setup advanced")
	}
	a.SetOnGrantAccessibility(func() { a.RefreshPermissions(a.settings.MicPermission, true) })
	a.guideActions.RequestMicrophone = func() { a.RefreshPermissions(true, a.settings.Accessibility) }
	if err := tt.Click(guideLocales["zh-CN"]["permissions__button__allow"] + ": " + guideLocales["zh-CN"]["permissions__accessibility__primary"]); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(guideLocales["zh-CN"]["permissions__button__allow"] + ": " + guideLocales["zh-CN"]["permissions__microphone__primary"]); err != nil {
		t.Fatal(err)
	}
	if !a.settings.MicPermission || !a.settings.Accessibility {
		t.Fatal("permission state not refreshed")
	}
	complete := false
	a.guideActions.SaveOnboarding = func(_ int, done bool) error { complete = done; return nil }
	tt.Frame()
	if err := tt.Click("稍后设置"); err != nil {
		t.Fatal(err)
	}
	if !complete || a.setup.active || f.blocked {
		t.Fatal("set up later did not finish and release scope")
	}
}

func TestPracticeUIRoutesResultsAndRejectsStaleTargets(t *testing.T) {
	for _, feature := range []string{"dictate", "translate", "ask"} {
		t.Run(feature, func(t *testing.T) {
			a, tt, f := newGuideFixture(t)
			a.beginTour(feature)
			a.setTourStep(2)
			if feature == "translate" {
				a.setTourStep(3)
			}
			tt.Frame()
			if f.target == nil {
				t.Fatal("example did not register owned target")
			}
			old := *f.target
			if err := tt.Click(guideLocales["zh-CN"]["try_it__button__start_speaking"]); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			index := a.guide.index
			_ = tt.Click(guideLocales["zh-CN"]["base__button__continue"])
			if a.guide.index != index {
				t.Fatal("active practice advanced without finishing")
			}
			if err := tt.Click("完成"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !a.guide.completed || f.starts != 1 || f.finishes != 1 || a.guide.text != "练习返回的文字" {
				t.Fatalf("practice result missing: %+v", a.guide)
			}
			if err := tt.Click(guideLocales["zh-CN"]["base__button__continue"]); err != nil {
				t.Fatal(err)
			}
			before := a.guide.text
			if a.guide.completed {
				t.Fatal("a fresh example inherited the previous completion")
			}
			a.AcceptPracticeResult(&recording.Result{Practice: &recording.OwnedPracticeTarget{OwnerID: 1, Target: old}, Refined: "迟到结果"})
			if a.guide.text != before {
				t.Fatal("late result overwrote the next step")
			}
			a.exitTour()
			if f.target != nil || f.blocked {
				t.Fatal("exit left a practice scope")
			}
		})
	}
}

func TestPracticeFallbackAndUnavailableScope(t *testing.T) {
	a, tt, f := newGuideFixture(t)
	a.beginTour("dictate")
	a.setTourStep(2)
	tt.Frame()
	a.AcceptPracticeResult(&recording.Result{Practice: &recording.OwnedPracticeTarget{OwnerID: 1, Target: *f.target}, Transcript: "原始文本", Refined: "原始文本", RefinementKind: "fallback"})
	tt.Frame()
	if a.guide.completed {
		t.Fatal("raw fallback marked practice complete")
	}
	a.SuspendGuide()
	if a.guide.ready {
		t.Fatal("blur left the practice ready")
	}
	a.guideActions.Scope = func(*recording.PracticeTarget, bool) error { return errors.New("Finish the current recording first") }
	a.ResumeGuide()
	tt.Frame()
	_ = tt.Click(guideLocales["zh-CN"]["try_it__button__start_speaking"])
	if f.starts != 0 || a.guide.err == "" {
		t.Fatal("unowned practice could start recording")
	}
}

func TestPracticeBlurKeepsOwnershipAndPartialRewrite(t *testing.T) {
	a, tt, f := newGuideFixture(t)
	a.beginTour("ask")
	a.setTourStep(3)
	tt.Frame()
	a.BlurGuide()
	if f.target == nil || !a.guide.ready {
		t.Fatal("blur released the mounted practice to external dictation")
	}
	a.guide.text = "前🙂选中的文字后"
	a.guide.selectionStart, a.guide.selectionEnd = 2, 7
	a.AcceptPracticeResult(&recording.Result{Practice: &recording.OwnedPracticeTarget{OwnerID: 1, Target: *f.target}, Refined: "替换", RefinementKind: "completed"})
	if a.guide.text != "前🙂替换后" {
		t.Fatalf("rewrite lost surrounding Unicode text: %q", a.guide.text)
	}
	a.Hide()
	if f.target != nil || a.guide.ready {
		t.Fatal("closing the hub left a practice scope")
	}
}

func TestM6GuideScreenshots(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a, tt, _ := newGuideFixture(t)
		tt.SetDark(dark)
		mode := "light"
		if dark {
			mode = "dark"
		}
		for step, name := range []string{"permissions", "microphone", "shortcut", "done"} {
			a.StartOnboarding(step)
			if step == 2 {
				a.GuideShortcutPressing("Fn")
			}
			tt.Frame()
			tt.Advance(350 * time.Millisecond)
			save(t, os.Getenv("SAYREL_SHOTS"), "m6-setup-"+name+"-"+mode, tt)
		}
		a.completeSetup()
		a.beginTour("dictate")
		tt.Frame()
		tt.Advance(350 * time.Millisecond)
		save(t, os.Getenv("SAYREL_SHOTS"), "m6-intro-"+mode, tt)
		a.setTourStep(2)
		tt.Frame()
		tt.Advance(350 * time.Millisecond)
		save(t, os.Getenv("SAYREL_SHOTS"), "m6-practice-"+mode, tt)
		tt.SetSize(750, 520)
		tt.Frame()
		tt.Advance(350 * time.Millisecond)
		save(t, os.Getenv("SAYREL_SHOTS"), "m6-practice-small-"+mode, tt)
		tt.Scroll(700, 400, 0, 480)
		tt.Frame()
		if r, ok := tt.Find("练习文本"); !ok || r.Y < 52 || r.Y+r.H > 520 {
			t.Fatalf("small-window practice input is not reachable: %+v, found=%v", r, ok)
		}
		save(t, os.Getenv("SAYREL_SHOTS"), "m6-practice-small-scrolled-"+mode, tt)
		tt.SetSize(1080, 750)
		a.exitTour()
		a.beginTour("translate")
		a.setTourStep(2)
		tt.Frame()
		if err := tt.Click("选择语言"); err != nil {
			t.Fatal(err)
		}
		if a.languageDialog != "translation" {
			t.Fatal("language action did not open the target chooser")
		}
		tt.Frame()
		save(t, os.Getenv("SAYREL_SHOTS"), "m6-translation-languages-"+mode, tt)
		a.languageDialog = ""
		a.exitTour()
		a.SuspendGuide()
	}
}
