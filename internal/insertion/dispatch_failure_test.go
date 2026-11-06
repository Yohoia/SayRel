package insertion

import "testing"

type panickingBackend struct {
	fakeBackend
	copied bool
}

func (b *panickingBackend) InsertText(string) int32         { panic("synthetic dispatch failure") }
func (b *panickingBackend) ClipboardWriteText(string) error { b.copied = true; return nil }

func TestDispatchPanicIsReportedWithoutAnotherPaste(t *testing.T) {
	b := &panickingBackend{fakeBackend: fakeBackend{available: true, states: []string{snapshotJSON("", 0), snapshotJSON("text ", 5)}}}
	out := New(b).InsertText("text", InsertOptions{})
	if out.OK || out.Verification != VerificationUnknown || out.Error != "native-dispatch-error" || b.copied {
		t.Fatalf("dispatch exception was treated as success or retried: %+v", out)
	}
}
