package hub

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/flow"
	"github.com/yohoia/mygo-sayrel/internal/websearch"
)

func TestWebSearchSettingsSaveAndFailureKeepDraft(t *testing.T) {
	a := NewApp()
	saved := websearch.Config{Provider: "firecrawl"}
	fail := false
	a.SetWebSearch(saved, func(c websearch.Config) error {
		if fail {
			return errors.New("could not save")
		}
		saved = c
		return nil
	})
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	if err := tt.Click("服务商"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("网页检索"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Firecrawl API Key") {
		t.Fatal("search settings not reachable")
	}
	if err := tt.Click("网页检索开关"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if saved.Enabled || !tt.HasText("启用前请填写 Firecrawl API Key。") {
		t.Fatal("accepted enabled search without key")
	}
	if err := tt.Click("输入 Firecrawl API Key"); err != nil {
		t.Fatal(err)
	}
	tt.Type("synthetic-key")
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !saved.Enabled || saved.APIKey != "synthetic-key" || !tt.HasText("已保存") {
		t.Fatal("search configuration not saved")
	}
	tt.Advance(time.Second)
	save(t, os.Getenv("SAYREL_SHOTS"), "web-search-settings-firecrawl", tt)
	fail = true
	if err := tt.Click("输入 Firecrawl API Key"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("changed-key")
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.webSearch.APIKey != "changed-key" || saved.APIKey != "synthetic-key" || !tt.HasText("could not save") {
		t.Fatal("save failure lost draft or overwrote persisted config")
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.webSearch.APIKey != "synthetic-key" {
		t.Fatal("cancel did not restore saved configuration")
	}
}

func TestDefaultSearchUsesCurrentDeepSeekModelWithoutNewKeyField(t *testing.T) {
	a := NewApp()
	a.SetRoute(RouteProviders)
	a.SetProviders(flow.ProviderPresets("", "current-model-key"), nil)
	var saved websearch.Config
	a.SetWebSearch(websearch.Config{}, func(config websearch.Config) error { saved = config; return nil })
	a.providerTab = 2
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	if tt.HasText("Firecrawl API Key") || !tt.HasText("无需单独填写检索凭据") {
		t.Fatal("default search still requires a separate service key")
	}
	if err := tt.Click("网页检索开关"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(time.Second)
	save(t, os.Getenv("SAYREL_SHOTS"), "web-search-settings-deepseek", tt)
	if !saved.Enabled || saved.Provider != "deepseek" || saved.APIKey != "" {
		t.Fatal("default search did not use current model config")
	}
}
