package model

import (
	"crypto/rand"
	"encoding/hex"
	"slices"
)

type Mode string

const (
	ModeCopy   Mode = "copy"
	ModeSync   Mode = "sync"
	ModeBisync Mode = "bisync"
)

var Modes = []Mode{ModeCopy, ModeSync, ModeBisync}

func (m Mode) Valid() bool {
	return slices.Contains(Modes, m)
}

type Endpoint struct {
	Remote string `json:"remote"` // "" = local filesystem, else rclone remote name without ":"
	Path   string `json:"path"`
}

func (e Endpoint) String() string {
	if e.Remote == "" {
		return e.Path
	}
	return e.Remote + ":" + e.Path
}

type Schedule struct {
	Cron    string `json:"cron"`
	Enabled bool   `json:"enabled"`
}

type Pair struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Mode     Mode     `json:"mode"`
	Source   Endpoint `json:"source"`
	Target   Endpoint `json:"target"`
	Flags    []string `json:"flags"` // one flag per entry, value after the first whitespace: "--transfers 8"
	Includes []string `json:"includes"`
	Excludes []string `json:"excludes"`
	Resync   bool     `json:"resync"` // bisync only; applied to the next real run, then reset
	Schedule Schedule `json:"schedule"`
}

func NewID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
