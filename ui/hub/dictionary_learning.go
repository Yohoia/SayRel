package hub

import "context"

// RefreshDictionaryLearning reloads durable words after automatic learning or
// undo. There is no local candidate queue or confirmation API.
func (a *App) RefreshDictionaryLearning() {
	if a.library != nil {
		if words, err := a.library.ListDictionary(context.Background()); err == nil {
			a.words = words
		} else {
			a.ShowToast("无法加载词典，请重试。", ToastError)
		}
	}
	a.invalidate()
}
