package hub

import (
	"fmt"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
)

func TestDictionaryHoverKeepsWordPositions(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, width := range []int{1080, 750} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("width-%d/dark-%v", width, dark), func(t *testing.T) {
				a := NewApp()
				a.words = []history.DictionaryEntry{
					{ID: "auto", Word: "星河书屋", Source: "auto"},
					{ID: "manual", Word: "手动词汇", Source: "manual"},
					{ID: "long", Word: "A deliberately long dictionary entry", Source: "auto"},
					{ID: "below", Word: "下一行词汇", Source: "manual"},
				}
				a.SetRoute(RouteDictionary)
				tt := ui.NewTester(a.View, width, 520)
				tt.SetLocale("zh-CN")
				tt.SetDark(dark)
				for _, hovered := range a.words[:3] {
					tt.Move(10, 10)
					tt.Frame()
					before := map[string]ui.Rect{}
					for _, word := range a.words {
						r, ok := tt.Find(word.Word)
						if !ok {
							t.Fatalf("word %q is missing", word.Word)
						}
						before[word.ID] = r
					}
					prefix := fmt.Sprintf("dictionary-hover-%d-%v-%s", width, dark, hovered.ID)
					save(t, os.Getenv("SAYREL_SHOTS"), prefix+"-idle", tt)
					r := before[hovered.ID]
					tt.Move(r.X+4, r.Y+r.H/2)
					tt.Frame()
					save(t, os.Getenv("SAYREL_SHOTS"), prefix+"-hover", tt)
					for _, word := range a.words {
						after, ok := tt.Find(word.Word)
						initial := before[word.ID]
						if !ok || after.X != initial.X || after.Y != initial.Y || after.H != initial.H {
							t.Errorf("hovering %q shifted %q: before=%+v after=%+v", hovered.Word, word.Word, initial, after)
						}
					}
				}
				word, _ := tt.Find("星河书屋")
				tt.Move(word.X+4, word.Y+word.H/2)
				if err := tt.Click("选择 星河书屋"); err != nil {
					t.Fatal(err)
				}
				if !a.selectedWords["auto"] {
					t.Fatal("hover checkbox did not select the word")
				}
				tt.Move(10, 10)
				selected, _ := tt.Find("星河书屋")
				tt.Move(selected.X+4, selected.Y+selected.H/2)
				after, _ := tt.Find("星河书屋")
				if after.X != selected.X || after.Y != selected.Y {
					t.Fatal("selected word shifted on hover")
				}
				if err := tt.Click("选择 星河书屋"); err != nil {
					t.Fatal(err)
				}
				word, _ = tt.Find("手动词汇")
				tt.Move(word.X+4, word.Y+word.H/2)
				if err := tt.Click("编辑和删除 手动词汇"); err != nil {
					t.Fatal(err)
				}
				tt.Move(10, 10)
				if err := tt.ChooseMenuItem("编辑"); err != nil {
					t.Fatal(err)
				}
				if !a.wordDialog || a.wordEditingID != "manual" {
					t.Fatal("word menu lost its action after pointer left the row")
				}
			})
		}
	}
}
