package inputs

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/render"
)

// TestChainedSource_DeliversOnlyFromPoll: garnish crashed on 2026-12-17 with
// "concurrent map writes" in Tree.handlePageResult, because two levels' pages
// finished on their workers at the same moment and each wrote to the Tree.
// Many rows expand at once here and every page finishes together; nothing may
// reach the Tree until it polls on its own goroutine.
func TestChainedSource_DeliversOnlyFromPoll(t *testing.T) {
	const parents = 24
	release := make(chan struct{})
	var fetched sync.WaitGroup
	fetched.Add(parents)
	s := &ChainedSource{
		Cols: []TreeColumn{{Title: "Name", Field: "name"}},
		Levels: []ChainLevel{
			{Name: "users", Fetch: func(Row, int, int) (Page, error) {
				rows := make([]Row, parents)
				for i := range rows {
					rows[i] = Row{Key: RowKey(fmt.Sprint(i)), Label: fmt.Sprint("user ", i), Record: map[string]any{"id": fmt.Sprint(i)}}
				}
				return Page{Items: rows, Total: parents}, nil
			}},
			{Name: "groups", Fetch: func(p Row, _, _ int) (Page, error) {
				<-release
				defer fetched.Done()
				return Page{Items: []Row{{Key: RowKey(fmt.Sprint("g", p.Record["id"])), Label: "group"}}, Total: 1}, nil
			}},
		},
	}
	tt := NewTree("chain")
	tt.HideRoot = true
	tt.SetSource(s)
	frame := func() { tt.Update(); tt.Layout(render.Rect{W: 400, H: 3000}) }
	loaded := func(label string) (n int) {
		for _, node := range tt.VisibleNodes() {
			if node.Label == label {
				n++
			}
		}
		return n
	}
	until := func(what string, ok func() bool) {
		t.Helper()
		for end := time.Now().Add(5 * time.Second); !ok(); time.Sleep(time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("%s never happened", what)
			}
			frame()
		}
	}
	until("the first page", func() bool { return loaded("user 0") == 1 })
	for i := 0; i < parents; i++ {
		if !tt.ExpandKey(RowKey(fmt.Sprintf("L0/%d", i))) {
			t.Fatalf("row %d did not expand", i)
		}
	}
	close(release)
	fetched.Wait()
	time.Sleep(20 * time.Millisecond) // let every worker hand its page over
	if n := loaded("group"); n != 0 {
		t.Fatalf("%d pages reached the Tree without a poll", n)
	}
	until("every group", func() bool { return loaded("group") == parents })
}

// TestChainedSource_WritesPublishOnlyFromPoll: a level write that finishes on
// a worker changes the Tree from Poll too; one that finishes at once applies
// before the call returns.
func TestChainedSource_WritesPublishOnlyFromPoll(t *testing.T) {
	for _, async := range []bool{false, true} {
		finished := make(chan struct{})
		s := &ChainedSource{Levels: []ChainLevel{{
			Name:  "users",
			Fetch: func(Row, int, int) (Page, error) { return Page{}, nil },
			Insert: func(_ Row, _ map[string]string, done func(RowKey, error)) {
				if !async {
					done("new", nil)
					close(finished)
					return
				}
				go func() { time.Sleep(5 * time.Millisecond); done("new", nil); close(finished) }()
			},
		}}}
		published, answered := 0, 0
		defer s.Changes().Subscribe(func(Change) { published++ })()
		s.InsertUnder("", map[string]string{"name": "a"}, func(RowKey, error) { answered++ })
		<-finished
		want := 1
		if async {
			want = 0
		}
		if published != want || answered != want {
			t.Errorf("async=%v before Poll: published %d, answered %d, want %d", async, published, answered, want)
		}
		s.Poll()
		if published != 1 || answered != 1 {
			t.Errorf("async=%v after Poll: published %d, answered %d, want 1", async, published, answered)
		}
	}
}
