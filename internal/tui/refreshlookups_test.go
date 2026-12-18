package tui

import (
	"errors"
	"testing"
)

func TestRefreshAlsoReloadsStatusesAndPriorities(t *testing.T) {
	for _, k := range []string{"f5", "r"} {
		t.Run(k, func(t *testing.T) {
			m, api := treeList(t)

			press(t, m, k)

			if api.statusCalls != 1 || api.priorityCalls != 1 {
				t.Fatalf("%s asked for statuses %d and priorities %d times, want 1 each", k, api.statusCalls, api.priorityCalls)
			}
		})
	}
}

func TestReloadedStatusesDropTheOnesDeletedInRedmine(t *testing.T) {
	m, _ := treeList(t)
	if _, ok := m.statuses[6]; !ok {
		t.Fatal("precondition: status 6 is known")
	}

	m.Update(statusesMsg{statuses: testStatuses()[:4]})

	if _, ok := m.statuses[6]; ok {
		t.Error("a status that is gone must not stay known")
	}
	if len(m.statusList) != 4 || m.statuses[5].IsClosed != true {
		t.Errorf("statuses = %v, list = %v", m.statuses, m.statusList)
	}
}

func TestFailedStatusReloadKeepsWhatWasKnown(t *testing.T) {
	m, _ := treeList(t)

	m.Update(statusesMsg{err: errors.New("boom")})
	m.Update(prioritiesMsg{err: errors.New("boom")})

	if len(m.statuses) != len(testStatuses()) || len(m.statusList) != len(testStatuses()) {
		t.Errorf("statuses lost after an error: %v", m.statuses)
	}
	if len(m.priorities) != len(testPriorities()) {
		t.Errorf("priorities lost after an error: %v", m.priorities)
	}
}
