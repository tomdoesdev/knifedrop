package link

import (
	"bufio"
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// A Server is the window's end. The game asks it for a line when it wants one,
// and never waits for it.
type Server struct {
	hello    Hello
	listener net.Listener
	path     string
	turn     chan struct{} // one command at a time, so that two don't mix

	mu      sync.Mutex
	status  Status
	beat    int // how often the game has said how it is
	next    *Line
	guest   *guest
	closing bool
}

// A Line is one typed line. The game answers it once, or says not now.
type Line struct {
	Text  string
	First bool // of its command
	Close bool // the window, and there's no text
	from  *guest
}

// Listen needs the log's lock. So nobody else can be using an old socket, and
// it can go.
func Listen(folder string, hello Hello) (*Server, error) {
	if !Works {
		return nil, ErrSystem
	}
	path, err := Place(folder)
	if err != nil {
		return nil, err
	}
	if err := Private(folder); err != nil {
		return nil, err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	l, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	s := &Server{hello: hello, listener: l, path: path, turn: make(chan struct{}, 1)}
	go s.accept()
	return s, nil
}

// Say is how the window is now. If the game hangs, this stops, and kdh hears
// nothing more.
func (s *Server) Say(now Status) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status = now
	s.beat++
}

// Next takes the line that somebody has sent, if there's one. It's gone from
// here then, whatever the game does with it.
func (s *Server) Next() *Line {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.next
	s.next = nil
	return l
}

// There checks if kdh is still waiting for this line. It asks the system, since
// what this program has heard so far can be old news.
func (l *Line) There() bool { return there(l.from.conn) }

// Answer ends this line. The next one isn't the first any more.
func (l *Line) Answer(a Answer) {
	l.from.begun.Store(true)
	l.from.say(note{Answer: &a})
}

func (l *Line) NotNow() { l.from.say(note{NotNow: true}) }

// Close stops taking lines, lets go of the log, and only then tells kdh. So
// whoever hears that the window has closed can play on by text at once.
func (s *Server) Close(release func() error) error {
	s.mu.Lock()
	s.closing = true
	g := s.guest
	s.mu.Unlock()
	err := errors.Join(s.listener.Close(), release())
	if g != nil {
		g.leave()
	}
	return err
}

func (s *Server) accept() {
	for {
		c, err := s.listener.Accept()
		if err != nil {
			return
		}
		go s.welcome(c)
	}
}

// Welcome waits a little, because the last command may only just have ended.
func (s *Server) welcome(c net.Conn) {
	g := &guest{server: s, conn: c, notes: make(chan note, 8), gone: make(chan struct{}), bye: make(chan struct{}), done: make(chan struct{})}
	select {
	case s.turn <- struct{}{}:
	case <-time.After(every / 2):
		g.write(note{Busy: true})
		_ = c.Close()
		return
	}
	defer func() { <-s.turn }()
	if s.enter(g) {
		go g.listen()
		g.run()
	}
	_ = c.Close()
	s.leave(g)
	close(g.done)
}

func (s *Server) enter(g *guest) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closing {
		s.guest = g
		g.beat = s.beat // what the game said before this is old news
	}
	return !s.closing
}

// Leave forgets a line that nobody has played yet.
func (s *Server) leave(g *guest) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.guest == g {
		s.guest = nil
	}
	if s.next != nil && s.next.from == g {
		s.next = nil
	}
}

// A guest is one command that's connected.
type guest struct {
	server *Server
	conn   net.Conn
	notes  chan note
	gone   chan struct{} // it has hung up
	bye    chan struct{} // the window is closing
	done   chan struct{}
	begun  atomic.Bool // it has an answer
	sent   Status
	beat   int
	at     time.Time
}

func (g *guest) say(n note) {
	select {
	case g.notes <- n:
	case <-g.done:
	}
}

// Leave lets it read its last answer.
func (g *guest) leave() {
	close(g.bye)
	select {
	case <-g.done:
	case <-time.After(every):
	}
}

func (g *guest) listen() {
	defer close(g.gone)
	in := bufio.NewReader(g.conn)
	for {
		text, err := in.ReadBytes('\n')
		var a ask
		if err != nil || json.Unmarshal(text, &a) != nil {
			return
		}
		g.server.mu.Lock()
		g.server.next = &Line{Text: a.Line, First: !g.begun.Load(), Close: a.Close, from: g}
		g.server.mu.Unlock()
	}
}

func (g *guest) run() {
	if !g.write(note{Hello: &g.server.hello}) {
		return
	}
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-g.gone:
			return
		case <-g.bye:
			g.flush()
			return
		case n := <-g.notes:
			g.sent = Status{} // whatever it was, kdh needs to hear it again
			g.write(n)
		case <-tick.C:
			g.news()
		}
	}
}

func (g *guest) flush() {
	for {
		select {
		case n := <-g.notes:
			g.write(n)
		default:
			return
		}
	}
}

// News goes out when something changes, and now and then while it doesn't. But
// it never goes out for a game that hasn't moved since.
func (g *guest) news() {
	g.server.mu.Lock()
	now, beat := g.server.status, g.server.beat
	g.server.mu.Unlock()
	if beat == g.beat || now == g.sent && time.Since(g.at) < every {
		return
	}
	g.sent, g.beat, g.at = now, beat, time.Now()
	g.write(note{Status: &now})
}

func (g *guest) write(n note) bool {
	text, err := json.Marshal(n)
	if err != nil {
		return false
	}
	_ = g.conn.SetWriteDeadline(time.Now().Add(every))
	_, err = g.conn.Write(append(text, '\n'))
	return err == nil
}
