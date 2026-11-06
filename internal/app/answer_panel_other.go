//go:build !darwin

package app

import "github.com/egoist/mygo"

// Other platforms retain the answer window's AlwaysOnTop option.
func setAnswerPanelLevel(*mygo.Window) {}
