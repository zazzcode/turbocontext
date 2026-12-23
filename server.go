package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Obj = map[string]any
type Message struct {
	ID, Result, Error, Params json.RawMessage
	Method                    string
}
type Server struct {
	cmd     *exec.Cmd
	input   io.WriteCloser
	lock    sync.Mutex
	next    atomic.Int64
	pending sync.Map
	done    chan struct{}
	root    string
}

func uri(f string) string { return (&url.URL{Scheme: "file", Path: f}).String() }

func openServer(root string) (*Server, error) {
	cmd := exec.Command("gopls", "serve")
	cmd.Dir = root
	for _, k := range []string{"PATH", "HOME", "TMPDIR", "GOPATH", "GOCACHE", "GOMODCACHE", "GOPLSCACHE", "XDG_CACHE_HOME", "GOROOT"} {
		if v, ok := os.LookupEnv(k); ok {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
	}
	cmd.Env = append(cmd.Env, "GOENV=off", "GOPROXY=off", "GOSUMDB=off", "GOTOOLCHAIN=local", "GOWORK=off", "GOVCS=*:off", "GOTELEMETRY=off", "GOFLAGS=-mod=readonly", "GOPACKAGESDRIVER=off")
	input, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	s := &Server{root: root, input: input, done: make(chan struct{}), cmd: cmd}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("cannot start local gopls: %w", err)
	}
	go s.receive(bufio.NewReader(pipe))
	_, err = s.request("initialize", Obj{"processId": os.Getpid(), "rootUri": uri(root), "workspaceFolders": []Obj{{"uri": uri(root), "name": filepath.Base(root)}}, "capabilities": Obj{}})
	if err == nil {
		err = s.send(Obj{"method": "initialized", "params": Obj{}})
	}
	if err != nil {
		s.abort()
		return nil, err
	}
	return s, nil
}
func (s *Server) send(obj Obj) error {
	obj["jsonrpc"] = "2.0"
	b, err := json.Marshal(obj)
	if err != nil {
		return err
	}
	s.lock.Lock()
	defer s.lock.Unlock()
	_, err = fmt.Fprintf(s.input, "Content-Length: %d\r\n\r\n%s", len(b), b)
	return err
}
func (s *Server) receive(r *bufio.Reader) {
	defer close(s.done)
	for {
		size := -1
		for {
			h, err := r.ReadString('\n')
			if err != nil {
				return
			}
			if h == "\r\n" {
				break
			}
			if v, ok := strings.CutPrefix(h, "Content-Length:"); ok {
				size, _ = strconv.Atoi(strings.TrimSpace(v))
			}
		}
		if size <= 0 || size > 64<<20 {
			return
		}
		data := make([]byte, size)
		if _, err := io.ReadFull(r, data); err != nil {
			return
		}
		var msg Message
		if json.Unmarshal(data, &msg) != nil {
			return
		}
		if len(msg.ID) == 0 {
			continue
		}
		if msg.Method != "" {
			reply := Obj{"id": msg.ID}
			switch msg.Method {
			case "window/showMessageRequest", "window/workDoneProgress/create":
				reply["result"] = nil
			default:
				reply["error"] = Obj{"code": -32601, "message": "unsupported"}
			}
			if s.send(reply) != nil {
				return
			}
		} else if ch, ok := s.pending.Load(string(msg.ID)); ok {
			select {
			case ch.(chan Message) <- msg:
			default:
			}
		}
	}
}
func (s *Server) request(method string, p Obj) (json.RawMessage, error) {
	id := s.next.Add(1)
	key := strconv.FormatInt(id, 10)
	ch := make(chan Message, 1)
	s.pending.Store(key, ch)
	defer s.pending.Delete(key)
	if err := s.send(Obj{"id": id, "method": method, "params": p}); err != nil {
		return nil, err
	}
	select {
	case msg := <-ch:
		if len(msg.Error) > 0 {
			return nil, fmt.Errorf("gopls %s failed", method)
		}
		return msg.Result, nil
	case <-s.done:
		return nil, fmt.Errorf("gopls stopped")
	case <-time.After(30 * time.Second):
		return nil, fmt.Errorf("gopls timed out")
	}
}
func (s *Server) abort() { s.input.Close(); s.cmd.Process.Kill(); s.cmd.Wait() }
func (s *Server) close() {
	if _, err := s.request("shutdown", nil); err != nil {
		s.abort()
		return
	}
	s.send(Obj{"method": "exit"})
	s.input.Close()
	select {
	case <-s.done:
		s.cmd.Wait()
	case <-time.After(3 * time.Second):
		s.abort()
	}
}
