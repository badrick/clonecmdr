package presenter

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"clonecmdr/internal/model"
)

// OutputPresenter receives run output as an io.Writer and forwards it line by line to an OutputView.
type OutputPresenter struct {
	view OutputView
	buf  []byte
}

func NewOutputPresenter() *OutputPresenter {
	return &OutputPresenter{}
}

func (o *OutputPresenter) Attach(view OutputView) {
	o.view = view
}

func (o *OutputPresenter) Write(b []byte) (int, error) {
	o.buf = append(o.buf, b...)
	if i := bytes.LastIndexByte(o.buf, '\n'); i >= 0 {
		o.view.Append(cleanText(string(o.buf[:i])))
		o.buf = append(o.buf[:0], o.buf[i+1:]...)
	}
	return len(b), nil
}

func (o *OutputPresenter) Finish(err error) {
	if len(o.buf) > 0 {
		o.view.Append(cleanText(string(o.buf)))
		o.buf = nil
	}
	var exitErr *model.ExitError
	switch {
	case errors.Is(err, model.ErrAlreadyRunning):
		o.view.Done("Not started: the pair is already running.")
	case errors.Is(err, context.Canceled):
		o.view.Done("Cancelled.")
	case errors.As(err, &exitErr):
		o.view.Done(fmt.Sprintf("Failed with exit code %d.", exitErr.Code))
	case err != nil:
		o.view.Done(fmt.Sprintf("Failed: %v", err))
	default:
		o.view.Done("Finished successfully.")
	}
}
