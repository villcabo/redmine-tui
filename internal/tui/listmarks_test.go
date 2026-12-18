package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/villcabo/redmine-tui/internal/redmine"
)

func TestAssigneeColumnInAssignedToMe(t *testing.T) {
	tests := []struct {
		name      string
		anyone    bool
		expand    bool
		header    bool
		topName   bool
		childName bool
	}{
		{name: "collapsed hides the column", header: false},
		{name: "expanded paints children only", expand: true, header: true, childName: true},
		{name: "other views keep every name", anyone: true, header: true, topName: true},
		{name: "other views expanded", anyone: true, expand: true, header: true, topName: true, childName: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := treeList(t)
			if tt.anyone {
				m.list.f.assigned = userRef{}
			}
			if tt.expand {
				press(t, m, "right")
			}
			out := ansi.Strip(m.render())
			for _, c := range []struct {
				text string
				want bool
			}{{"Assignee", tt.header}, {"John Roe", tt.topName}, {"Ana Paz", tt.childName}} {
				if got := strings.Contains(out, c.text); got != c.want {
					t.Errorf("%q present = %t, want %t\n%s", c.text, got, c.want, out)
				}
			}
		})
	}
}

func TestAssigneeColumnWidthCountsOnlyPaintedNames(t *testing.T) {
	m, _ := treeList(t)
	m.list.issues[0].AssignedTo = &redmine.IDName{ID: 9, Name: "Alexander Montgomery"}
	press(t, m, "right")

	lay := m.list.layout(m.env(), 100)
	if got := lay.widths[colAssignee]; got != 8 {
		t.Fatalf("assignee width = %d, want 8: the top-level name is not painted", got)
	}
	m.list.f.assigned = userRef{}
	if got := m.list.layout(m.env(), 100).widths[colAssignee]; got != 18 {
		t.Fatalf("assignee width = %d, want 18 outside \"assigned to me\"", got)
	}
}

func TestParentMarkOnRowsWhoseParentIsLoaded(t *testing.T) {
	parent := testIssue(42, "Release", redmine.Status{ID: 1, Name: "New"})
	both := childOf(101, 42, "Certify", redmine.Status{ID: 1, Name: "New"})
	plain := childOf(102, 42, "Deploy", redmine.Status{ID: 1, Name: "New"})
	orphan := childOf(900, 77, "Orphan", redmine.Status{ID: 1, Name: "New"})
	api := &fakeAPI{issues: []redmine.Issue{parent, both, plain, orphan}, tree: familyTree(), issue: detailIssue()}
	m := newTestModel(api, Options{})
	settle(t, m, m.reloadList())

	out := ansi.Strip(m.render())
	containsAll(t, out, "↳ #42 +1 Certify", "↳ #42 Deploy")
	for _, bad := range []string{"#77", "↳ #42 Release", "↳ #42 Orphan"} {
		if strings.Contains(out, bad) {
			t.Errorf("unexpected %q\n%s", bad, out)
		}
	}
}

func TestParentMarkIsNotRepeatedOnRowsUnderTheirParent(t *testing.T) {
	m := nestedList(t)
	press(t, m, "down", "right")

	out := ansi.Strip(m.render())
	if strings.Contains(out, "↳") {
		t.Errorf("a row under its parent already has tree glyphs:\n%s", out)
	}
	containsAll(t, out, "└─ Deploy")
}

func TestParentMarkLetsTheSubjectTruncate(t *testing.T) {
	m := nestedList(t)
	m.list.issues[0].Subject = strings.Repeat("long ", 40)
	m.Update(windowSize(100, 30))

	out := ansi.Strip(m.render())
	containsAll(t, out, "↳ #42 long")
	for _, line := range strings.Split(out, "\n") {
		if w := ansiWidth(line); w > 100 {
			t.Fatalf("line is %d wide, over the 100 columns: %q", w, line)
		}
	}
}
