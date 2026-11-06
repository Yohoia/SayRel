package floating

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Each issue maps to the Typeless alert function that handles it
// (DOsqn1Op.js so / ho / Qs), with its type, closable flag and duration.
func TestAlertContentMatchesTypelessAlerts(t *testing.T) {
	retry := "Couldn't finish writing. Click Retry to continue."
	cases := []struct {
		name  string
		issue Issue
		want  IssueContent
	}{
		{"no speech so()", Issue{Kind: IssueNoSpeech, Message: "ignored"}, IssueContent{
			Type: AlertError, Title: "Couldn't access your microphone",
			Description: "Please check if your microphone is muted or try a different microphone.",
			Action:      "Open System Settings", Closable: true, Duration: 5 * time.Second,
		}},
		{"microphone permission ho()", Issue{Kind: IssueMicrophone, Message: "native: audioStart failed (-3)"}, IssueContent{
			Type: AlertError, Title: "Microphone permission required",
			Description: "SayRel needs microphone access to work. Click here to re-enable it in System Settings.",
			Action:      "Open System Settings", BrandFooter: true, Duration: 9999 * time.Second,
		}},
		{"microphone unavailable ho()", Issue{Kind: IssueMicrophone, MicrophoneUnavailable: true}, IssueContent{
			Type: AlertError, Title: "Microphone unavailable",
			Description: "SayRel can't access your microphone. Another app may be using it, or access may be blocked by a system or security setting.",
			Action:      "Get help", Closable: true, BrandFooter: true, Duration: 9999 * time.Second,
		}},
		{"processing Qs()", Issue{Kind: IssueProcessing, Message: "provider 503", CanRetry: true}, IssueContent{
			Type: AlertError, Title: "Something went wrong", Description: "provider 503",
			Action: "Retry", Closable: true, Duration: 24 * time.Hour,
		}},
		{"processing Qs() default description", Issue{Kind: IssueProcessing}, IssueContent{
			Type: AlertError, Title: "Something went wrong", Description: retry,
			Action: "Retry", Closable: true, Duration: 24 * time.Hour,
		}},
		{"refinement Qs()", Issue{Kind: IssueRefinement, Message: "used original", CanRetry: true}, IssueContent{
			Type: AlertError, Title: "Something went wrong", Description: "used original",
			Action: "Retry", Closable: true, Duration: 24 * time.Hour,
		}},
		{"transcription provider Qs()", Issue{Kind: IssueProviderSetup, Service: IssueServiceTranscription}, IssueContent{
			Type: AlertError, Title: "Something went wrong",
			Description: "Add a transcription provider and choose its default model to turn your voice into text.",
			Action:      "Open Providers", Closable: true, Duration: 24 * time.Hour,
		}},
		{"refinement provider Qs()", Issue{Kind: IssueProviderSetup, Service: IssueServiceRefinement}, IssueContent{
			Type: AlertError, Title: "Something went wrong",
			Description: "Choose a default writing model to translate your speech or answer questions.",
			Action:      "Open Providers", Closable: true, Duration: 24 * time.Hour,
		}},
	}
	for _, tc := range cases {
		if got := AlertContent(tc.issue); got != tc.want {
			t.Errorf("%s:\n got  %+v\n want %+v", tc.name, got, tc.want)
		}
	}
}

// Chinese copy is Typeless zh-CN with the brand name replaced.
func TestAlertCopyUsesTypelessChinese(t *testing.T) {
	want := map[string]string{
		"Couldn't access your microphone": "无法访问您的麦克风",
		"Microphone unavailable":          "麦克风不可用",
		"Microphone permission required":  "需要麦克风权限",
		"Something went wrong":            "出现问题",
		"Retry":                           "重试",
		"Get help":                        "获取帮助",
		"Open System Settings":            "打开系统设置",
		"Couldn't finish writing. Click Retry to continue.":                                                                           "无法完成写作。点击重试继续。",
		"SayRel needs microphone access to work. Click here to re-enable it in System Settings.":                                      "SayRel 需要麦克风访问权限才能工作。点击这里在系统设置中重新启用它。",
		"SayRel can't access your microphone. Another app may be using it, or access may be blocked by a system or security setting.": "SayRel 无法访问您的麦克风。可能是其他应用正在使用它，或者访问被系统或安全设置阻止。",
		"Please check if your microphone is muted or try a different microphone.":                                                     "请检查您的麦克风是否静音或尝试其他麦克风。",
	}
	for en, zh := range want {
		if got := catalogs["zh-CN"][en]; got != zh {
			t.Errorf("zh-CN[%q] = %q, want %q", en, got, zh)
		}
	}
}

func renderAlert(t *testing.T, issue Issue, locale string) (*ui.Tester, *int, *int) {
	t.Helper()
	actions, dismissed := 0, 0
	b := &Bar{Status: StatusError, Issue: &issue}
	b.SetActions(func() { actions++ }, func() { dismissed++ })
	tt := ui.NewTester(b.View, 750, 500)
	tt.SetLocale(locale)
	tt.Advance(time.Second)
	tt.Frame()
	return tt, &actions, &dismissed
}

// Every alert has exactly one footer button; the secondary Close button of
// the old SayRel card is gone.
func TestAlertsRenderOneFooterButton(t *testing.T) {
	for _, issue := range []Issue{
		{Kind: IssueNoSpeech},
		{Kind: IssueMicrophone},
		{Kind: IssueMicrophone, MicrophoneUnavailable: true},
		{Kind: IssueProcessing, Message: "provider 503", CanRetry: true},
		{Kind: IssueRefinement, Message: "used original", CanRetry: true},
		{Kind: IssueProviderSetup, Service: IssueServiceTranscription},
	} {
		for _, locale := range []string{"en", "zh-CN"} {
			tt, actions, dismissed := renderAlert(t, issue, locale)
			content := AlertContent(issue)
			for _, text := range []string{content.Title, content.Description, content.Action} {
				if !tt.HasText(flText(locale, text)) {
					t.Fatalf("%s/%s: missing %q", issue.Kind, locale, flText(locale, text))
				}
			}
			for _, text := range []string{"Close", "关闭"} {
				if tt.HasText(text) {
					t.Fatalf("%s/%s: unexpected %q button", issue.Kind, locale, text)
				}
			}
			if err := tt.Click(flText(locale, content.Action)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if *actions != 1 || *dismissed != 0 {
				t.Fatalf("%s/%s: actions = %d, dismissed = %d", issue.Kind, locale, *actions, *dismissed)
			}
			name := string(issue.Kind)
			if issue.MicrophoneUnavailable {
				name += "-unavailable"
			}
			floatingShot(t, tt, "alert-"+name+"-"+locale)
		}
	}
}

func flText(locale, s string) string {
	if locale == "zh-CN" {
		if v := catalogs["zh-CN"][s]; v != "" {
			return v
		}
	}
	return s
}
