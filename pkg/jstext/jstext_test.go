package jstext

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMask(t *testing.T) {
	for _, tc := range []struct{ src, code, all string }{
		{"a // b\nc", "a     \nc", "a     \nc"},
		{"a /* b\n */ c", "a     \n    c", "a     \n    c"},
		{`x('http://a', 1)`, `x('http://a', 1)`, `x('        ', 1)`},
		{`route(/\/api\//, y) // z`, `route(/\/api\//, y)     `, `route(/        , y)     `},
		{`a / b / c // d`, `a / b / c     `, `a / b / c     `},
		{"`a\n// b` + c", "`a\n// b` + c", "` \n    ` + c"},
	} {
		require.Equal(t, tc.code, Mask(tc.src, false))
		require.Equal(t, tc.all, Mask(tc.src, true))
	}
}
