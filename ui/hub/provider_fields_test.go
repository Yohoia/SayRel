package hub

import (
	"fmt"
	"image"
	"image/draw"
	"os"
	"strings"
	"testing"
)

func TestLongCredentialNeverPaintsUnderEye(t *testing.T) {
	for _, width := range []int{1080, 760} {
		for _, revealed := range []bool{false, true} {
			t.Run(fmt.Sprintf("width-%d/revealed-%v", width, revealed), func(t *testing.T) {
				a, tt := providerFeedbackFixture(t, false, width, 750)
				a.providerShowSecret = revealed
				a.providerDraft.APIKey = ""
				tt.Frame()
				label := "显示凭据"
				if revealed {
					label = "隐藏凭据"
				}
				rect, ok := tt.Find(label)
				if !ok {
					t.Fatal("credential eye button missing")
				}
				protected := image.Rect(int(rect.X), int(rect.Y), int(rect.X+rect.W), int(rect.Y+rect.H))
				before := image.NewRGBA(protected)
				draw.Draw(before, protected, tt.Image(), protected.Min, draw.Src)
				a.providerDraft.APIKey = strings.Repeat("synthetic-long-key-", 64)
				tt.Frame()
				save(t, os.Getenv("SAYREL_SHOTS"), fmt.Sprintf("credential-%d-revealed-%v", width, revealed), tt)
				// The input may pan horizontally, but its contents must never
				// change pixels inside the separate eye-button area.
				different := 0
				for y := protected.Min.Y; y < protected.Max.Y; y++ {
					for x := protected.Min.X; x < protected.Max.X; x++ {
						r1, g1, b1, a1 := before.At(x, y).RGBA()
						r2, g2, b2, a2 := tt.Image().At(x, y).RGBA()
						if r1 != r2 || g1 != g2 || b1 != b2 || a1 != a2 {
							different++
						}
					}
				}
				if different != 0 {
					t.Fatalf("long credential painted inside the eye button: %d changed pixels", different)
				}
			})
		}
	}
}
