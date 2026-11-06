package floating

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// Typeless DOsqn1Op.js ra()/kt.SHORT: no close button or type icon, 2000ms.
const microphoneNoticeDuration = 2 * time.Second

func (b *Bar) ShowMicrophoneNotice(label string, now time.Time) {
	b.MicrophoneDevice = strings.TrimSpace(label)
	b.microphoneNoticeUntil = now.Add(microphoneNoticeDuration)
}

func (b *Bar) microphoneNotice(c *ui.Context) {
	if b.MicrophoneDevice == "" || !c.Now().Before(b.microphoneNoticeUntil) ||
		(b.Status != StatusRecording && b.Status != StatusHandsFree && b.Status != StatusStartingMicrophone) {
		return
	}
	c.After(b.microphoneNoticeUntil.Sub(c.Now()))
	width, _ := c.Size()
	ui.Box(c).Key("microphone-device-info").MaxWidth(min(440, max(1, width-32))).
		Margin(0, 0, 14, 0).Padding(8, 12).Radius(8).Border(1, alertBorder).
		Background(alertBackground).Shadow(0, 0, 20, 0, ui.RGBA(17, 17, 17, .15)).
		Shadow(0, 25, 30, 0, ui.RGBA(17, 17, 17, .25)).
		Transition(ui.ElementTransition{Duration: 200 * time.Millisecond, Enter: &ui.Motion{Opacity: 0}}).
		Children(func() {
			prefix := ft(c, "floating_bar__alert__microphone_device_info__using")
			ui.Text(c, prefix+b.MicrophoneDevice).FontSize(14).FixedLineHeight(20).TextColor(alertTitle).Wrap()
		})
}
