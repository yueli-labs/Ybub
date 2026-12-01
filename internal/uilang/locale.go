package uilang

import "sync/atomic"

// The desktop WebView resolves the user's preference against the OS language.
var english atomic.Bool

func SetEnglish(value bool) { english.Store(value) }
func Text(zh, en string) string {
	if english.Load() {
		return en
	}
	return zh
}
