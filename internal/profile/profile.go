package profile

import (
	"strconv"
	"strings"
)

func quote(s string) string { return strconv.Quote(strings.TrimSpace(s)) }
