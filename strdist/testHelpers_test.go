package strdist_test

import (
	"testing"

	"github.com/nickwells/strdist.mod/v2/strdist"
	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

// finderChecker is a test Helper function that calls the finder function and
// checks the results
func finderChecker(t *testing.T, tID, target string, pop []string,
	f *strdist.Finder, exp []string,
) {
	t.Helper()

	act := f.FindStrLike(target, pop...)
	if testhelper.DiffSliceString(t, tID, "strings like "+target, act, exp) {
		t.Logf("\t: comparing: %q", target)
		t.Logf("\t:   against: %#v", pop)
		t.Errorf("\t: results are unexpected\n")
	}
}

// finderCheckerMaxN is a test Helper function that calls the limited results
// finder function and checks the results
func finderCheckerMaxN(t *testing.T, tID, target string, pop []string,
	n int, f *strdist.Finder, exp []string,
) {
	t.Helper()

	act := f.FindNStrLike(n, target, pop...)
	if testhelper.DiffSliceString(t, tID, "strings like "+target, act, exp) {
		t.Logf("\t:   comparing: %q", target)
		t.Logf("\t:     against: %#v", pop)
		t.Logf("\t: max results: %d", n)
		t.Errorf("\t: results are unexpected\n")
	}
}
