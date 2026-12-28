// Go 1.26 | loandesk.test | Go runtime
package main

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	const want = `Loaded 12 books from ../../books.csv
Records 12
Sequential 7
Channel 7
Mutex 7
Every ID seen once: true
Cancelled run stopped
Members 3 tried 12 books each
Borrowed 7, rejected 29
Available after simulation 0
Available after returns 7
`
	for _, workers := range []int{1, 2, 8} {
		var out bytes.Buffer
		if err := run(&out, "../../books.csv", workers, 3); err != nil {
			t.Fatal(err)
		}
		if out.String() != want {
			t.Errorf("%d workers: got\n%swant\n%s", workers, out.String(), want)
		}
	}
}

func TestInvalidFlags(t *testing.T) {
	for _, test := range []struct {
		workers int
		members int
		want    string
	}{
		{0, 3, "-workers must be at least 1, got 0"},
		{4, -1, "-members must be at least 1, got -1"},
	} {
		var out bytes.Buffer
		err := run(&out, "../../books.csv", test.workers, test.members)
		if err == nil || err.Error() != test.want || out.Len() != 0 {
			t.Errorf("got error %v and output %q, want %q and no output", err, out.String(), test.want)
		}
	}
}
