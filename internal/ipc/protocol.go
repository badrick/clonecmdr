// Package ipc connects the UI process to the tray service over the instance socket
// with newline-delimited JSON messages.
package ipc

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"sync"
	"time"

	"clonecmdr/internal/model"
)

// Message types; see docs/20261211-plan-service-ui-split.md for the flow.
const (
	TypeShow        = "show"        // launcher → svc, svc → UI
	TypeHello       = "hello"       // UI → svc
	TypeRun         = "run"         // UI → svc
	TypeRunDraft    = "runDraft"    // UI → svc
	TypeReload      = "reload"      // UI → svc
	TypeQuit        = "quit"        // UI → svc
	TypeState       = "state"       // svc → UI
	TypeRunEvent    = "runEvent"    // svc → UI
	TypeOutput      = "output"      // svc → UI
	TypeResult      = "result"      // svc → UI
	TypeConfirmQuit = "confirmQuit" // svc → UI
	TypeUpdate      = "update"      // svc → UI, payload model.Release
	TypeExit        = "exit"        // svc → UI
)

type Message struct {
	Type    string          `json:"type"`
	ID      int64           `json:"id,omitempty"` // request id; output and result carry the id of their request
	Payload json.RawMessage `json:"payload,omitempty"`
}

type Hello struct {
	PID int `json:"pid"`
}

type RunRequest struct {
	PairID  string        `json:"pairID"`
	Trigger model.Trigger `json:"trigger"`
}

type RunDraftRequest struct {
	Pair model.Pair `json:"pair"`
}

type State struct {
	Running   []string             `json:"running"` // saved pairs with an active run
	Next      map[string]time.Time `json:"next"`
	ReloadErr string               `json:"reloadErr,omitempty"`
}

type RunEvent struct {
	PairID  string        `json:"pairID"`
	Trigger model.Trigger `json:"trigger"`
	Running bool          `json:"running"`
	Err     *RunError     `json:"err,omitempty"`
}

type Output struct {
	Data string `json:"data"`
}

type Result struct {
	Err *RunError `json:"err,omitempty"`
}

type ConfirmQuit struct {
	Active int `json:"active"`
}

const (
	errKindExit           = "exit"
	errKindAlreadyRunning = "already-running"
	errKindCanceled       = "canceled"
	errKindOther          = "other"
)

// RunError carries an error across processes so presenters keep using errors.Is/As.
type RunError struct {
	Kind string `json:"kind"`
	Code int    `json:"code,omitempty"`
	Msg  string `json:"msg,omitempty"`
}

func NewRunError(err error) *RunError {
	var exitErr *model.ExitError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &exitErr):
		return &RunError{Kind: errKindExit, Code: exitErr.Code}
	case errors.Is(err, model.ErrAlreadyRunning):
		return &RunError{Kind: errKindAlreadyRunning}
	case errors.Is(err, context.Canceled):
		return &RunError{Kind: errKindCanceled}
	default:
		return &RunError{Kind: errKindOther, Msg: err.Error()}
	}
}

func (e *RunError) Err() error {
	if e == nil {
		return nil
	}
	switch e.Kind {
	case errKindExit:
		return &model.ExitError{Code: e.Code}
	case errKindAlreadyRunning:
		return model.ErrAlreadyRunning
	case errKindCanceled:
		return context.Canceled
	default:
		return errors.New(e.Msg)
	}
}

// sendTimeout drops a peer that stops reading, so a hung UI cannot stall runs in the service.
const sendTimeout = 5 * time.Second

// conn is one socket connection; send is safe for concurrent use.
type conn struct {
	c   net.Conn
	dec *json.Decoder
	mu  sync.Mutex
	enc *json.Encoder
}

func newConn(c net.Conn) *conn {
	return &conn{c: c, dec: json.NewDecoder(c), enc: json.NewEncoder(c)}
}

func (c *conn) send(typ string, id int64, payload any) error {
	msg := Message{Type: typ, ID: id}
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		msg.Payload = b
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.c.SetWriteDeadline(time.Now().Add(sendTimeout))
	if err := c.enc.Encode(msg); err != nil {
		c.c.Close()
		return err
	}
	return nil
}

func (c *conn) receive() (Message, error) {
	var msg Message
	err := c.dec.Decode(&msg)
	return msg, err
}

func (c *conn) close() error {
	return c.c.Close()
}

func decode[T any](msg Message) (T, error) {
	var v T
	err := json.Unmarshal(msg.Payload, &v)
	return v, err
}
