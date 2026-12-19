package main

import (
	"os"

	"github.com/midbel/angle/sch"
	"github.com/midbel/cli"
)

var assertCmd = cli.Command{
	Name:    "assert",
	Summary: "",
	Usage:   "assert [-e] [-s] <schema> <file>",
	Handler: &assertCommand{},
}

type assertCommand struct {
	ErrOnly bool
	Short   bool
}

func (c assertCommand) Run(args []string) error {
	set := cli.NewFlagSet("assert")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() != 2 {
		return cli.ErrUsage
	}
	r, err := os.Open(set.Arg(0))
	if err != nil {
		return err
	}
	defer r.Close()

	sh, err := sch.Load(r)
	if err != nil {
		return err
	}
	_ = sh
	return nil
}
