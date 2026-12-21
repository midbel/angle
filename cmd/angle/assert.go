package main

import (
	"fmt"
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
	Phase   string
}

func (c assertCommand) Run(args []string) error {
	set := cli.NewFlagSet("assert")
	set.BoolVar(&c.ErrOnly, "e", c.ErrOnly, "show only error results")
	set.BoolVar(&c.Short, "s", c.Short, "print only summary of results")
	set.StringVar(&c.Phase, "p", sch.All, "phase to be executed")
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
	doc, err := decodeFile(set.Arg(1))
	if err != nil {
		return err
	}
	res, err := sh.RunAll(doc)
	if err != nil {
		return err
	}
	for _, r := range res {
		fmt.Println(r.Pattern, r.Ident, r.Fail, r.Pass, r.Total())
	}
	return nil
}
