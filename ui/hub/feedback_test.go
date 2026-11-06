package hub

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/providers"
)

func providerFeedbackFixture(t *testing.T, dark bool, width, height int) (*App, *ui.Tester) {
	t.Helper()
	a := NewApp()
	p := providerPreset("llm-deepseek").Profile()
	p.Enabled, p.APIKey = true, "synthetic-key-for-layout"
	p.Models = []string{"fixture-model"}
	a.SetProviders(providers.ServiceProviders{}, func(providers.ServiceProviders) error { return nil })
	a.OpenProviders("refinement")
	a.openProvider(p, p.Models[0])
	tt := ui.NewTester(a.View, width, height)
	tt.SetLocale("zh-CN")
	tt.SetDark(dark)
	tt.Frame()
	return a, tt
}

func TestProviderCredentialRevealPreservesDraftAndRequest(t *testing.T) {
	a, tt := providerFeedbackFixture(t, false, 1080, 750)
	before, generation := a.providerDraft.APIKey, a.providerGeneration
	a.providerTesting = true
	if err := tt.Click("显示凭据"); err != nil {
		t.Fatal(err)
	}
	if !a.providerShowSecret || a.providerDraft.APIKey != before || !a.providerTesting || a.providerGeneration != generation {
		t.Fatal("revealing credentials altered the saved value or invalidated the request")
	}
	if err := tt.Click("隐藏凭据"); err != nil {
		t.Fatal(err)
	}
	if a.providerShowSecret || a.providerDraft.APIKey != before {
		t.Fatal("hiding credentials changed the draft")
	}
}

func TestProviderFeedbackSurvivesDialogsAndReportsSaveFailure(t *testing.T) {
	a, tt := providerFeedbackFixture(t, false, 1080, 750)
	a.ShowToast("模型已添加", ToastSuccess)
	tt.Frame()
	if !tt.HasText("模型已添加") {
		t.Fatal("feedback is missing above the provider dialog")
	}
	a.onSaveProviders = func(providers.ServiceProviders) error { return errors.New("模拟保存失败") }
	if err := tt.Click("保存配置"); err != nil {
		t.Fatal("toast intercepted the dialog action:", err)
	}
	tt.Frame()
	if !a.providerDialog || a.providerDraft.APIKey != "synthetic-key-for-layout" || !tt.HasText("模拟保存失败") || tt.HasText("保存成功") {
		t.Fatal("save failure was hidden, discarded the draft, or reported success")
	}
	a.onSaveProviders = func(providers.ServiceProviders) error { return nil }
	if err := tt.Click("保存配置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.providerDialog || !tt.HasText("保存成功") {
		t.Fatal("success feedback did not survive closing the dialog")
	}
	tt.Advance(4 * time.Second)
	if tt.HasText("保存成功") {
		t.Fatal("feedback did not expire")
	}
}

func TestProviderAsyncTestToastsAndStaleResults(t *testing.T) {
	for _, status := range []int{200, 401} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer synthetic-key-for-layout" {
					t.Error("connection test lost the draft credentials")
				}
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"OK"},"finish_reason":"stop"}]}`))
			}))
			defer server.Close()
			a, tt := providerFeedbackFixture(t, false, 1080, 750)
			a.providerDraft.Endpoint = server.URL
			tt.Frame()
			a.testProvider()
			var result providerResult
			select {
			case result = <-a.providerResults:
			case <-time.After(2 * time.Second):
				t.Fatal("local connection test did not finish")
			}
			want := ToastSuccess
			if status != 200 {
				want = ToastError
			}
			if result.kind != want || result.message == "" {
				t.Fatalf("kind=%q message=%q", result.kind, result.message)
			}
			a.providerResults <- result
			tt.Frame()
			if a.providerTesting || !tt.HasText(result.message) {
				t.Fatal("connection result did not appear in the toast viewport")
			}
			// Closing/reopening a configuration invalidates in-flight requests.
			a.openProvider(a.providerDraft, "fixture-model")
			result.message = "过期请求不应显示"
			a.providerResults <- result
			a.providerResults <- providerResult{generation: a.providerGeneration, message: "当前请求", kind: ToastSuccess}
			tt.Frame()
			if tt.HasText("过期请求不应显示") || !tt.HasText("当前请求") {
				t.Fatal("stale result leaked or blocked the current result")
			}
		})
	}
}

func TestModelAddRemoveFeedback(t *testing.T) {
	a, tt := providerFeedbackFixture(t, false, 1080, 750)
	a.providerModelInput = "new-fixture-model"
	tt.Frame()
	tt.Scroll(700, 450, 0, 2000)
	tt.Frame()
	if err := tt.Click("添加模型"); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(a.providerDraft.Models, "new-fixture-model") || !tt.HasText("模型已添加") {
		t.Fatal("model addition has no feedback")
	}
	a.providerModelInput = "new-fixture-model"
	tt.Frame()
	tt.Scroll(700, 450, 0, 2000)
	tt.Frame()
	if err := tt.Click("添加模型"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("此模型 ID 已存在。") {
		t.Fatalf("duplicate model failure has no feedback: input=%q error=%q models=%v text=%v", a.providerModelInput, a.providerError, a.providerDraft.Models, tt.Texts())
	}
	tt.Scroll(700, 450, 0, 2000)
	tt.Frame()
	if err := tt.Click("移除模型 new-fixture-model"); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(a.providerDraft.Models, "new-fixture-model") || !tt.HasText("模型已移除") {
		t.Fatal("model removal has no feedback")
	}
}

func TestProviderFeedbackShots(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, width := range []int{1080, 760} {
		for _, dark := range []bool{false, true} {
			name := "light"
			if dark {
				name = "dark"
			}
			if width == 760 {
				name += "-narrow"
			}
			a, tt := providerFeedbackFixture(t, dark, width, 750)
			save(t, os.Getenv("SAYREL_SHOTS"), "provider-fields-"+name, tt)
			a.ShowToast("模型已添加", ToastSuccess)
			tt.Frame()
			tt.Advance(250 * time.Millisecond)
			save(t, os.Getenv("SAYREL_SHOTS"), "provider-toast-"+name, tt)
			tt.Scroll(float32(width)-220, 450, 0, 2000)
			tt.Frame()
			save(t, os.Getenv("SAYREL_SHOTS"), "provider-models-"+name, tt)
		}
	}
}
