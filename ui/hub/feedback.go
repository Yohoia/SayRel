package hub

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

type ToastKind string

const (
	ToastSuccess ToastKind = "success"
	ToastError   ToastKind = "error"
	ToastInfo    ToastKind = "info"
)

// ShowToast queues feedback for the hub's topmost viewport. Call on the UI
// thread, after the operation succeeds or fails. The toolkit owns expiry,
// duplicate replacement, the three-toast limit, hover/focus pause and speech.
func (a *App) ShowToast(message string, kind ToastKind) {
	if strings.TrimSpace(message) == "" {
		return
	}
	a.toastRequests = append(a.toastRequests, ui.Toast{
		ID:    "hub-feedback-" + string(kind) + ":" + message,
		Title: message, Type: string(kind), Timeout: 3 * time.Second,
	})
	a.invalidate()
}

func (a *App) toastViewport(c *ui.Context) {
	for _, toast := range a.toastRequests {
		toast.Title = localized(c, toast.Title)
		c.AddToast(toast)
	}
	a.toastRequests = nil
	width, _ := c.Size()
	ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
		// User override: top-center capsules. Colors, 14px/1.4 text,
		// 12px padding/gap, 420px limit and 3000ms lifetime follow Typeless
		// D03Xuq2V.js Dn and CuIjbClg.mjs SnackbarProvider.
		viewport.Padding(20, 16).Justify(ui.Start).AlignItems(ui.Center).Gap(8)
		for _, toast := range toasts {
			parts := ui.ToastBase(c, toast)
			parts.Root.Row().AlignItems(ui.Center).Gap(12).Padding(12, 16).
				MaxWidth(min(420, width-32)).Radius(999).Background(ui.Hex("#333333FA")).
				Shadow(0, 4, 16, 0, ui.RGBA(0, 0, 0, .16)).
				Transition(ui.ElementTransition{Duration: 225 * time.Millisecond,
					Enter: &ui.Motion{Y: -12}, Exit: &ui.Motion{Y: -8}})
			parts.Root.Children(func() {
				icon, color := "toast-info", ui.Hex("#FFFFFF")
				switch ToastKind(toast.Type) {
				case ToastSuccess:
					icon, color = "toast-success", ui.Hex("#008635")
				case ToastError:
					icon = "toast-error"
				}
				ui.Icon(c, referenceIcons[icon]).Size(20, 20).Shrink(0).TextColor(color)
				ui.Text(c, toast.Title).FontSize(14).FixedLineHeight(19.6).FontWeight(400).
					TextColor(ui.Hex("#FFFFFF")).Shrink(1).Wrap()
			})
		}
	})
}
