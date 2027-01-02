package play

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

// A Mistake says which line went wrong, and how many after it weren't played.
type Mistake struct {
	Name          string
	Line, Skipped int
	Err           error
}

func (m *Mistake) Error() string {
	text := fmt.Sprintf("%s line %d: %v", m.Name, m.Line, m.Err)
	if m.Skipped > 0 {
		text += fmt.Sprintf("\nStopped here. Lines not played: %d", m.Skipped)
	}
	return text
}

func (m *Mistake) Unwrap() error { return m.Err }

// Lines does each line in order, and stops at the first mistake. Empty lines
// don't count as anything, because shells like to add them.
func Lines(name string, text []byte, do func([]byte) error) error {
	all := bytes.Split(text, []byte("\n"))
	for i, l := range all {
		if len(bytes.TrimSpace(l)) == 0 {
			continue
		}
		if err := do(l); err != nil {
			return &Mistake{name, i + 1, filled(all[i+1:]), err}
		}
	}
	return nil
}

func filled(all [][]byte) (n int) {
	for _, l := range all {
		if len(bytes.TrimSpace(l)) > 0 {
			n++
		}
	}
	return n
}

// Opening is what happened as a scene began, until the first move.
func (t *Table) Opening() string {
	if len(t.began) == 0 || t.run.View().Number != 1 {
		return ""
	}
	return strings.Join(append([]string{"The scene begins"}, t.began...), "\n")
}

// Play does a batch of lines and then shows the position once, also after a
// mistake, because the moves before it stand.
func (t *Table) Play(name string, text []byte, out io.Writer, keep Recorder) error {
	if text := t.Opening(); text != "" {
		fmt.Fprintln(out, text)
	}
	err := Lines(name, text, func(l []byte) error {
		reply, err := t.Do(l, keep)
		if err == nil {
			fmt.Fprintln(out, reply.Text)
		}
		return err
	})
	fmt.Fprintln(out, t.Position())
	return err
}
