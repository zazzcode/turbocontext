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
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf16"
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
func openServer(root string) *Server {
	cmd := exec.Command("gopls", "serve")
	cmd.Dir = root
	cmd.Stderr = os.Stderr
	s := &Server{cmd: cmd, input: must(cmd.StdinPipe()), done: make(chan struct{}), root: root}
	pipe := must(cmd.StdoutPipe())
	check(cmd.Start() == nil, "gopls launch")
	go s.receive(bufio.NewReader(pipe))
	reply := s.request("initialize", Obj{"processId": os.Getpid(), "rootUri": uri(root), "workspaceFolders": []Obj{{"uri": uri(root), "name": filepath.Base(root)}}, "capabilities": Obj{"workspace": Obj{"didChangeWatchedFiles": Obj{"dynamicRegistration": true}}}})
	check(len(reply.Error) == 0 && len(reply.Result) > 0, "initialize ", string(reply.Error))
	s.notify("initialized", Obj{})
	return s
}
func (s *Server) send(v Obj) {
	v["jsonrpc"] = "2.0"
	data := must(json.Marshal(v))
	s.lock.Lock()
	defer s.lock.Unlock()
	_, err := fmt.Fprintf(s.input, "Content-Length: %d\r\n\r\n%s", len(data), data)
	check(err == nil, err)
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
			if strings.HasPrefix(h, "Content-Length:") {
				size = num(strings.TrimSpace(strings.TrimPrefix(h, "Content-Length:")))
			}
		}
		check(size > 0 && size < 64<<20, "invalid length")
		buf := make([]byte, size)
		if _, err := io.ReadFull(r, buf); err != nil {
			return
		}
		var m Message
		check(json.Unmarshal(buf, &m) == nil, "malformed json")
		if len(m.ID) == 0 {
			continue
		}
		if m.Method != "" {
			switch m.Method {
			case "client/registerCapability", "client/unregisterCapability", "window/workDoneProgress/create", "window/showMessageRequest":
				s.send(Obj{"id": m.ID, "result": nil})
			default:
				s.send(Obj{"id": m.ID, "error": Obj{"code": -32601, "message": "unsupported"}})
			}
			continue
		}
		if ch, ok := s.pending.Load(string(m.ID)); ok {
			ch.(chan Message) <- m
		}
	}
}
func (s *Server) request(method string, p any) Message {
	id := s.next.Add(1)
	key := strconv.FormatInt(id, 10)
	ch := make(chan Message, 1)
	s.pending.Store(key, ch)
	defer s.pending.Delete(key)
	s.send(Obj{"id": id, "method": method, "params": p})
	select {
	case m := <-ch:
		return m
	case <-s.done:
		return Message{Error: json.RawMessage(`"closed"`)}
	case <-time.After(30 * time.Second):
		return Message{Error: json.RawMessage(`"timeout"`)}
	}
}
func (s *Server) notify(method string, p any) { s.send(Obj{"method": method, "params": p}) }
func (s *Server) close() {
	if s == nil {
		return
	}
	s.request("shutdown", nil)
	s.notify("exit", nil)
	s.input.Close()
	select {
	case <-s.done:
	case <-time.After(4 * time.Second):
		s.cmd.Process.Kill()
	}
	check(s.cmd.Wait() == nil, "gopls shutdown")
}
func (s *Server) update(old, now map[string]string) {
	var events []Obj
	for _, f := range changed(old, now) {
		kind := 2
		if _, ok := now[f]; !ok {
			kind = 3
		} else if _, ok := old[f]; !ok {
			kind = 1
		}
		events = append(events, Obj{"uri": uri(filepath.Join(s.root, f)), "type": kind})
	}
	s.notify("workspace/didChangeWatchedFiles", Obj{"changes": events})
}

type Location struct {
	URI   string
	Range struct{ Start, End struct{ Line, Character int } }
}

func units(s string, bytes int) int { return len(utf16.Encode([]rune(s[:bytes]))) }
func offset(s string, n int) int {
	for i, r := range s {
		if n == 0 {
			return i
		}
		n -= utf16.RuneLen(r)
	}
	if n == 0 {
		return len(s)
	}
	return -1
}
func (r *Result) semantic(root string, args []string) string {
	check(root == r.server.root, "wrong server")
	parts := strings.Split(args[len(args)-1], ":")
	path := filepath.Join(root, parts[0])
	line := num(parts[1]) - 1
	content := strings.Split(read(path), "\n")[line]
	query := Obj{"textDocument": Obj{"uri": uri(path)}, "position": Obj{"line": line, "character": units(content, num(parts[2])-1)}}
	method := args[0]
	if method == "references" {
		query["context"] = Obj{"includeDeclaration": true}
	}
	r.RPC++
	m := r.server.request("textDocument/"+method, query)
	r.Streams = append(r.Streams, string(m.Result), string(m.Error))
	var list []Location
	if len(m.Error) > 0 || json.Unmarshal(m.Result, &list) != nil || len(list) == 0 {
		r.Errors = append(r.Errors, "invalid "+method+" "+string(m.Error))
		return ""
	}
	if method == "definition" && len(list) != 1 {
		r.Errors = append(r.Errors, "ambiguous")
		return ""
	}
	var result []string
	for _, loc := range list {
		u := must(url.Parse(loc.URI))
		check(u.Scheme == "file" && strings.HasPrefix(u.Path, root+"/"), "wrong LSP root")
		a, b := loc.Range.Start, loc.Range.End
		file, err := os.ReadFile(u.Path)
		lines := strings.Split(string(file), "\n")
		if err != nil || a.Line >= len(lines) || b.Line != a.Line {
			r.Errors = append(r.Errors, "stale location "+u.Path)
			return ""
		}
		text := lines[a.Line]
		i, j := offset(text, a.Character), offset(text, b.Character)
		if i < 0 || j <= i {
			r.Errors = append(r.Errors, "stale column")
			return ""
		}
		pos := fmt.Sprintf("%s:%d:%d-%d", u.Path, a.Line+1, i+1, j+1)
		if method == "definition" {
			if !strings.HasSuffix(text[:i], "func ") {
				r.Errors = append(r.Errors, "not a function")
				return ""
			}
			pos += ": defined here as func " + text[i:j] + "("
		}
		result = append(result, pos)
	}
	slices.Sort(result)
	return strings.Join(result, "\n") + "\n"
}
