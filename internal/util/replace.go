package util

import "strings"

func ReplaceString(text string) string {
	return strings.Replace(text, "-", "", -1)
}
