package native

import (
	"errors"
	"sync"
)

var learningOnce sync.Once
var learningErr error
var learningText func(string) *byte
var learningTextFree func(*byte)

// LearningText runs LiquidType's pure Swift text functions. The dedicated helper
// has no input-reader side effects and owns/reclaims each JSON response locally.
func LearningText(request string) (string, error) {
	learningOnce.Do(func() {
		l, err := load("LearningHelper")
		if err != nil {
			learningErr = err
			return
		}
		if err = l.sym(&learningText, "learningText"); err != nil {
			learningErr = err
			return
		}
		learningErr = l.sym(&learningTextFree, "learningTextFree")
	})
	if learningErr != nil {
		return "", learningErr
	}
	ptr := learningText(request)
	if ptr == nil {
		return "", errors.New("native: invalid learning text request")
	}
	defer learningTextFree(ptr)
	return goString(ptr), nil
}
