package play

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// Saved is a run as the real game keeps it, and as it records a finished one.
func saved(t *testing.T) (run *Table, save, recording []byte) {
	t.Helper()
	s := setup
	run, err := s.Open(os.DirFS(project))
	check.NoError(t, err)
	check.NoError(t, run.Play("moves", []byte(opening), io.Discard, nil))
	save, err = run.run.Save()
	check.NoError(t, err)
	recording, err = json.Marshal(run.run.Recording())
	check.NoError(t, err)
	return run, save, recording
}

// A copy of a save is the same run, with the same luck to come. It can go on
// in a log, which then doesn't need the save.
func TestCopiesASave(t *testing.T) {
	run, save, recording := saved(t)
	for _, data := range [][]byte{save, recording} {
		s := Setup{Pack: "test"}
		var past []engine.Command
		warning, err := s.Copy(os.DirFS(project), data, &past)
		check.ErrorIf(t, err != nil || warning != "", "%q, %v", warning, err)
		dir := filepath.Join(t.TempDir(), "logs")
		l, err := Create(os.DirFS(project), dir, "copy", s, past...)
		check.NoError(t, err)
		check.NoError(t, l.Close())
		l, err = Continue(os.DirFS(project), dir, "copy")
		check.NoError(t, err)
		a, err := l.run.Fingerprint()
		check.NoError(t, err)
		b, err := run.run.Fingerprint()
		check.ErrorIf(t, err != nil || a != b, "the copy is another run")
	}
}

// The moves before one that's gone are still worth having.
func TestCopyStopsAtAMoveThatIsGone(t *testing.T) {
	run, _, recording := saved(t)
	moves := len(run.run.Recording().Commands)
	var rec engine.Recording
	check.NoError(t, json.Unmarshal(recording, &rec))
	rec.Commands[moves-1].Target = 9999
	data, err := json.Marshal(rec)
	check.NoError(t, err)
	s := Setup{Pack: "test"}
	var past []engine.Command
	warning, err := s.Copy(os.DirFS(project), data, &past)
	check.ErrorIf(t, err != nil || len(past) != moves-1, "%d of %d moves, %v", len(past), moves, err)
	check.ErrorIf(t, !strings.Contains(warning, fmt.Sprintf("move %d of %d isn’t possible", moves, moves)), "%q", warning)
}

func TestCopySaysWhatChanged(t *testing.T) {
	_, save, recording := saved(t)
	for name, c := range map[string]struct {
		data       []byte
		from, to   string
		warns, why string
	}{
		"content":  {save, `name="Cut", damage=7`, `name="Cut", damage=8`, "content has changed", ""},
		"gone":     {save, `deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"}`, `deck={"guard","guard"}`, "move 1 of", ""},
		"rules":    {[]byte(strings.Replace(string(recording), `"Version":`, `"Version":9`, 1)), "", "", "rules number 9", ""},
		"damaged":  {[]byte(strings.Replace(string(save), `"Seed":7`, `"Seed":8`, 1)), "", "", "", "damaged"},
		"class":    {[]byte(strings.Replace(string(recording), `"Class":"pugilist"`, `"Class":"monk"`, 1)), "", "", "", "another -pack"},
		"chapters": {[]byte(`["vault"]`), "", "", "", "isn’t a save"},
		"other":    {[]byte(`{}`), "", "", "", "isn’t a save"},
	} {
		s := Setup{Pack: "test"}
		var past []engine.Command
		warning, err := s.Copy(changedPack(t, c.from, c.to), c.data, &past)
		check.ErrorIf(t, !strings.Contains(warning, c.warns) || c.warns == "" && warning != "", "%s: warned %q", name, warning)
		check.ErrorIf(t, (c.why == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), c.why), "%s: %v", name, err)
	}
}
