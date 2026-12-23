// Package evidencetest keeps aggregate-view subject coverage assertions in one
// place. It is intended for package-local domain tests, not wire transport.
package evidencetest

import (
	"reflect"
	"slices"
	"testing"

	"github.com/ml8s/mingligo/pkg/evidence"
)

// Subjects returns the unique subject keys in view order.
func Subjects(items []evidence.SubjectEvidence) []string {
	seen := make(map[string]bool, len(items))
	subjects := make([]string, 0, len(items))
	for _, item := range items {
		if seen[item.Subject] {
			continue
		}
		subjects = append(subjects, item.Subject)
		seen[item.Subject] = true
	}
	return subjects
}

// RequireSubjects asserts an exact domain-owned subject sequence.
func RequireSubjects(t testing.TB, got, want []string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("subjects=%v, want %v", got, want)
	}
}

// RequireRegistrySubjects compares the view subject set with the complete
// registry-owned subject set for one aggregate output, ignoring order.
func RequireRegistrySubjects(
	t testing.TB,
	output evidence.SubjectOutput,
	got []string,
) {
	t.Helper()
	want, err := evidence.SubjectKeysForOutput(output)
	if err != nil {
		t.Fatalf("registry subjects for %q: %v", output, err)
	}
	sortedGot := slices.Clone(got)
	sortedWant := slices.Clone(want)
	slices.Sort(sortedGot)
	slices.Sort(sortedWant)
	if !reflect.DeepEqual(sortedGot, sortedWant) {
		t.Fatalf("registry subjects for %q=%v, want %v", output, sortedGot, sortedWant)
	}
}
