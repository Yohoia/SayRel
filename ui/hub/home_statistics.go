package hub

import (
	"time"

	"github.com/egoist/mygo/ui"
)

var statisticAnimation = ui.Animation{Duration: 250 * time.Millisecond, Ease: func(t float32) float32 { return 1 - (1-t)*(1-t)*(1-t) }}

func valueOrZero(n *int) int {
	if n == nil {
		return 0
	}
	return *n
}

func statisticParts(c *ui.Context, p palette, parts []statisticPart, missing bool, size, line float32) {
	ui.Row(c).Height(line).Gap(4).AlignItems(ui.End).Children(func() {
		if missing {
			hubText(c, "--").FontSize(size).FixedLineHeight(line).FontWeight(590).TextColor(p.textTertiary)
			return
		}
		for _, part := range parts {
			ui.Text(c, part.value).FontSize(size).FixedLineHeight(line).FontWeight(590).TextColor(p.textPrimary).MaxLines(1)
			if part.unit != "" {
				hubText(c, part.unit).FontSize(12).FixedLineHeight(22).FontWeight(510).TextColor(p.textPrimary).MaxLines(1)
			}
		}
	})
}
