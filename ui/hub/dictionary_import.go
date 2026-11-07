package hub

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/textutil"
)

type dictionaryImportResult struct {
	name  string
	words []string
	err   error
}

// Typeless main.index.js: ky=100 UTF-16 units, Ey=5 MB, Cy=3000.
// Ignore blank cells/rows and overlong words, reject multiple nonempty
// columns and NUL bytes, and preserve first occurrence order.
func parseDictionaryCSV(name string, content []byte) ([]string, error) {
	if !strings.EqualFold(filepath.Ext(name), ".csv") {
		return nil, errors.New("不支持的文件类型。请导入 CSV 文件。")
	}
	if len(content) > 5*1024*1024 {
		return nil, errors.New("文件太大。最大大小为 5 MB。")
	}
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(content), "\uFEFF")))
	r.FieldsPerRecord = -1
	seen := map[string]bool{}
	words := []string{}
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, errors.New("文件无法导入。请使用一列的 CSV 文件，每行一个单词。")
		}
		values := []string{}
		for _, value := range row {
			if strings.ContainsRune(value, 0) {
				return nil, errors.New("文件无法导入。请使用一列的 CSV 文件，每行一个单词。")
			}
			if value = strings.TrimSpace(value); value != "" {
				values = append(values, value)
			}
		}
		if len(values) > 1 {
			return nil, errors.New("文件无法导入。请使用一列的 CSV 文件，每行一个单词。")
		}
		if len(values) == 0 || textutil.UTF16Len(values[0]) > 100 || seen[values[0]] {
			continue
		}
		if len(words) >= 3000 {
			return nil, errors.New("导入超出字典容量。")
		}
		seen[values[0]] = true
		words = append(words, values[0])
	}
	if len(words) == 0 {
		return nil, fmt.Errorf("在%s中未找到有效的单词", name)
	}
	return words, nil
}

// SetOnPickDictionaryCSV supplies the native picker. Cancellation returns
// an empty name. Picking/parsing happens off the UI thread.
func (a *App) SetOnPickDictionaryCSV(fn func() (string, []byte, error)) { a.onPickDictionaryCSV = fn }
func (a *App) pickDictionaryCSV() {
	if a.importPicking || a.onPickDictionaryCSV == nil {
		return
	}
	a.importPicking = true
	if a.importResults == nil {
		a.importResults = make(chan dictionaryImportResult, 1)
	}
	results, pick := a.importResults, a.onPickDictionaryCSV
	go func() {
		name, raw, err := pick()
		var words []string
		if err == nil && name != "" {
			words, err = parseDictionaryCSV(name, raw)
		}
		results <- dictionaryImportResult{name: name, words: words, err: err}
		if a.win != nil {
			a.win.Invalidate()
		}
	}()
}
func (a *App) dictionaryImport(c *ui.Context, p palette) {
	if a.importResults != nil {
		select {
		case result := <-a.importResults:
			a.importPicking = false
			if result.err != nil {
				a.wordError = result.err.Error()
				a.ShowToast(a.wordError, ToastError)
			} else if result.name != "" {
				a.wordDialog = false
				a.importName = result.name
				a.importWords = nil
				a.importError = ""
				existing := map[string]bool{}
				for _, word := range a.words {
					existing[word.Word] = true
				}
				for _, word := range result.words {
					if !existing[word] {
						a.importWords = append(a.importWords, word)
					}
				}
				a.importDialog = true
			}
		default:
		}
	}
	_, height := c.Size()
	smallDialog(c, p, &a.importDialog, "添加到词典", 448, func() {
		ui.Text(c, sourceText(c, "hub__dictionary__bulk_import__preview__word_count", map[string]string{"COUNT": strconv.Itoa(len(a.importWords)), "FILE_NAME": a.importName})).FontSize(14).FixedLineHeight(16).TextColor(p.textSecondary).Wrap()
		scroll(c.Key("dictionary-import-preview")).Height(min(320, height-240, float32((len(a.importWords)+2)/3)*40)).Children(func() {
			ui.Grid(c).Columns(3).Gap(6).Children(func() {
				for _, word := range a.importWords {
					hubText(c, word).Padding(8).FontSize(14).FixedLineHeight(16).TextColor(p.textPrimary).MaxLines(1).Tooltip(localized(c, word))
				}
			})
		})
		if a.importError != "" {
			hubText(c, a.importError).FontSize(14).TextColor(c.Theme().Danger).Wrap()
		}
		ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
			if pillButton(c, p, "import-cancel", "取消", false).Clicked() {
				a.importDialog = false
			}
			if pillButton(c, p, "import-confirm", "添加单词", true).Disabled(len(a.importWords) == 0).Clicked() {
				a.submitDictionaryImport()
			}
		})
	})
}
func (a *App) submitDictionaryImport() {
	if a.library == nil {
		a.importError = "词典不可用，请重试。"
		a.ShowToast(a.importError, ToastError)
		return
	}
	for len(a.importWords) > 0 {
		if _, err := a.library.AddDictionary(context.Background(), a.importWords[0], "csv", nil); err != nil {
			a.importError = err.Error()
			a.ShowToast(a.importError, ToastError)
			a.refreshLibrary()
			return
		}
		a.importWords = a.importWords[1:]
	}
	a.importDialog = false
	a.refreshLibrary()
	a.ShowToast("导入成功", ToastSuccess)
}
