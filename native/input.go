package native

import "sync"

var inputOnce sync.Once
var inputErr error

var (
	inputInsertText      func(text string) int32
	inputInsertRichText  func(html string, text string) int32
	inputDeleteBackward  func(count int32) int32
	inputGetSelectedText func(timeoutMs int32) *byte
	inputGetSelectedAX   func() *byte
	inputGetInputState   func(timeoutMs int32) *byte
)

func loadInput() error {
	inputOnce.Do(func() {
		l, err := load("InputHelper")
		if err != nil {
			inputErr = err
			return
		}
		for _, bind := range []struct {
			name string
			fn   any
		}{
			{"insertText", &inputInsertText},
			{"insertRichText", &inputInsertRichText},
			{"deleteBackward", &inputDeleteBackward},
			{"getSelectedText", &inputGetSelectedText},
			{"getSelectedTextAccessibility", &inputGetSelectedAX},
			{"getCurrentInputState", &inputGetInputState},
		} {
			if err := l.sym(bind.fn, bind.name); err != nil {
				inputErr = err
				return
			}
		}
	})
	return inputErr
}

// InputAvailable reports whether the InputHelper dylib loaded successfully.
func InputAvailable() bool {
	return loadInput() == nil
}

// InsertText pastes plain text into the focused element.
// Zero means the paste shortcut was dispatched; the caller verifies the target.
func InsertText(text string) int32 {
	if err := loadInput(); err != nil {
		return -1
	}
	return inputInsertText(text)
}

// InsertRichText pastes HTML plus a plain-text fallback.
func InsertRichText(html, text string) int32 {
	if err := loadInput(); err != nil {
		return -1
	}
	return inputInsertRichText(html, text)
}

// DeleteBackward deletes count characters backwards from the caret.
func DeleteBackward(count int32) int32 {
	if err := loadInput(); err != nil {
		return -1
	}
	return inputDeleteBackward(count)
}

// SelectedText reads the current selection, falling back to a synthetic copy.
func SelectedText(timeoutMs int32) (string, error) {
	if err := loadInput(); err != nil {
		return "", err
	}
	return copyCString(inputGetSelectedText(timeoutMs)), nil
}

// SelectedTextAccessibility reads only the accessibility selection, without
// the synthetic copy fallback.
func SelectedTextAccessibility() (string, error) {
	if err := loadInput(); err != nil {
		return "", err
	}
	return copyCString(inputGetSelectedAX()), nil
}

// CurrentInputState returns a JSON snapshot of the caret surroundings.
func CurrentInputState(timeoutMs int32) (string, error) {
	if err := loadInput(); err != nil {
		return "", err
	}
	return copyCString(inputGetInputState(timeoutMs)), nil
}
