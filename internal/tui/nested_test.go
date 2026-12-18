package tui

import (
	"slices"
	"testing"

	"github.com/villcabo/redmine-tui/internal/redmine"
)

// nestedList loads a list where #102 is a row of its own and also a child of #42.
func nestedList(t *testing.T) *Model {
	t.Helper()
	deploy := childOf(102, 42, "Deploy", redmine.Status{ID: 1, Name: "New"})
	api := &fakeAPI{issues: append([]redmine.Issue{deploy}, listIssues()...), tree: familyTree(), issue: detailIssue()}
	m := newTestModel(api, Options{})
	settle(t, m, m.reloadList())
	return m
}

func visibleIDs(m *Model) []int {
	ids := make([]int, 0, len(m.list.visible))
	for _, r := range m.list.visible {
		ids = append(ids, r.issue.ID)
	}
	return ids
}

func TestListShowsAnExpandedChildOnce(t *testing.T) {
	m := nestedList(t)
	if got, want := visibleIDs(m), []int{102, 42, 43, 44}; !slices.Equal(got, want) {
		t.Fatalf("collapsed rows = %v, want %v", got, want)
	}

	press(t, m, "down", "right")
	if got, want := visibleIDs(m), []int{42, 101, 103, 102, 43, 44}; !slices.Equal(got, want) {
		t.Fatalf("expanded rows = %v, want %v", got, want)
	}
	if is := m.list.selected(); is == nil || is.ID != 42 {
		t.Fatalf("the cursor must stay on #42, got %v", is)
	}

	press(t, m, "left")
	if got, want := visibleIDs(m), []int{102, 42, 43, 44}; !slices.Equal(got, want) {
		t.Fatalf("collapsed again rows = %v, want %v", got, want)
	}
	if is := m.list.selected(); is == nil || is.ID != 42 {
		t.Fatalf("the cursor must stay on #42 after collapsing, got %v", is)
	}
}

func TestQuickFilterKeepsARowWhoseExpandedParentDoesNotMatch(t *testing.T) {
	m := nestedList(t)
	press(t, m, "down", "right", "/")
	typeText(t, m, "deploy")

	if got, want := visibleIDs(m), []int{102}; !slices.Equal(got, want) {
		t.Fatalf("filtered rows = %v, want %v", got, want)
	}
}

func TestFilteredCountIncludesRowsShownUnderTheirParent(t *testing.T) {
	m := nestedList(t)
	press(t, m, "down", "right", "/")
	typeText(t, m, "website") // #102, #42 and #43; #44 is in another project

	if got := m.list.topLevelVisible(); got != 3 {
		t.Fatalf("the count must include #102 shown under #42, got %d", got)
	}
}

func TestReloadFollowsARowThatMovedUnderItsParent(t *testing.T) {
	m := nestedList(t)
	m.list.expanded[42] = true

	press(t, m, "r")

	if is := m.list.selected(); is == nil || is.ID != 102 {
		t.Fatalf("the cursor must follow #102 under #42, got %v", is)
	}
}
