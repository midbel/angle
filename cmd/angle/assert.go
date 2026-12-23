package main

import (
	"os"
	"strconv"

	"github.com/midbel/angle/sch"
	"github.com/midbel/cli"
	"github.com/midbel/table"
	"github.com/midbel/textwrap"
)

var assertCmd = cli.Command{
	Name:    "assert",
	Summary: "",
	Usage:   "assert [-e] [-s] <schema> <file>",
	Handler: &assertCommand{},
}

type assertCommand struct {
	ErrOnly  bool
	Short    bool
	SkipZero bool
	Phase    string
}

func (c assertCommand) Run(args []string) error {
	set := cli.NewFlagSet("assert")
	set.BoolVar(&c.ErrOnly, "e", c.ErrOnly, "show only error results")
	set.BoolVar(&c.Short, "s", c.Short, "print only summary of results")
	set.StringVar(&c.Phase, "p", sch.All, "phase to be executed")
	set.BoolVar(&c.SkipZero, "z", c.SkipZero, "skip empty results")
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

	rdr, err := createAssertTable()
	if err != nil {
		return err
	}
	for _, r := range res {
		if c.SkipZero && r.Total() == 0 {
			continue
		}
		if c.ErrOnly && r.Pass == r.Total() {
			continue
		}
		row := []string{
			cli.MarkBool(r.Fail == 0),
			r.Pattern,
			r.Ident,
			strconv.Itoa(r.Total()),
			strconv.Itoa(r.Pass),
			strconv.Itoa(r.Fail),
			textwrap.Shorten(r.Message, 72),
		}
		if err := rdr.Append(row); err != nil {
			return err
		}
	}
	return rdr.Render(cli.Stdout)
}

func createAssertTable() (*table.Renderer, error) {
	opts := []table.RendererOption{
		table.WithHeaders([]string{
			"Status", 
			"Pattern", 
			"Assertion", 
			"Total", 
			"Success", 
			"Failures", 
			"Message",
		}),
		table.WithSeparator('|'),
		table.WithDefaultPadding(1),
	}
	rdr, err := table.New(opts...)
	if err != nil {
		return nil, err
	}
	rdr.SetColumn(3, table.WithAlignment(table.AlignRight))
	rdr.SetColumn(4, table.WithAlignment(table.AlignRight))
	rdr.SetColumn(5, table.WithAlignment(table.AlignRight))
	return rdr, nil
}
