package main

import (
	"fmt"
	"strconv"

	"github.com/midbel/angle/xml"
	"github.com/midbel/angle/xpath"
	"github.com/midbel/cli"
)

var queryCmd = cli.Command{
	Name:    "query",
	Alias:   []string{"find"},
	Summary: "",
	Usage:   "query [-c <config file>] [-d <max depth>] <expr> <file>",
	Handler: &queryCommand{},
}

type queryCommand struct {
	Depth int
	File  string
}

func (c queryCommand) Run(args []string) error {
	set := cli.NewFlagSet("query")
	set.IntVar(&c.Depth, "d", -1, "depth")
	set.StringVar(&c.File, "c", "", "configuration file")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() != 2 {
		return cli.ErrUsage
	}

	ctx, err := c.initContext()
	if err != nil {
		return err
	}
	doc, err := decodeFile(set.Arg(1))
	if err != nil {
		return err
	}
	items, err := xpath.ExecFrom(set.Arg(0), doc, ctx)
	if err != nil {
		return err
	}
	for i := range items {
		if items[i].Atomic() {
			fmt.Fprintln(cli.Stdout, items[i].Value())
		} else {
			err = xml.WriteNode(cli.Stdout, items[i].Node(), c.Depth)
			if err != nil {
				return err
			}
			fmt.Fprintln(cli.Stdout)
		}
	}
	return nil
}

func (c queryCommand) initContext() (*xpath.Context, error) {
	if c.File == "" {
		return xpath.NewContext(), nil
	}
	return createContext(c.File)
}

var builtinsCmd = cli.Command{
	Name:    "builtins",
	Summary: "",
	Usage:   "builtins",
	Handler: &helpBuiltinCommand{},
}

type helpBuiltinCommand struct{}

func (helpBuiltinCommand) Run(args []string) error {
	set := cli.NewFlagSet("builtins")
	if err := set.Parse(args); err != nil {
		return err
	}
	tbl := cli.Table{
		Headers: []string{"function", "standard", "context", "variadic", "min-argument(s)", "max-argument(s)"},
	}
	for _, b := range xpath.Builtins() {
		var (
			minArg string
			maxArg string
		)
		if b.MinArgs >= 0 {
			minArg = strconv.Itoa(b.MinArgs)
		}
		if b.MaxArgs >= 0 {
			maxArg = strconv.Itoa(b.MaxArgs)
		}
		row := []string{
			b.Name,
			cli.MarkBool(b.Standard()),
			cli.MarkBool(b.UseCtxItem),
			cli.MarkBool(b.Variadic()),
			minArg,
			maxArg,
		}
		tbl.Rows = append(tbl.Rows, row)
	}
	r := cli.NewTableRenderer(cli.Stdout)
	return r.Render(tbl)
}
