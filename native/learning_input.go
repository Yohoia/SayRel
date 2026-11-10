package native

import "sync"

var learningInputOnce sync.Once
var learningInputErr error
var captureLearningInput func(int32) *byte
var readLearningInput func(uint64, int32, string) *byte
var releaseLearningInput func(uint64)
var freeLearningInputString func(*byte)

func loadLearningInput() error {
	learningInputOnce.Do(func() {
		l, err := load("LearningInputHelper")
		if err != nil {
			learningInputErr = err
			return
		}
		for _, b := range []struct {
			name string
			fn   any
		}{
			{"captureLearningInput", &captureLearningInput}, {"readLearningInput", &readLearningInput},
			{"releaseLearningInput", &releaseLearningInput}, {"freeLearningInputString", &freeLearningInputString},
		} {
			if err := l.sym(b.fn, b.name); err != nil {
				learningInputErr = err
				return
			}
		}
	})
	return learningInputErr
}
func learningInputString(ptr *byte) string {
	if ptr == nil {
		return ""
	}
	defer freeLearningInputString(ptr)
	return goString(ptr)
}
func CaptureLearningInput(timeout int32) (string, error) {
	if err := loadLearningInput(); err != nil {
		return "", err
	}
	return learningInputString(captureLearningInput(timeout)), nil
}
func ReadCapturedLearningInput(handle uint64, timeout int32, holding string) (string, error) {
	if err := loadLearningInput(); err != nil {
		return "", err
	}
	return learningInputString(readLearningInput(handle, timeout, holding)), nil
}
func ReleaseLearningInput(handle uint64) {
	if loadLearningInput() == nil {
		releaseLearningInput(handle)
	}
}
