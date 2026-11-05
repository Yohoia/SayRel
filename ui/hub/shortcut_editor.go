package hub

import (
	"slices"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
)

// shortcutEditor is the state of Typeless yo (DyuUATRn.js:1740-2140) for
// the one feature row being edited: the editing slot, the held keys
// (pressingKeys), the draft kept after a release, and the row error that
// clears itself after two seconds.
type shortcutEditor struct {
	key      string // feature being edited, "" when idle
	slots    []string
	index    int    // editing slot
	pressed  string // keys held right now
	draft    *string
	errKey   string
	errIndex int
	errText  string
	errUntil time.Time
}

func (a *App) editingShortcut() bool { return a.shortcut.key != "" }

func (a *App) shortcutSlots(key string) []string {
	if a.shortcut.key == key {
		return a.shortcut.slots
	}
	return a.savedShortcutSlots(key)
}

// savedShortcutSlots reads the bindings, falling back to the single
// accelerator fields when the caller did not supply ShortcutBindings.
func (a *App) savedShortcutSlots(key string) []string {
	if a.settings.ShortcutBindings != nil {
		return sortShortcuts(a.settings.ShortcutBindings[key])
	}
	value := a.settings.DictationShortcut
	switch key {
	case "translate":
		value = a.settings.TranslationShortcut
	case "ask":
		value = a.settings.AskAnythingShortcut
	}
	return sortShortcuts([]string{value})
}

// beginShortcutEdit is _0x4301c3 (click a slot) and _0x1bb110 (add a slot).
func (a *App) beginShortcutEdit(key string, index int, add bool) {
	if a.editingShortcut() {
		a.stopShortcutEdit()
	}
	slots := a.savedShortcutSlots(key)
	if add {
		if len(slots) >= maxShortcutBindings {
			return
		}
		slots = append(slots, "")
		index = len(slots) - 1
	}
	a.shortcut = shortcutEditor{key: key, slots: slots, index: index}
	if add {
		empty := ""
		a.shortcut.draft = &empty
	}
	if a.onStartShortcutCapture != nil {
		a.onStartShortcutCapture()
	}
}

// stopShortcutEdit is _0x340e05: leave editing, dropping an unsaved new slot.
func (a *App) stopShortcutEdit() {
	if !a.editingShortcut() {
		return
	}
	a.shortcut = shortcutEditor{}
	if a.onCancelShortcutCapture != nil {
		a.onCancelShortcutCapture()
	}
}

// CancelShortcutCapture leaves shortcut editing, as Typeless does when the
// hub window blurs or closes.
func (a *App) CancelShortcutCapture() {
	a.stopShortcutEdit()
	a.invalidate()
}

func (a *App) invalidate() {
	if a.win != nil {
		a.win.Invalidate()
	}
}

// SetShortcutPressing feeds the native helper's held combination while
// editing ("" once every key is up). It is the effect on pressingKeys in yo
// (DyuUATRn.js:1938-1952): growing keys update the draft, and the first
// release commits the draft through the validation chain.
func (a *App) SetShortcutPressing(combination string) {
	e := &a.shortcut
	if e.key == "" {
		return
	}
	defer a.invalidate()
	keys := splitShortcut(combination)
	held := ""
	if e.draft != nil {
		held = *e.draft
	}
	if len(splitShortcut(held)) > len(keys) {
		e.pressed = combination
		a.commitShortcutDraft()
		return
	}
	if len(keys) > 0 {
		a.clearShortcutError()
	}
	e.pressed = combination
	draft := combination
	e.draft = &draft
}

func (a *App) shortcutBindingsWith(key string, slots []string) map[string][]string {
	out := make(map[string][]string, len(shortcutFeatures))
	for _, f := range shortcutFeatures {
		out[f.key] = a.savedShortcutSlots(f.key)
	}
	out[key] = slots
	return out
}

// commitShortcutDraft is _0x36a814.
func (a *App) commitShortcutDraft() {
	e := &a.shortcut
	draft := ""
	if e.draft != nil {
		draft = *e.draft
	}
	keys := splitShortcut(draft)
	if len(keys) > 0 {
		if msg := validateShortcut(keys, a.shortcutBindingsWith(e.key, e.slots), e.key, e.index); msg != "" {
			// yo waits here for every key to lift (_0x2c43c7). The helper
			// reports a gesture's first release only and the next press
			// carries every held key, so the placeholder can show at once.
			a.setShortcutError(e.key, e.index, msg)
			empty := ""
			e.draft = &empty
			e.pressed = ""
			return
		}
		slots := slices.Clone(e.slots)
		slots[e.index] = draft
		key := e.key
		a.stopShortcutEdit()
		a.saveShortcutSlots(key, sortShortcuts(slots))
		return
	}
	if e.slots[e.index] == "" {
		key := e.key
		slots := slices.Delete(slices.Clone(e.slots), e.index, e.index+1)
		a.stopShortcutEdit()
		a.saveShortcutSlots(key, slots)
		return
	}
	a.stopShortcutEdit()
}

// removeShortcutSlot is _0x1cfb81.
func (a *App) removeShortcutSlot(key string, index int) {
	slots := a.shortcutSlots(key)
	a.stopShortcutEdit()
	a.clearShortcutError()
	if len(slots) <= 1 {
		a.saveShortcutSlots(key, nil)
		return
	}
	a.saveShortcutSlots(key, sortShortcuts(slices.Delete(slices.Clone(slots), index, index+1)))
}

// resetShortcutSlot is _0x363ce8: put the feature default back in the slot.
func (a *App) resetShortcutSlot(key string, index int) {
	value := defaultShortcut(key)
	slots := a.shortcutSlots(key)
	if msg := validateShortcut(splitShortcut(value), a.shortcutBindingsWith(key, slots), key, index); msg != "" {
		a.setShortcutError(key, index, msg)
		return
	}
	next := slices.Clone(slots)
	next[index] = value
	a.stopShortcutEdit()
	a.clearShortcutError()
	a.saveShortcutSlots(key, sortShortcuts(next))
}

func (a *App) saveShortcutSlots(key string, slots []string) {
	if a.settings.ShortcutBindings == nil {
		a.settings.ShortcutBindings = map[string][]string{}
		for _, f := range shortcutFeatures {
			a.settings.ShortcutBindings[f.key] = a.savedShortcutSlots(f.key)
		}
	}
	a.settings.ShortcutBindings[key] = slots
	first := ""
	if len(slots) > 0 {
		first = slots[0]
	}
	switch key {
	case "translate":
		a.settings.TranslationShortcut = first
	case "ask":
		a.settings.AskAnythingShortcut = first
	default:
		a.settings.DictationShortcut = first
	}
	_ = a.commitSettings()
}

// setShortcutError is _0xf56beb: show the message under the slot for 2s.
func (a *App) setShortcutError(key string, index int, msg string) {
	e := &a.shortcut
	e.errKey, e.errIndex, e.errText = key, index, msg
	e.errUntil = time.Now().Add(2 * time.Second)
	if a.win != nil {
		win := a.win
		time.AfterFunc(2*time.Second+10*time.Millisecond, win.Invalidate)
	}
}

func (a *App) clearShortcutError() {
	a.shortcut.errKey, a.shortcut.errText = "", ""
}

func (a *App) shortcutError(key string, index int) string {
	e := &a.shortcut
	if e.errText == "" || e.errKey != key || e.errIndex != index {
		return ""
	}
	if !time.Now().Before(e.errUntil) {
		a.clearShortcutError()
		return ""
	}
	return e.errText
}

// shortcutSetting is the P5 row with yo on the right: one So per binding,
// then "Add another" or, with no binding, "Add shortcut".
func (a *App) shortcutSetting(c *ui.Context, p palette, key, title, description string) {
	settingRow(c, p, title, description, ui.Start, func() {
		slots := a.shortcutSlots(key)
		single := len(slices.DeleteFunc(slices.Clone(slots), func(v string) bool { return v == "" })) == 1
		ui.Column(c.Key("shortcut-" + key)).Width(204).Gap(8).Children(func() {
			for i, value := range slots {
				a.shortcutSlot(c, p, key, title, i, value, single)
			}
			switch {
			case len(slots) == 0:
				if shortcutAddButton(c, p, "add-shortcut-"+key, "添加快捷方式", true).Clicked() {
					a.beginShortcutEdit(key, 0, true)
				}
			case len(slots) < maxShortcutBindings:
				if shortcutAddButton(c, p, "add-another-"+key, "添加另一个", false).Clicked() {
					a.beginShortcutEdit(key, 0, true)
				}
			}
		})
	})
}

// shortcutSlot is So (DyuUATRn.js:1546-1738).
func (a *App) shortcutSlot(c *ui.Context, p palette, key, title string, index int, value string, single bool) {
	editing := a.shortcut.key == key && a.shortcut.index == index
	errText := a.shortcutError(key, index)
	shown := value
	if editing {
		shown = a.shortcut.pressed
		if shown == "" {
			if a.shortcut.draft != nil {
				shown = *a.shortcut.draft
			} else {
				shown = value
			}
		}
	}
	// Disabling the last dictation binding is not offered (disabledClearShortcut).
	hideClear := single && key == "dictate"
	control := ui.Column(c.Key("shortcut-slot-" + key + "-" + itoa(index))).FillWidth().Gap(6).AlignItems(ui.Start)
	if editing && control.PressedOutside() {
		a.stopShortcutEdit()
		editing = false
	}
	control.Children(func() {
		ui.Box(c).FillWidth().MinHeight(40).Children(func() {
			b := ui.ButtonBase(c.Key("shortcut-input-"+key+"-"+itoa(index))).FillWidth().MinHeight(40).Padding(3).Gap(4).Wrap().
				Radius(10).Border(1, p.borderAlert).Background(ui.Transparent).Justify(ui.Start).AlignItems(ui.Start).
				Label(localized(c, "更改快捷键") + ": " + localized(c, title)).FocusRing(false).Cursor(ui.CursorPointer)
			if c.Theme().Dark {
				b.BorderColor(p.borderThick)
			}
			if editing {
				b.AlignItems(ui.Center).Cursor(ui.CursorDefault)
			}
			if !editing && value != "" {
				b.Padding(3, 34, 3, 3).Tooltip(localized(c, "更改快捷键"))
			}
			if b.Hovered() {
				b.BorderColor(p.borderThickHover)
			}
			// :focus-within: only the placeholder input takes the focus.
			if editing && shown == "" {
				b.BorderColor(p.borderFocusTough).Shadow(0, 0, 0, 2, p.shadowFocus)
			}
			if errText != "" {
				b.BorderColor(p.errorMain)
				if editing && shown == "" {
					b.Shadow(0, 0, 0, 2, p.errorDecorateTr)
				}
			}
			b.Children(func() {
				switch {
				case shown != "":
					shortcutKeyCaps(c, p, shown)
				case editing:
					hubText(c, "按下键盘按键或鼠标按钮").FillWidth().MinHeight(32).Padding(4, 8).FontSize(14).FixedLineHeight(20).
						FontWeight(400).TextColor(p.textTertiary).Wrap()
				default:
					hubText(c, "录制快捷键").FontSize(14).FixedLineHeight(16).FontWeight(400).TextColor(p.textTertiary)
				}
			})
			if b.Clicked() && !editing {
				a.beginShortcutEdit(key, index, false)
			}
			if !hideClear && !editing && value != "" {
				label := "移除"
				if single {
					label = "禁用快捷键"
				}
				if shortcutIconButton(c, p, "clear-shortcut-"+key+"-"+itoa(index), label, "shortcut-clear").Absolute().Right(6).Top(7).Clicked() {
					a.removeShortcutSlot(key, index)
				}
			}
		})
		if editing && errText == "" && index == 0 {
			ui.Row(c).FillWidth().Justify(ui.End).AlignItems(ui.Center).Gap(8).Children(func() {
				if shortcutIconButton(c, p, "reset-shortcut-"+key, "重置快捷键", "shortcut-reset").Clicked() {
					a.resetShortcutSlot(key, index)
				}
			})
		}
		if errText != "" {
			hubText(c, errText).FillWidth().FontSize(14).FixedLineHeight(20).TextColor(p.errorMain).Wrap()
		}
	})
}

// shortcutKeyCaps is Dt: one 32px cap a key.
func shortcutKeyCaps(c *ui.Context, p palette, value string) {
	for _, part := range splitShortcut(value) {
		cap := ui.Box(c).MinWidth(32).MinHeight(32).Padding(7, 8).Radius(8).Border(1, p.borderThick).Center()
		if !c.Theme().Dark {
			cap.Background(p.backgroundTopLayer)
		}
		cap.Children(func() {
			ui.Text(c, shortcutKeyLabel(part)).FontSize(14).FixedLineHeight(16).TextColor(p.textPrimary).SingleLine()
		})
	}
}

// shortcutIconButton is So's 26px transparent IconButton with a 14px icon.
func shortcutIconButton(c *ui.Context, p palette, key, label, icon string) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(26, 26).Radius(4).Center().Background(ui.Transparent).
		Label(localized(c, label)).Tooltip(localized(c, label))
	if b.Hovered() {
		b.Background(p.fillHover)
	}
	b.Children(func() { ui.Icon(c, referenceIcons[icon]).Size(14, 14).TextColor(p.textSecondary) })
	return b
}

// shortcutAddButton is yo's outlined "Add another" / full-width "Add
// shortcut" button (DyuUATRn.js:2100-2138).
func shortcutAddButton(c *ui.Context, p palette, key, label string, full bool) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Height(32).Padding(6, 12).Radius(8).Border(1, p.borderThick).Background(ui.Transparent).
		Label(localized(c, label))
	if full {
		b.FillWidth()
	} else {
		b.AlignSelf(ui.Start)
	}
	if b.Hovered() {
		b.BorderColor(p.borderThickHover).Background(p.fillHover)
	}
	b.Children(func() {
		hubText(c, label).FontSize(14).FixedLineHeight(16).FontWeight(400).TextColor(p.textSecondary).SingleLine()
	})
	return b
}

func itoa(i int) string { return strconv.Itoa(i) }
