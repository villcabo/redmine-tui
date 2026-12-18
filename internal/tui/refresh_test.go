package tui

import (
	"testing"
)

func (f *fakeAPI) listCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.queries)
}

func (f *fakeAPI) renameIssue(subject string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	is := *f.issue
	is.Subject = subject
	f.issue = &is
}

func TestRefreshFromTheDetailReloadsTheIssueAndTheListBehind(t *testing.T) {
	for _, k := range []string{"f5", "r"} {
		t.Run(k, func(t *testing.T) {
			m, api := treeList(t)
			press(t, m, "enter")
			before := api.listCalls()
			api.renameIssue("Renamed elsewhere")

			press(t, m, k)

			if d := m.active(); d == nil || d.issue == nil || d.issue.Subject != "Renamed elsewhere" {
				t.Fatalf("%s must reload the open issue", k)
			}
			if got := api.listCalls() - before; got != 1 {
				t.Fatalf("%s must reload the list behind the detail once, got %d requests", k, got)
			}
		})
	}
}

func TestRefreshWorksWhileTypingAQuickFilter(t *testing.T) {
	m, api := treeList(t)
	press(t, m, "/")
	typeText(t, m, "dark")
	before := api.listCalls()

	press(t, m, "f5")

	if got := api.listCalls() - before; got != 1 {
		t.Fatalf("f5 must reload the list once, got %d requests", got)
	}
	if !m.list.filtering {
		t.Error("f5 must leave the quick filter open")
	}
}

func TestRefreshWorksBehindADialog(t *testing.T) {
	m, api := treeList(t)
	press(t, m, "f")
	before := api.listCalls()

	press(t, m, "f5")

	if got := api.listCalls() - before; got != 1 {
		t.Fatalf("f5 must reload the list once, got %d requests", got)
	}
	if _, ok := m.modal.(*filtersModal); !ok {
		t.Errorf("f5 must leave the dialog open, got %T", m.modal)
	}
}

func TestRefreshFromTheSearchRunsItAgain(t *testing.T) {
	m, _ := treeList(t)
	settle(t, m, m.startSearch("crash"))
	gen := m.search.gen

	press(t, m, "f5")

	if m.search == nil || m.search.gen != gen+1 || m.search.query != "crash" {
		t.Fatal("f5 must run the search again")
	}
}
