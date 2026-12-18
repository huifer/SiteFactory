package piagent

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// PiClient is a long-lived Pi RPC subprocess client. It speaks strict JSONL.
type PiClient struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Scanner
	mu     sync.Mutex
	seq    int
	pend   map[string]chan Response
	events chan Event
	ctx    context.Context
	cancel context.CancelFunc
	closed chan struct{}
}

type Response struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	Command string          `json:"command"`
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   string          `json:"error"`
}

type Event map[string]any

type RunResult struct {
	Accepted bool
	Text     string
	Events   []Event
	Response Response
	Settled  bool
	Aborted  bool
}

func New(ctx context.Context, piBin, piArgs string) (*PiClient, error) {
	piCtx, cancel := context.WithCancel(ctx)
	c := &PiClient{
		cmd:    exec.CommandContext(piCtx, piBin, splitArgs(piArgs)...),
		pend:   make(map[string]chan Response),
		events: make(chan Event, 256),
		ctx:    piCtx,
		cancel: cancel,
		closed: make(chan struct{}),
	}
	stdout, err := c.cmd.StdoutPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	c.stdout = bufio.NewScanner(stdout)
	c.stdout.Buffer(make([]byte, 64*1024), 4*1024*1024)
	c.stdin, err = c.cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	if err := c.cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("start pi: %w", err)
	}
	go c.readLoop()
	if _, err := c.GetState(5 * time.Second); err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("pi not ready: %w", err)
	}
	return c, nil
}

func splitArgs(s string) []string {
	var out []string
	for _, f := range splitFields(s) {
		if f != "" {
			out = append(out, f)
		}
	}
	return out
}

func splitFields(s string) []string {
	var out []string
	var cur strings.Builder
	inQuote := false
	for _, r := range s {
		switch r {
		case ' ', '\t', '\n':
			if !inQuote {
				if cur.Len() > 0 {
					out = append(out, cur.String())
					cur.Reset()
				}
			} else {
				cur.WriteRune(r)
			}
		case '"', '\'':
			inQuote = !inQuote
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func (c *PiClient) readLoop() {
	defer close(c.closed)
	for c.stdout.Scan() {
		line := c.stdout.Bytes()
		if len(line) == 0 {
			continue
		}
		var raw map[string]any
		if json.Unmarshal(line, &raw) != nil {
			continue
		}
		if _, ok := raw["command"]; ok {
			var resp Response
			_ = json.Unmarshal(line, &resp)
			c.mu.Lock()
			ch := c.pend[resp.ID]
			delete(c.pend, resp.ID)
			c.mu.Unlock()
			if ch != nil {
				select {
				case ch <- resp:
				case <-c.ctx.Done():
				}
			}
			continue
		}
		select {
		case c.events <- Event(raw):
		case <-c.ctx.Done():
			return
		}
	}
	c.mu.Lock()
	for id, ch := range c.pend {
		delete(c.pend, id)
		close(ch)
	}
	c.mu.Unlock()
}

func (c *PiClient) send(req map[string]any, timeout time.Duration) (Response, error) {
	c.mu.Lock()
	c.seq++
	id := fmt.Sprintf("req-%d", c.seq)
	req["id"] = id
	ch := make(chan Response, 1)
	c.pend[id] = ch
	data, err := json.Marshal(req)
	if err != nil {
		delete(c.pend, id)
		c.mu.Unlock()
		return Response{}, err
	}
	data = append(data, '\n')
	_, err = c.stdin.Write(data)
	c.mu.Unlock()
	if err != nil {
		return Response{}, err
	}
	t := time.NewTimer(timeout)
	defer t.Stop()
	select {
	case resp, ok := <-ch:
		if !ok {
			return Response{}, fmt.Errorf("pi exited before response")
		}
		return resp, nil
	case <-t.C:
		return Response{}, fmt.Errorf("pi RPC timeout")
	case <-c.ctx.Done():
		return Response{}, c.ctx.Err()
	}
}

func (c *PiClient) Prompt(message string, timeout time.Duration) (Response, error) {
	return c.send(map[string]any{"type": "prompt", "message": message}, timeout)
}

// PromptAndWait waits for agent_settled, which is required for task completion.
func (c *PiClient) PromptAndWait(ctx context.Context, message string, timeout time.Duration) (RunResult, error) {
	resp, err := c.Prompt(message, timeout)
	if err != nil {
		return RunResult{Response: resp}, err
	}
	run := RunResult{Accepted: resp.Success, Response: resp}
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	for {
		select {
		case ev := <-c.events:
			run.Events = append(run.Events, ev)
			if kind, _ := ev["type"].(string); kind == "message_update" {
				if nested, ok := ev["assistantMessageEvent"].(map[string]any); ok && nested["type"] == "text_delta" {
					if delta, ok := nested["delta"].(string); ok {
						run.Text += delta
					}
				}
			}
			if kind, _ := ev["type"].(string); kind == "agent_settled" {
				run.Settled = true
				run.Aborted, _ = ev["aborted"].(bool)
				return run, nil
			}
		case <-ctx.Done():
			return run, ctx.Err()
		case <-deadline.C:
			return run, fmt.Errorf("Pi run timeout waiting for agent_settled")
		case <-c.closed:
			return run, fmt.Errorf("Pi exited before agent_settled")
		}
	}
}

func (c *PiClient) GetState(timeout time.Duration) (map[string]any, error) {
	resp, err := c.send(map[string]any{"type": "get_state"}, timeout)
	if err != nil {
		return nil, err
	}
	if !resp.Success {
		return nil, fmt.Errorf("get_state: %s", resp.Error)
	}
	var data map[string]any
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		return nil, err
	}
	return data, nil
}

func (c *PiClient) Events() <-chan Event { return c.events }

func (c *PiClient) Close() error {
	c.cancel()
	_ = c.stdin.Close()
	select {
	case <-c.closed:
	case <-time.After(2 * time.Second):
	}
	return c.cmd.Wait()
}
