package skipline

import "math"

var table [math.MaxUint8 + 1]bool

func init() {
	table['\n'] = true
	table['\r'] = true
}
