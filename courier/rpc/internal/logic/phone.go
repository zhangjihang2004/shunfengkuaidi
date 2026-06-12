package logic

import "regexp"

var phoneRe = regexp.MustCompile(`^1[3-9]\d{9}$`)
