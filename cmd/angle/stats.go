package main

import (
	"io"
	"os"
	"strconv"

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
	if set.NArg() != 1 {
		return cli.ErrUsage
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

	rs := cli.NewTableRenderer(cli.Stdout)
	rs.WithUnderline = true
	if err := printStatus(rs, stats); err != nil {
		return err
	}
	rs.Empty()
	if err := printElementStats(rs, stats); err != nil {
		return err
	}
	rs.Empty()
	if err := printAttributeStats(rs, stats); err != nil {
		return err
	}
	rs.Empty()
	return printNamespaceStats(rs, stats)
}

func printNamespaceStats(rs cli.Renderer, stats *Stats) error {
	t := cli.Table{
		Headers: []string{"Prefix", "URI"},
	}
	for n := range stats.Namespaces {
		t.Rows = append(t.Rows, []string{n.Prefix, n.URI})
	}
	return rs.Render(t)
}

func printElementStats(rs cli.Renderer, stats *Stats) error {
	t := cli.Table{
		Headers: []string{"Elements", "Count"},
	}
	for e, c := range stats.Elements {
		row := []string{
			e,
			strconv.Itoa(c),
		}
		t.Rows = append(t.Rows, row)
	}
	return rs.Render(t)
}

func printAttributeStats(rs cli.Renderer, stats *Stats) error {
	t := cli.Table{
		Headers: []string{"Attributes", "Count"},
	}
	for e, c := range stats.Attributes {
		row := []string{
			e,
			strconv.Itoa(c),
		}
		t.Rows = append(t.Rows, row)
	}
	return rs.Render(t)
}

func printStatus(rs cli.Renderer, stats *Stats) error {
	t := cli.Table{
		Headers: []string{"Metric", "Count"},
		Rows: [][]string{
			{"Max Depth", strconv.Itoa(stats.MaxDepth)},
			{"Elements", strconv.Itoa(len(stats.Elements))},
			{"Attributes", strconv.Itoa(len(stats.Attributes))},
			{"PI", strconv.Itoa(stats.Types[xml.PINode])},
			{"Text", strconv.Itoa(stats.Types[xml.TextNode])},
			{"Comment", strconv.Itoa(stats.Types[xml.CommentNode])},
		},
	}
	return rs.Render(t)
}

type Stats struct {
	MaxDepth   int
	Namespaces map[xml.Namespace]struct{}

	Elements   map[string]int
	Attributes map[string]int
	Types      map[xml.NodeType]int
}

func Infos(r io.Reader) (*Stats, error) {
	var (
		rs = xml.NewReader(r)
		sh = newStatsHandler()
	)
	if err := rs.Read(sh); err != nil {
		return nil, err
	}
	return &sh.stats, nil
}

type statsHandler struct {
	stats Stats
	depth int
}

func newStatsHandler() *statsHandler {
	st := Stats{
		Namespaces: make(map[xml.Namespace]struct{}),
		Elements:   make(map[string]int),
		Attributes: make(map[string]int),
		Types:      make(map[xml.NodeType]int),
	}
	s := &statsHandler{
		stats: st,
	}
	return s
}

func (h *statsHandler) OnStartElement(el xml.Element, self bool) error {
	h.enter()
	for _, n := range el.NS {
		h.stats.Namespaces[n] = struct{}{}
	}
	for _, a := range el.Attributes {
		h.stats.Attributes[a.Name.QualifiedName()]++
	}
	h.stats.Elements[el.Name.QualifiedName()]++
	return nil
}

func (h *statsHandler) OnCloseElement(n xml.Name) error {
	defer h.leave()
	return nil
}

func (h *statsHandler) OnText(t xml.Text) error {
	h.stats.Types[xml.TextNode]++
	return nil
}

func (h *statsHandler) OnComment(c xml.Comment) error {
	h.stats.Types[xml.CommentNode]++
	return nil
}

func (h *statsHandler) OnPI(p xml.PI) error {
	h.stats.Types[xml.PINode]++
	return nil
}

func (h *statsHandler) enter() {
	h.depth++
	h.stats.MaxDepth = max(h.stats.MaxDepth, h.depth)
}

func (h *statsHandler) leave() {
	h.depth--
}
