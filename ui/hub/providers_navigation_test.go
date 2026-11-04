package hub

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/flow"
)

func TestProvidersIsSidebarPageAndStillScrolls(t *testing.T) {
	a := NewApp()
	a.SetProviders(flow.ProviderPresets("", ""), nil)
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	home, _ := tt.Find("首页")
	providers, _ := tt.Find("服务商")
	history, _ := tt.Find("历史记录")
	if !(home.Y < providers.Y && providers.Y < history.Y) {
		t.Fatal("Providers must sit below Home")
	}
	if err := tt.Click("服务商"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.Route() != RouteProviders || a.modalOpen || !tt.HasText("语音转写服务商") {
		t.Fatal("provider navigation did not open the page")
	}
	tt.Scroll(850, 550, 0, 3000)
	tt.Frame()
	if a.pageScroll.Y <= 0 {
		t.Fatal("provider page no longer scrolls with hidden indicators")
	}
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.modalOpen {
		t.Fatal("settings no longer opens its modal")
	}
	for _, entry := range modalMenu {
		if entry.menu == MenuProviders {
			t.Fatal("provider entry remains inside settings")
		}
	}
	a.OpenProviders("refinement")
	tt.Frame()
	if a.modalOpen || a.Route() != RouteProviders || !tt.HasText("文本润色服务商") || a.pageScroll.Y != 0 {
		t.Fatal("setup action did not open the refinement page at its top")
	}
}
