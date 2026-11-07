package hub

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// microphonePicker is Ox1 (DgIickWL.mjs:159602-159700): a 198×40 outlined
// button with the device name and a 16px ChevronRight (ga) in a 32px box.
func (a *App) microphonePicker(c *ui.Context, p palette) {
	label := a.selectedMicLabel()
	b := ui.ButtonBase(c.Key("microphone-picker")).Width(198).Height(40).Padding(4, 4, 4, 8).Gap(4).Radius(10).
		Border(1, p.borderAlert).Background(ui.Transparent).Justify(ui.SpaceBetween).AlignItems(ui.Center).
		Label(localized(c, "选择麦克风")).Tooltip(localized(c, label))
	if b.Hovered() {
		b.Background(p.fillHover)
	}
	b.Children(func() {
		hubText(c, label).Grow(1).Basis(0).MinWidth(0).FontSize(14).FixedLineHeight(16).TextColor(p.textSecondary).SingleLine()
		ui.Box(c).Size(32, 32).Shrink(0).Center().Children(func() {
			ui.Icon(c, referenceIcons["mic-chevron"]).Size(16, 16).TextColor(p.textSecondary)
		})
	})
	if b.Clicked() {
		if a.onRefreshMicDevices != nil {
			a.onRefreshMicDevices()
		}
		a.micDialog = true
		if !a.micTesting {
			a.toggleMicTest()
		}
	}
}

func (a *App) selectedMicLabel() string {
	if a.settings.MicDevice == "" {
		return autoMicLabel(a.settings)
	}
	for _, d := range a.settings.MicDevices {
		if d.ID == a.settings.MicDevice {
			return d.Label
		}
	}
	// wd resolves a disconnected selection to the system-default row.
	return autoMicLabel(a.settings)
}

// microphoneDialog is xa (DyuUATRn.js:1330-1490) over dn: 448 wide, the
// header ruled off below, and the device list. Typeless hides its Save
// button: choosing a device saves it.
func (a *App) microphoneDialog(c *ui.Context, p palette) {
	wasOpen := a.micDialog
	ui.DialogBase(c, &a.micDialog, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .5))
		_, height := c.Size()
		panel.Column().Width(448).MaxWidthPercent(90).MaxHeight(height*.9).Radius(16).Clip().Background(p.backgroundTopLayer).
			Shadow(0, 11, 15, -7, ui.RGBA(0, 0, 0, .2)).Shadow(0, 24, 38, 3, ui.RGBA(0, 0, 0, .14)).Shadow(0, 9, 46, 8, ui.RGBA(0, 0, 0, .12))
		panel.Children(func() {
			ui.Column(c).Shrink(0).Padding(24, 24, 16, 24).Gap(8).BorderWidth(0, 0, 1, 0).BorderColor(p.borderThin).Children(func() {
				hubText(c, "麦克风").Padding(0, 24, 0, 0).FontSize(18).FixedLineHeight(22).FontWeight(700).TextColor(p.textPrimary)
				hubText(c, "选择能捕捉到您声音的麦克风。如果指示条没有移动，请尝试其他麦克风。").FontSize(14).FixedLineHeight(22).TextColor(p.textSecondary).Wrap()
			})
			scroll(c.Key("microphone-devices")).MaxHeight(368).Shrink(1).Children(func() {
				ui.Column(c).Padding(16, 24, 24, 24).Gap(8).Children(func() {
					devices := microphoneDevices(a.settings.MicDevices)
					if len(devices) == 0 {
						ui.Column(c).Padding(24, 24, 16, 24).Gap(8).AlignItems(ui.Center).Children(func() {
							hubText(c, "未检测到麦克风").FontSize(16).FixedLineHeight(20).FontWeight(700).TextColor(p.textPrimary).TextAlign(ui.Center)
							hubText(c, "检查您的设备设置或连接麦克风。").FontSize(14).FixedLineHeight(22).TextColor(p.textTertiary).TextAlign(ui.Center).Wrap()
						})
					} else {
						a.micOption(c, p, "", autoMicLabel(a.settings), "使用系统默认麦克风", false)
						for _, d := range devices {
							hint, recommended := microphoneDescription(d)
							a.micOption(c, p, d.ID, d.Label, hint, recommended)
						}
					}
					if a.micError != "" {
						hubText(c, a.micError).FontSize(14).FixedLineHeight(20).TextColor(p.errorMain).Wrap()
					}
				})
			})
			close := ui.ButtonBase(c.Key("microphone-close")).Absolute().Top(12).Right(12).Size(24, 24).Radius(4).Center().
				Label(localized(c, "关闭"))
			if close.Hovered() {
				close.Background(p.fillHover)
			}
			close.Children(func() { ui.Icon(c, referenceIcons["shortcut-clear"]).Size(14, 14).TextColor(p.textSecondary) })
			if close.Clicked() {
				a.micDialog = false
			}
		})
	})
	if wasOpen && !a.micDialog && a.micTesting {
		a.toggleMicTest()
	}
}

// microphoneDevices is the list the modal shows after the system default
// row: virtual and communication devices are left out as Typeless does
// ("(Virtual)", "communication"), and recommended devices come first.
func microphoneDevices(devices []MicDevice) []MicDevice {
	out := slices.DeleteFunc(slices.Clone(devices), func(d MicDevice) bool {
		return d.Label == "" || d.Transport == "virtual" || strings.Contains(d.Label, "(Virtual)") || communicationLabel.MatchString(d.Label)
	})
	slices.SortStableFunc(out, func(x, y MicDevice) int {
		_, rx := microphoneDescription(x)
		_, ry := microphoneDescription(y)
		return int(boolOpacity(ry)) - int(boolOpacity(rx))
	})
	return out
}

var communicationLabel = regexp.MustCompile(`(?i)communication`)

// builtInMicLabel is bd (DOsqn1Op.js): the Mac's own microphone.
var builtInMicLabel = regexp.MustCompile(`(?i)^(Internal|MacBook|iMac|Mac mini|Mac Pro|Mac Studio).*(麦克风|Microphone)$`)

// microphoneDescription maps the native transport the way the Typeless
// device list labels it: built-in Mac microphones are recommended, other
// built-in and wired inputs external, Bluetooth (or AirPods) Bluetooth.
func microphoneDescription(d MicDevice) (string, bool) {
	switch {
	case d.Transport == "bluetooth" || airpodsLabel.MatchString(d.Label):
		return "蓝牙麦克风", false
	case d.Transport == "builtin" && builtInMicLabel.MatchString(d.Label):
		return "推荐", true
	case d.Transport != "":
		return "外部麦克风", false
	}
	return "", false
}

var airpodsLabel = regexp.MustCompile(`(?i)airpods`)

// micOption is one device row of xa: min 58 high, 12/16 padding, 10
// radius, the label 14/16 weight 590 over a 12/14 description, and the
// level bars on the selected row.
func (a *App) micOption(c *ui.Context, p palette, id, label, hint string, recommended bool) {
	selected := a.settings.MicDevice == id
	b := ui.ButtonBase(c.Key("mic-"+id)).FillWidth().MinHeight(58).Padding(12, 16).Gap(12).Radius(10).
		Border(1, p.borderThick).Background(ui.Transparent).Justify(ui.SpaceBetween).AlignItems(ui.Center).
		Label(localized(c, label)).Selected(selected)
	switch {
	case selected:
		b.Background(p.fillSelected).BorderColor(p.borderFocusTough)
	case b.Hovered():
		b.Background(p.fillHover).BorderColor(p.borderThickHover)
	}
	b.Children(func() {
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(4).AlignItems(ui.Start).Children(func() {
			hubText(c, label).FillWidth().FontSize(14).FixedLineHeight(16).FontWeight(590).TextColor(p.textPrimary).Wrap()
			if hint != "" {
				color := p.textTertiary
				if recommended {
					color = p.accent
				}
				hubText(c, hint).FillWidth().FontSize(12).FixedLineHeight(14).TextColor(color).Wrap()
			}
		})
		if selected {
			a.microphoneBars(c, p)
		}
	})
	if b.Clicked() {
		b.ScrollIntoView()
		if !selected {
			a.settings.MicDevice = id
			if err := a.commitSettings(); err == nil && a.micTesting {
				a.toggleMicTest()
				a.toggleMicTest()
			}
		}
	}
}

// microphoneDisplayLevel is Pf (DOsqn1Op.js:10465): RMS in dB over a -50
// floor, times the sensitivity 20 that xa passes, with attack .5 and
// release .1, zeroed under .001.
func microphoneDisplayLevel(rms float32, previous float64) float64 {
	target := 0.0
	if rms > 0 {
		db := math.Max(-50, 20*math.Log10(float64(rms)))
		target = math.Min(1, math.Max(0, (db+50)/50)*20)
	}
	speed := .1
	if target > previous {
		speed = .5
	}
	value := previous + (target-previous)*speed
	if value < .001 {
		return 0
	}
	return value
}

// microphoneBars is go with xa's props: six 6×22 bars 4 apart, accent up
// to ceil(volume·6) once the volume reaches .12, fill.action.default
// otherwise, each fading its color in .15s.
func (a *App) microphoneBars(c *ui.Context, p palette) {
	active := 0
	if v := math.Min(1, a.micDisplayLevel); v >= .12 {
		active = int(math.Ceil(v * 6))
	}
	ui.Row(c.Key("microphone-volume")).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
		for i := 0; i < 6; i++ {
			color := p.fillAction
			if i < active {
				color = p.accent
			}
			ui.Box(c.Key("bar-"+itoa(i))).Size(6, 22).Radius(999).Background(color).
				Transition(ui.ElementTransition{Duration: 150 * time.Millisecond, Colors: true, Ease: ui.CubicBezier(.42, 0, .58, 1)})
		}
	})
}
