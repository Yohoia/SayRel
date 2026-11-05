package hub

import (
	"os"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestValidateShortcutFollowsTypelessOrder(t *testing.T) {
	bindings := map[string][]string{"dictate": {"Fn"}, "translate": {"Fn+LeftShift"}, "ask": {"Fn+Space"}}
	for _, tc := range []struct {
		keys []string
		want string
	}{
		{[]string{"A", "1"}, "快捷键不能只包含字母和数字"},
		{[]string{"Fn", "LeftShift", "LeftAlt", "A"}, "快捷键必须包含3个或更少的键"},
		{[]string{"Escape"}, "此快捷键已保留供系统使用"},
		{[]string{"LeftCommand", "C"}, "此快捷键已保留供系统使用"},
		{[]string{"LeftCommand", "A", "B"}, "不能使用连续字母"},
		{[]string{"LeftCommand", "3", "4"}, "不能使用连续数字"},
		{[]string{"LeftShift", "Fn"}, "此快捷键已在使用中"},
		{[]string{"RightAlt"}, ""},
		{[]string{"Fn"}, ""}, // the slot being edited is skipped
	} {
		if got := validateShortcut(tc.keys, bindings, "dictate", 0); got != tc.want {
			t.Errorf("%v = %q, want %q", tc.keys, got, tc.want)
		}
	}
}

func TestShortcutKeyLabelsAndSort(t *testing.T) {
	for in, want := range map[string]string{"LeftCommand": "Left Cmd", "RightAlt": "Right Option", "LeftShift": "Left Shift", "Mouse4": "Mouse 4", "Fn": "Fn", "Space": "Space"} {
		if got := shortcutKeyLabel(in); got != want {
			t.Errorf("label(%q) = %q, want %q", in, got, want)
		}
	}
	if got := sortShortcuts([]string{"Fn+Space", "", "RightAlt", "Fn+LeftShift"}); !reflect.DeepEqual(got, []string{"RightAlt", "Fn+Space", "Fn+LeftShift"}) {
		t.Fatalf("sort = %v", got)
	}
}

func shortcutTestApp(t *testing.T) (*App, *ui.Tester, *[]SettingsView) {
	t.Helper()
	a := NewApp()
	a.SetSettings(SettingsView{
		Language: "zh-CN", TranslationTargets: []string{"en"},
		DictationShortcut: "Fn", TranslationShortcut: "Fn+LeftShift", AskAnythingShortcut: "Fn+Space",
		ShortcutBindings: map[string][]string{"dictate": {"Fn"}, "translate": {"Fn+LeftShift"}, "ask": {"Fn+Space"}},
	})
	var saved []SettingsView
	a.SetOnChange(func(v SettingsView) error { saved = append(saved, v); return nil })
	captures := 0
	a.SetOnStartShortcutCapture(func() { captures++ })
	a.SetOnCancelShortcutCapture(func() { captures-- })
	a.OpenMenu(MenuSettings)
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	t.Cleanup(func() {
		if captures != 0 && !a.editingShortcut() {
			t.Errorf("native capture left on: %d", captures)
		}
	})
	return a, tt, &saved
}

func TestShortcutEditorRecordsOnRelease(t *testing.T) {
	a, tt, saved := shortcutTestApp(t)
	if err := tt.Click("更改快捷键: 翻译"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.shortcut.key != "translate" {
		t.Fatal("click did not start editing")
	}
	if !tt.HasText("Left Shift") {
		t.Fatal("editing must keep showing the current binding until a key is pressed")
	}
	a.SetShortcutPressing("RightAlt")
	a.SetShortcutPressing("RightAlt+LeftShift")
	tt.Frame()
	if len(*saved) != 0 {
		t.Fatal("saved while keys are still held")
	}
	save(t, os.Getenv("SAYREL_SHOTS"), "shortcut-editing", tt)
	a.SetShortcutPressing("")
	tt.Frame()
	if a.editingShortcut() || len(*saved) != 1 || !reflect.DeepEqual((*saved)[0].ShortcutBindings["translate"], []string{"RightAlt+LeftShift"}) {
		t.Fatalf("release did not commit: editing=%v saved=%+v", a.editingShortcut(), *saved)
	}
	if (*saved)[0].TranslationShortcut != "RightAlt+LeftShift" {
		t.Fatalf("main translation binding = %q", (*saved)[0].TranslationShortcut)
	}
}

func TestShortcutEditorRejectsAndKeepsEditing(t *testing.T) {
	a, tt, saved := shortcutTestApp(t)
	if err := tt.Click("更改快捷键: 随便问"); err != nil {
		t.Fatal(err)
	}
	a.SetShortcutPressing("Escape")
	a.SetShortcutPressing("")
	tt.Frame()
	if !a.editingShortcut() || len(*saved) != 0 {
		t.Fatal("Escape must be rejected as reserved, not cancel or save")
	}
	if !tt.HasText("此快捷键已保留供系统使用") || !tt.HasText("按下键盘按键或鼠标按钮") {
		t.Fatal("error and placeholder not shown")
	}
	if _, ok := tt.Find("重置快捷键"); ok {
		t.Fatal("reset is hidden while an error shows")
	}
	save(t, os.Getenv("SAYREL_SHOTS"), "shortcut-error", tt)
	a.SetShortcutPressing("Fn")
	a.SetShortcutPressing("")
	tt.Frame()
	if len(*saved) != 0 || !tt.HasText("此快捷键已在使用中") {
		t.Fatal("duplicate of dictation must be rejected")
	}
}

func TestShortcutEditorAddRemoveAndReset(t *testing.T) {
	a, tt, saved := shortcutTestApp(t)
	// Typeless hides the clear button on the only dictation binding.
	if n := countLabel(tt, "禁用快捷键"); n != 2 {
		t.Fatalf("disable buttons = %d, want 2 (translate, ask)", n)
	}
	if err := tt.Click("添加另一个"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.shortcut.key != "dictate" || a.shortcut.index != 1 || !tt.HasText("按下键盘按键或鼠标按钮") {
		t.Fatalf("add another did not open an empty slot: %+v", a.shortcut)
	}
	a.SetShortcutPressing("RightAlt")
	a.SetShortcutPressing("")
	tt.Frame()
	if got := a.settings.ShortcutBindings["dictate"]; !reflect.DeepEqual(got, []string{"Fn", "RightAlt"}) {
		t.Fatalf("dictate = %v", got)
	}
	if err := tt.Click("禁用快捷键"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.settings.ShortcutBindings["translate"]; len(got) != 0 || a.settings.TranslationShortcut != "" {
		t.Fatalf("disable left translate = %v", got)
	}
	if _, ok := tt.Find("添加快捷方式"); !ok {
		t.Fatal("an empty feature shows Add shortcut")
	}
	save(t, os.Getenv("SAYREL_SHOTS"), "shortcut-add", tt)
	if err := tt.Click("更改快捷键: 随便问"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	a.SetShortcutPressing("RightCommand")
	a.SetShortcutPressing("")
	tt.Frame()
	if err := tt.Click("更改快捷键: 随便问"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("重置快捷键"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.settings.ShortcutBindings["ask"]; !reflect.DeepEqual(got, []string{"Fn+Space"}) || a.editingShortcut() {
		t.Fatalf("reset ask = %v editing=%v", got, a.editingShortcut())
	}
	if len(*saved) == 0 {
		t.Fatal("nothing saved")
	}
}

func TestShortcutEditorCancelsOnBlur(t *testing.T) {
	a, tt, saved := shortcutTestApp(t)
	if err := tt.Click("添加另一个"); err != nil {
		t.Fatal(err)
	}
	a.CancelShortcutCapture()
	tt.Frame()
	if a.editingShortcut() || len(a.shortcutSlots("dictate")) != 1 || len(*saved) != 0 {
		t.Fatal("blur must drop the unsaved slot without saving")
	}
}

func countLabel(tt *ui.Tester, label string) int {
	n := 0
	for _, text := range tt.Texts() {
		if text == label {
			n++
		}
	}
	return n
}
