// Command kdh plays the game without a window. Each line of its input is one
// move in JSON. See "Playing by text" in docs/tech.md.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"

	"knifedrop/engine"
	"knifedrop/internal/play"
)

const usage = `kdh plays the game without a window. Run it from the project's folder.

  echo '{"enter":2}' | kdh -pack test           play from a seed
  echo '{"enter":2}' | kdh -new -log try       start a log, and keep the run
  echo '{"end":true}' | kdh -log try            go on with it
  kdh -log try -window                          watch it in the real game, and play on there
  kdh -replay try                               see it again
  game -export dist/saved                       export a player profile to a new folder
  kdh -save dist/saved/current.json             go on with the exported copy
  kdh testdata/kdh/*.jsonl                      run tests. Use - for one from stdin

To see what you can do, send {"look":"choices"}.

`

type options struct {
	play.Setup
	luaFile, log, replay, save string
	past                       []engine.Command
	fresh, window, fast        bool
	given                      map[string]bool
	tests                      []string
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, in *os.File, out io.Writer) error {
	o, err := parse(args)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	files := os.DirFS(".")
	switch {
	case len(o.tests) > 0:
		return test(files, o.tests, in, out)
	case o.replay != "":
		return play.Replay(files, play.Logs, o.replay, out)
	}
	return o.play(files, in, out)
}

func parse(args []string) (options, error) {
	o := options{given: map[string]bool{}}
	flags := flag.NewFlagSet("kdh", flag.ContinueOnError)
	flags.Usage = func() { fmt.Fprint(flags.Output(), usage); flags.PrintDefaults() }
	flags.StringVar(&o.Pack, "pack", "core", "the content to play: core or test")
	flags.Uint64Var(&o.Seed, "seed", 7, "decides every card, roll and room")
	flags.StringVar(&o.Class, "class", "", "who to play, by its key in Lua")
	flags.StringVar(&o.Chapter, "chapter", "", "where to start, by its key in Lua")
	flags.StringVar(&o.Lua, "lua", "", "a scene to start from, as a Lua table")
	flags.StringVar(&o.luaFile, "lua-file", "", "the same, from a file")
	flags.StringVar(&o.save, "save", "", "an exported current.json or last-run.json, read without changing it")
	flags.BoolVar(&o.fresh, "new", false, "start the log")
	flags.StringVar(&o.log, "log", "", "a name for a run to keep")
	flags.StringVar(&o.replay, "replay", "", "a log to see again")
	flags.BoolVar(&o.window, "window", false, "with -log, show the run in the real game. The window stays open for your next commands")
	flags.BoolVar(&o.fast, "fast", false, "with -window, go straight to the end of each animation")
	if err := flags.Parse(args); err != nil {
		return o, err
	}
	o.tests = flags.Args()
	flags.Visit(func(f *flag.Flag) { o.given[f.Name] = true })
	return o, o.sane()
}

// Sane refuses a flag that would do nothing.
func (o options) sane() error {
	for name, value := range map[string]string{"save": o.save, "replay": o.replay, "log": o.log, "lua-file": o.luaFile} {
		if o.given[name] && value == "" {
			return fmt.Errorf("-%s is empty. Say which one", name)
		}
	}
	return o.together()
}

// Together refuses flags that don't go with each other.
func (o options) together() error {
	switch {
	case len(o.tests) > 0 && len(o.given) > 0:
		return errors.New("a test says everything itself, so leave out the flags")
	case o.given["replay"] && len(o.given) > 1:
		return errors.New("-replay doesn’t go with other flags")
	case o.fresh && o.log == "":
		return errors.New("-new needs -log and a name")
	case o.window && o.log == "":
		return errors.New("-window needs -log and a name")
	case o.fast && !o.window:
		return errors.New("-fast needs -window. Without a window, nothing moves")
	}
	return o.starts()
}

// Starts refuses two answers to how a run starts.
func (o options) starts() error {
	start := o.any("seed", "class", "chapter", "lua", "lua-file")
	switch {
	case o.given["log"] && !o.fresh && (start || o.any("pack", "save")):
		return errors.New("this log already says how the run starts. Leave out the other flags, or add -new to start one")
	case o.given["save"] && start:
		return errors.New("a save already says how the run starts. Leave out the other flags")
	case o.Lua != "" && o.luaFile != "":
		return errors.New("use -lua or -lua-file, not both")
	}
	return nil
}

func (o options) any(names ...string) bool {
	for _, name := range names {
		if o.given[name] {
			return true
		}
	}
	return false
}

func (o options) play(files fs.FS, in *os.File, out io.Writer) error {
	text, err := piped(in)
	if err != nil {
		return err
	}
	if err := errors.Join(o.scene(), o.saved(files, out)); err != nil {
		return err
	}
	if o.log == "" {
		return o.once(files, text, out)
	}
	return o.kept(files, text, out)
}

// Once plays without keeping anything.
func (o options) once(files fs.FS, text []byte, out io.Writer) error {
	t, err := o.Open(files)
	if err != nil {
		return err
	}
	if err := t.Follow(o.past, nil); err != nil {
		return err
	}
	return t.Play("stdin", text, out, nil)
}

// Scene puts the text of the file in the setup, so that a log has all of it.
func (o *options) scene() error {
	if o.luaFile == "" {
		return nil
	}
	lua, err := os.ReadFile(o.luaFile)
	o.Lua = string(lua)
	return err
}

// Saved copies a run from the real game. It only ever reads that file.
func (o *options) saved(files fs.FS, out io.Writer) error {
	if o.save == "" {
		return nil
	}
	data, err := os.ReadFile(o.save)
	if err != nil {
		return err
	}
	warning, err := o.Setup.Copy(files, data, &o.past)
	if warning != "" {
		fmt.Fprintln(out, "Warning: "+warning)
	}
	return err
}

func (o options) open(files fs.FS) (*play.Log, error) {
	if o.fresh {
		return play.Create(files, play.Logs, o.log, o.Setup, o.past...)
	}
	return play.Continue(files, play.Logs, o.log)
}

// Test runs every file, also after one goes wrong.
func test(files fs.FS, names []string, in io.Reader, out io.Writer) error {
	var wrong []error
	for _, name := range names {
		text, err := read(name, in)
		if err != nil {
			wrong = append(wrong, err)
			continue
		}
		n, err := play.Test(files, name, text)
		if err != nil {
			wrong = append(wrong, err)
			continue
		}
		fmt.Fprintf(out, "%s passed. Things checked: %d\n", name, n)
	}
	if len(wrong) > 0 {
		wrong = append(wrong, fmt.Errorf("tests that failed: %d of %d", len(wrong), len(names)))
	}
	return errors.Join(wrong...)
}

func read(name string, in io.Reader) ([]byte, error) {
	if name == "-" {
		return io.ReadAll(in)
	}
	return os.ReadFile(name)
}

// Piped reads all the moves at once, from a pipe or a file. Anything else, such
// as a terminal or the open socket that some tools start programs with, might
// never end. So it isn't read, and the position shows at once.
func piped(in *os.File) ([]byte, error) {
	info, err := in.Stat()
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSocket != 0 {
		fmt.Fprintln(os.Stderr, "No moves were read. To send some, use a pipe: echo '{\"end\":true}' | kdh")
	}
	if info.Mode()&os.ModeNamedPipe == 0 && !info.Mode().IsRegular() {
		return nil, nil
	}
	return io.ReadAll(in)
}
