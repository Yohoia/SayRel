package hub

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/websearch"
)

func TestSearchProviderCardsAndIndependentDrafts(t *testing.T) {
	a := NewApp()
	a.SetRoute(RouteProviders)
	a.providerTab = 2
	saved := websearch.Config{}
	fail := false
	a.SetWebSearch(saved, func(c websearch.Config) error {
		if fail {
			return errors.New("save unavailable")
		}
		saved = c.Clone()
		return nil
	})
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
	focusKey := func() {
		t.Helper()
		r, ok := tt.Find("API 密钥 / 访问令牌")
		if !ok {
			t.Fatal("key label missing")
		}
		tt.ClickAt(r.X+40, r.Y+48)
		tt.Frame()
	}

	if tt.HasText("DeepSeek") || !tt.HasText("Firecrawl") || !tt.HasText("Tavily") {
		t.Fatal("search provider list incorrect")
	}
	click("Firecrawl")
	click("启用服务商")
	click("作为默认检索服务")
	click("保存配置")
	if !a.searchDialog || len(saved.Profiles) != 0 {
		t.Fatal("missing key accepted")
	}
	focusKey()
	tt.Type("synthetic-firecrawl-key")
	tt.Frame()
	click("保存配置")
	if a.searchDialog || saved.Provider != "firecrawl" || !saved.Enabled || saved.Profile("firecrawl").APIKey != "synthetic-firecrawl-key" {
		t.Fatalf("firecrawl not saved: dialog=%v provider=%s error=%s keylen=%d", a.searchDialog, saved.Provider, a.searchError, len(a.searchDraft.APIKey))
	}
	click("Tavily")
	if a.searchDraft.APIKey != "" || a.providerShowSecret {
		t.Fatal("credential or visibility leaked between providers")
	}
	focusKey()
	tt.Type("synthetic-tavily-key")
	tt.Frame()
	click("启用服务商")
	click("作为默认检索服务")
	fail = true
	click("保存配置")
	if !a.searchDialog || !tt.HasText("save unavailable") || saved.Provider != "firecrawl" || a.searchDraft.APIKey != "synthetic-tavily-key" {
		t.Fatal("failed save changed selection or lost draft")
	}
	fail = false
	click("保存配置")
	if a.searchDialog || saved.Provider != "tavily" || saved.Profile("firecrawl").APIKey != "synthetic-firecrawl-key" || saved.Profile("tavily").APIKey != "synthetic-tavily-key" {
		t.Fatal("provider switch lost independent credentials")
	}
	tt.Advance(time.Second)
	save(t, os.Getenv("SAYREL_SHOTS"), "search-provider-cards", tt)
	click("Tavily")
	tt.Advance(time.Second)
	save(t, os.Getenv("SAYREL_SHOTS"), "search-provider-editor", tt)
	click("取消")
	click("Firecrawl")
	focusKey()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("unsaved-key")
	tt.Frame()
	click("取消")
	if !tt.HasText("放弃未保存的更改？") {
		t.Fatal("dirty draft discarded without existing confirmation")
	}
	click("放弃")
	click("Firecrawl")
	if a.searchDraft.APIKey != "synthetic-firecrawl-key" {
		t.Fatal("cancel saved draft")
	}
}

func TestSearchProviderConnectionAndStaleResults(t *testing.T) {
	a := NewApp()
	a.SetRoute(RouteProviders)
	a.providerTab = 2
	p := websearch.DefaultProfile("tavily")
	p.APIKey = "synthetic-test-key"
	p.Enabled = true
	a.SetWebSearch(websearch.Config{Profiles: []websearch.Profile{p}}, nil)
	observed := make(chan websearch.Profile, 1)
	release := make(chan struct{})
	a.searchTest = func(ctx context.Context, p websearch.Profile) error {
		observed <- p
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	_ = tt.Click("Tavily")
	tt.Frame()
	_ = tt.Click("测试连接")
	tt.Frame()
	select {
	case got := <-observed:
		if got.Provider != "tavily" || got.APIKey != p.APIKey {
			t.Fatal("wrong connection-test credential")
		}
	case <-time.After(time.Second):
		t.Fatal("test did not start")
	}
	close(release)
	for deadline := time.Now().Add(time.Second); a.searchTesting && time.Now().Before(deadline); {
		time.Sleep(time.Millisecond)
		tt.Frame()
	}
	if a.searchTesting || !tt.HasText("连接成功") {
		t.Fatal("connection test did not surface toast")
	}
	old := a.searchGeneration
	a.searchResults <- searchTestResult{generation: old - 1, err: errors.New("stale provider error")}
	tt.Frame()
	if tt.HasText("stale provider error") {
		t.Fatal("stale result leaked into dialog")
	}
	a.searchResults <- searchTestResult{generation: old, err: errors.New("connection rejected")}
	tt.Frame()
	if !tt.HasText("connection rejected") || !a.searchDialog {
		t.Fatal("failure not visible or lost draft")
	}
}

func TestSearchProviderScreenshots(t *testing.T) {
	for _, dark := range []bool{false, true} {
		width := 1080
		suffix := "light"
		if dark {
			width = 760
			suffix = "dark-narrow"
		}
		a := NewApp()
		a.SetRoute(RouteProviders)
		a.providerTab = 2
		a.SetWebSearch(websearch.Config{}, nil)
		tt := ui.NewTester(a.View, width, 750)
		tt.SetDark(dark)
		tt.SetLocale("zh-CN")
		tt.Frame()
		tt.Advance(time.Second)
		save(t, os.Getenv("SAYREL_SHOTS"), "search-cards-"+suffix, tt)
		for _, name := range []string{"Firecrawl", "Tavily"} {
			if err := tt.Click(name); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Advance(time.Second)
			save(t, os.Getenv("SAYREL_SHOTS"), "search-"+name+"-"+suffix, tt)
			if r, ok := tt.Find("保存配置"); !ok || r.X+r.W > float32(width) || r.Y+r.H > 750 {
				t.Fatalf("save outside window: %+v", r)
			}
			if err := tt.Click("取消"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
		}
	}
}

func TestEnableSearchUsesSoleConfiguredProvider(t *testing.T) {
	for _, providerEnabled := range []bool{false, true} {
		t.Run(fmt.Sprintf("provider-enabled-%v", providerEnabled), func(t *testing.T) {
			p := websearch.DefaultProfile("firecrawl")
			p.APIKey = "synthetic-only-key"
			p.Enabled = providerEnabled
			a := NewApp()
			a.SetRoute(RouteProviders)
			a.providerTab = 2
			var saved websearch.Config
			a.SetWebSearch(websearch.Config{Profiles: []websearch.Profile{p}}, func(c websearch.Config) error { saved = c.Clone(); return nil })
			tt := ui.NewTester(a.View, 1080, 750)
			tt.SetLocale("zh-CN")
			tt.Frame()
			if err := tt.Click("网页检索开关"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !saved.Enabled || saved.Provider != "firecrawl" || !saved.Profile("firecrawl").Enabled {
				t.Fatal("configured Firecrawl cannot be enabled without another default switch")
			}
		})
	}
}

func TestSaveFirstEnabledSearchProviderBecomesDefault(t *testing.T) {
	a := NewApp()
	a.SetWebSearch(websearch.Config{}, nil)
	p := websearch.DefaultProfile("firecrawl")
	p.Enabled = true
	p.APIKey = "synthetic-only-key"
	a.searchDraft = p
	a.saveSearchProvider()
	if a.webSearch.Provider != "firecrawl" || a.webSearch.Enabled {
		t.Fatal("first configured provider should become default without starting web search")
	}
}

func TestEnableSearchKeepsChoicesAndRollsBackFailure(t *testing.T) {
	fire := websearch.DefaultProfile("firecrawl")
	fire.APIKey = "synthetic-fire"
	fire.Enabled = true
	tav := websearch.DefaultProfile("tavily")
	tav.APIKey = "synthetic-tav"
	tav.Enabled = true
	multi := websearch.Config{Profiles: []websearch.Profile{fire, tav}}
	if _, err := enableConfiguredSearch(multi); err == nil {
		t.Fatal("guessed default between two configured services")
	}
	multi.Provider = "tavily"
	next, err := enableConfiguredSearch(multi)
	if err != nil || next.Provider != "tavily" || next.Profile("firecrawl").APIKey != fire.APIKey {
		t.Fatal("replaced explicit default or damaged other config")
	}
	fire.CredentialsUnavailable = true
	if _, err := enableConfiguredSearch(websearch.Config{Profiles: []websearch.Profile{fire}}); err == nil {
		t.Fatal("enabled an unreadable credential")
	}
	a := NewApp()
	a.SetRoute(RouteProviders)
	a.providerTab = 2
	tav.Enabled = false
	a.SetWebSearch(websearch.Config{Profiles: []websearch.Profile{tav}}, func(websearch.Config) error { return errors.New("synthetic save failure") })
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	_ = tt.Click("网页检索开关")
	tt.Frame()
	if a.webSearch.Enabled || a.webSearch.Provider != "" || a.webSearch.Profile("tavily").Enabled || !tt.HasText("synthetic save failure") {
		t.Fatal("failed enable mutated saved configuration")
	}
}
