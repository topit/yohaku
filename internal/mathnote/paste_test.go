package mathnote_test

import (
	"testing"

	"yohaku/internal/mathnote"
)

func TestRenamePaste(t *testing.T) {
	for _, tc := range []struct{ name, input, want string }{
		{"reserve later names", "  x1\t= 2\nx2=x1 × 3\nx1 + x2", "  x4\t= 2\nx2=x4 × 3\nx4 + x2"},
		{"sequential references", "x1 + 1\nx1=x1+1\nx1=x1+2\nx1", "x1 + 1\nx2=x1+1\nx4=x2+2\nx4"},
		{"no cascading substitution", "x1=1\nx3=2\nmax(x1,x3,x10) + x1 = 3 # x1", "x2=1\nx4=2\nmax(x2,x4,x10) + x2 = 3 # x1"},
		{"names", "cost=1\nfee09=cost\nx99=fee09 ÷ 2", "cost1=1\nfee10=cost1\nx100=fee10 ÷ 2"},
		{"prose", "x1=5\n型号 x1 备注\nx1, test\n卡x1 + tax1 + x1_\n# x1 + 1\n\"x1 + 1\"\nx1 == 3", "x2=5\n型号 x1 备注\nx1, test\n卡x1 + tax1 + x1_\n# x1 + 1\n\"x1 + 1\"\nx2 == 3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			used := map[string]bool{"x1": true, "x3": true, "cost": true, "fee09": true, "x99": true}
			if got := mathnote.RenamePaste(tc.input, "", used); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
