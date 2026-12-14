package main

import (
	"io"
	"os"

	"github.com/midbel/angle/dispatch"
	"github.com/midbel/angle/xml"
	"github.com/midbel/cli"
)

var inspectCmd = cli.Command{
	Name:    "inspect",
	Alias:   []string{"infos"},
	Summary: "",
	Usage:   "inspect <file>",
	Handler: &inspectCommand{},
}

type inspectCommand struct{}

func (c inspectCommand) Run(args []string) error {
	set := cli.NewFlagSet("inspect")
	if err := set.Parse(args); err != nil {
		return err
	}
	r, err := os.Open(set.Arg(0))
	if err != nil {
		return err
	}
	defer r.Close()

	stats, err := Infos(r)
	if err != nil {
		return err
	}
	_ = stats
	return nil
}

type Stats struct {
	MaxDepth   int
	Depth      map[int]int
	Namespaces map[xml.Namespace]struct{}

	Elements       map[string]int
	QualifiedEls   map[string]int
	Attributes     map[string]int
	QualifiedAttrs map[string]int
	Types          map[xml.NodeType]int
	Paths          map[string]int
}

func Infos(r io.Reader) (*Stats, error) {
	rs := dispatch.New()
	if err := rs.Read(r); err != nil {
		return nil, err
	}
	return nil, nil
}
