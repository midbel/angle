package main

import (
	"fmt"
	"io"
	"os"

	"github.com/midbel/angle/xml"
	"github.com/midbel/cli"
)

var lintCmd = cli.Command{
	Name:    "lint",
	Summary: "",
	Usage:   "lint <file>",
	Handler: &lintCommand{},
}

type lintCommand struct{}

func (c lintCommand) Run(args []string) error {
	set := cli.NewFlagSet("lint")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() != 1 {
		return cli.ErrUsage
	}

	r, err := os.Open(set.Arg(0))
	if err != nil {
		return err
	}
	defer r.Close()

	messages, err := Lint(r)
	if err != nil {
		return err
	}
	for _, m := range messages {
		marker := getMarker(m.Severity)
		fmt.Println(marker, m.Message)
	}
	return nil
}

func Lint(r io.Reader) ([]LintMessage, error) {
	var (
		rs = xml.NewReader(r)
		sh = newLintHandler()
	)
	if err := rs.Read(sh); err != nil {
		return nil, err
	}
	return sh.messages, nil
}

type Severity uint8

const (
	Info Severity = iota
	Warning
	Error
	Severe
)

func getMarker(level Severity) string {
	switch level {
	case Info:
		return cli.MarkInfo()
	case Warning:
		return cli.MarkWarning()
	case Error, Severe:
		return cli.MarkSevere()
	default:
		return ""
	}
}

type LintMessage struct {
	Severity
	Message string
}

type lintHandler struct {
	messages []LintMessage
}

func newLintHandler() *lintHandler {
	h := new(lintHandler)
	return h
}

func (h *lintHandler) OnStartElement(el xml.Element, self bool) error {
	return nil
}

func (h *lintHandler) OnCloseElement(name xml.Name) error {
	return nil
}

func (h *lintHandler) OnText(txt xml.Text) error {
	return nil
}

func (h *lintHandler) OnComment(cmt xml.Comment) error {
	return nil
}

func (h *lintHandler) OnPI(pi xml.PI) error {
	return nil
}
