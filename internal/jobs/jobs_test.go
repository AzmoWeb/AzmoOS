package jobs

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestLowPriorityCommands(t *testing.T) {
	if _, err := exec.LookPath("nice"); err != nil {
		t.Skip("nice absent")
	}
	for _, low := range []bool{false, true} {
		r := NewRunner()
		r.LowPriority = func() bool { return low }
		done := make(chan bool, 1)
		// « nice » sans argument affiche la priorité du processus.
		if err := r.Start("test", "prio", "x", []Step{{Cmd: []string{"nice"}}}, func(ok bool) { done <- ok }); err != nil {
			t.Fatal(err)
		}
		select {
		case ok := <-done:
			if !ok {
				t.Fatal("commande en échec")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("délai dépassé")
		}
		j, _ := r.Get("test:prio")
		lines := strings.Fields(j.Log)
		got := lines[len(lines)-1]
		want := "0"
		if low {
			want = "10"
		}
		if got != want {
			t.Fatalf("priorité basse=%v : nice=%s, attendu %s\n%s", low, got, want, j.Log)
		}
	}
}
