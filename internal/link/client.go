package link

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"time"
)

var (
	// ErrSystem is for a system where nobody has made this work yet.
	ErrSystem = errors.New("-window doesn’t work on this system yet. Leave it out to play by text")
	// ErrBusy means that another command got there first.
	ErrBusy = errors.New("another command is using this window, so nothing was played. Try again when it’s done")
	// ErrLost means that the line was sent and only the log can say if it was
	// played.
	ErrLost = errors.New("the window closed or stopped before it answered")
	// ErrGone means that it was never played.
	ErrGone = errors.New("the window closed before it took this line, so the line wasn’t played")
)

// A Client is kdh's end.
type Client struct {
	Hello  Hello
	conn   net.Conn
	in     *bufio.Reader
	status Status
	limits
}

// Limits are how long to wait for a window that says nothing, and for a player
// who's in the middle of something.
type limits struct{ silence, player time.Duration }

// Dial reaches a window that's open or about to be. It tries until the time is
// up, or until stop has something to say.
func Dial(folder string, long time.Duration, stop <-chan error) (*Client, error) {
	path, err := Place(folder)
	if err != nil {
		return nil, err
	}
	end := time.Now().Add(long)
	conn, err := net.Dial("unix", path)
	for err != nil && time.Now().Before(end) {
		select {
		case err := <-stop:
			return nil, err
		case <-time.After(30 * time.Millisecond):
		}
		conn, err = net.Dial("unix", path)
	}
	if err != nil {
		return nil, err
	}
	return meet(conn, long)
}

// Meet waits for the first word. The system can connect to a window that's
// frozen, and then there won't be one.
func meet(conn net.Conn, long time.Duration) (*Client, error) {
	c := &Client{conn: conn, in: bufio.NewReader(conn), limits: limits{long, 0}}
	n, err := c.read()
	c.limits = limits{30 * time.Second, 30 * time.Second}
	if err == nil && n.Busy {
		err = ErrBusy
	}
	if err == nil && n.Hello == nil {
		err = errors.New("something else is using this window’s socket")
	}
	if err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	c.Hello = *n.Hello
	return c, nil
}

func (c *Client) Close() error { return c.conn.Close() }

// Moves is how many the log had when the last line went out.
func (c *Client) Moves() int { return c.status.Moves }

// Shut closes the window, whatever it's doing, and waits until it has.
func (c *Client) Shut() error {
	if err := c.send(ask{Close: true}); err != nil {
		return err
	}
	for {
		if _, err := c.read(); err != nil {
			return silent(err)
		}
	}
}

// Silent is an error only if nothing came. A connection that ends is an answer.
func silent(err error) error {
	if slow, ok := errors.AsType[net.Error](err); ok && slow.Timeout() {
		return errors.New("the window doesn’t answer, so it may still be open")
	}
	return nil
}

// Ask sends one line when the window can take it, and waits for the answer. An
// empty line asks where the run is.
func (c *Client) Ask(line string) (a Answer, err error) {
	for taken := false; !taken && err == nil; {
		a, taken, err = c.offer(line)
	}
	return a, err
}

func (c *Client) offer(line string) (a Answer, taken bool, err error) {
	if err := c.ready(); err != nil {
		return a, false, err
	}
	if c.send(ask{Line: line}) != nil {
		return a, false, ErrGone // not all of it got there
	}
	return c.answer()
}

// Ready waits as long as something is moving, because the window has its own
// limit for that. But it only waits so long for the player.
func (c *Client) ready() error {
	c.status = Status{}
	var since time.Time // when it became the player's turn to do something
	for !c.status.Ready {
		was := c.status.Player
		if err := c.hear(); err != nil {
			return err
		}
		if !was {
			since = time.Now()
		}
		if err := c.overdue(since); err != nil {
			return err
		}
	}
	return nil
}

func (c *Client) overdue(since time.Time) error {
	if c.status.Player && time.Since(since) > c.player {
		return fmt.Errorf("the line wasn’t played, because %s", c.status.Waiting)
	}
	return nil
}

func (c *Client) hear() error {
	n, err := c.read()
	if err != nil {
		return unplayed(err)
	}
	if n.Status != nil {
		c.status = *n.Status
	}
	return nil
}

func unplayed(err error) error {
	if slow, ok := errors.AsType[net.Error](err); ok && slow.Timeout() {
		return errors.New("the window has stopped, so the line wasn’t played")
	}
	return ErrGone
}

// Answer is false if the window said not now.
func (c *Client) answer() (a Answer, taken bool, err error) {
	for {
		n, err := c.read()
		if err != nil {
			return a, false, ErrLost
		}
		if n.Answer != nil {
			return *n.Answer, true, nil
		}
		if n.NotNow {
			return a, false, nil
		}
	}
}

func (c *Client) send(a ask) error {
	text, err := json.Marshal(a)
	if err != nil {
		return err
	}
	_, err = c.conn.Write(append(text, '\n'))
	return err
}

func (c *Client) read() (n note, err error) {
	_ = c.conn.SetReadDeadline(time.Now().Add(c.silence))
	text, err := c.in.ReadBytes('\n')
	if err != nil {
		return n, err
	}
	return n, json.Unmarshal(text, &n)
}
