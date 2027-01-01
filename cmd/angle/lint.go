package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/midbel/angle/xml"
	"github.com/midbel/cli"
	"github.com/midbel/table"
)

var lintCmd = cli.Command{
	Name:    "lint",
	Summary: "",
	Usage:   "lint <file>",
	Handler: &lintCommand{},
}

type lintCommand struct {
	Rules  []Code
	Level  Severity
	Config string
	Aggr   bool
}

func (c lintCommand) Run(args []string) error {
	set := cli.NewFlagSet("lint")
	set.Func("r", "rules", func(str string) error {
		if str != "" {
			str := strings.ToUpper(str)
			c.Rules = append(c.Rules, Code(str))
		}
		return nil
	})
	set.Func("s", "severity", func(str string) error {
		switch str {
		default:
			return fmt.Errorf("%s: unknown severity level", str)
		case "warn", "warning":
			c.Level = Warning
		case "severe":
			c.Level = Severe
		case "info":
			c.Level = Info
		}
		return nil
	})
	set.StringVar(&c.Config, "c", "", "configuration file")
	set.BoolVar(&c.Aggr, "z", false, "summarize results")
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
	if res := c.filterMessages(messages); c.Aggr {
		return printSummaryLint(res)
	} else {
		return printLintResults(res)
	}
}

func (c lintCommand) filterMessages(messages []LintMessage) []LintMessage {
	var res []LintMessage
	for _, m := range messages {
		if c.Level > 0 && m.Severity < c.Level {
			continue
		}
		if len(c.Rules) > 0 && !slices.Contains(c.Rules, m.Code) {
			continue
		}
		res = append(res, m)
	}
	return res
}

func printSummaryLint(messages []LintMessage) error {
	res := make(map[Code]int)
	for _, m := range messages {

		res[m.Code]++
	}
	rdr, err := createLintTable()
	if err != nil {
		return err
	}
	for code, count := range res {
		row := []string{
			string(code),
			strconv.Itoa(count),
		}
		if err := rdr.Append(row); err != nil {
			return err
		}
	}
	return rdr.Render(cli.Stdout)
}

func printLintResults(messages []LintMessage) error {
	rdr, err := createLintTable()
	if err != nil {
		return err
	}
	for _, m := range messages {
		row := []string{
			getMarker(m.Severity),
			string(m.Code),
			m.Message,
		}
		if err := rdr.Append(row); err != nil {
			return err
		}
	}
	return rdr.Render(cli.Stdout)
}

func createLintTable() (*table.Renderer, error) {
	opts := []table.RendererOption{
		table.WithSeparator('\t'),
		table.WithDefaultPadding(1),
	}
	rdr, err := table.New(opts...)
	if err != nil {
		return nil, err
	}
	rdr.SetColumn(0, table.WithAlignment(table.AlignCenter))
	return rdr, nil
}

func Lint(r io.Reader) ([]LintMessage, error) {
	var (
		opts = []xml.ReaderOption{
			xml.WithDuplicateAttributes(),
			xml.WithDuplicateNamespaces(),
			xml.WithUnknownNamespaces(),
		}
		rs = xml.NewReader(r, opts...)
		sh = newLintHandler()
	)
	if err := rs.Read(sh); err != nil {
		return nil, err
	}
	// sh.checkUnusedID()
	sh.checkUnusedNamespaces()
	sh.checkMaxDepth()
	return sh.messages, nil
}

type Code string

const (
	CodeDuplicateID              Code = "ID001"
	CodeUnusedID                 Code = "ID002"
	CodeUnknownID                Code = "ID003"
	CodeDuplicateAttr            Code = "AT001"
	CodeForbiddenXmlPI           Code = "PI001"
	CodeUnknownNamespace         Code = "NS001"
	CodeDuplicateNamespacePrefix Code = "NS002"
	CodeDuplicateNamespaceUri    Code = "NS003"
	CodeUnusedNamespace          Code = "NS004"
	CodeDepthElement             Code = "EL001"
	CodeChildElement             Code = "EL002"
	CodeEmptyElement             Code = "EL003"
)

type Severity uint8

const (
	Info Severity = 1 + iota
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
	Code
	Message string
}

type lintName struct {
	xml.Name
	childCount int
}

func (n *lintName) Inc() {
	n.childCount++
}

const (
	maxDepthAllowed = 5
	maxChildAllowed = 0
)

type lintHandler struct {
	messages []LintMessage

	maxDepthAllow int
	maxDepth      int
	maxChildAllow int

	idents map[string]struct{}
	refs   map[string]struct{}
	names  []*lintName
	uris   [][]xml.Namespace
}

func newLintHandler() *lintHandler {
	h := &lintHandler{
		idents:        make(map[string]struct{}),
		refs:          make(map[string]struct{}),
		maxDepthAllow: maxDepthAllowed,
		maxChildAllow: maxChildAllowed,
	}
	return h
}

func (h *lintHandler) OnStartElement(el xml.Element, self bool) error {

	h.checkDuplicateNamespaces(el)
	h.checkAttributes(el)
	h.checkId(el)

	h.pushNamespaces(el.NS)
	h.checkUnknownNamespaces(el)

	if !self {
		h.enter()
		h.pushName(el.Name)
	}
	return nil
}

func (h *lintHandler) OnCloseElement(name xml.Name) error {
	last, ok := h.popName()
	if ok && !last.Equal(name) {

	}
	if last.childCount == 0 {
		msg := lintEmptyElement(name)
		h.pushMessage(msg)
	}
	if h.maxChildAllow > 0 && last.childCount >= h.maxChildCount {
		msg := lintChildCount(name, last.childCount, h.maxChildCount)
		h.pushMessage(msg)
	}
	h.popNamespaces()
	return nil
}

func (h *lintHandler) OnText(txt xml.Text) error {
	h.enter()
	return nil
}

func (h *lintHandler) OnComment(cmt xml.Comment) error {
	h.enter()
	return nil
}

func (h *lintHandler) OnPI(pi xml.PI) error {
	h.enter()
	if h.depth() > 0 && pi.Name.Local == "xml" {
		msg := lintForbiddenXmlPI()
		h.pushMessage(msg)
	}
	return nil
}

func (h *lintHandler) depth() int {
	return len(h.names)
}

func (h *lintHandler) checkUnusedNamespaces() {

}

func (h *lintHandler) checkUnknownNamespaces(el xml.Element) {
	if el.Name.Prefix == "" || el.Name.Prefix == "xml" {
		return
	}
	find := func(name xml.Name) bool {
		for i := len(h.uris) - 1; i >= 0; i-- {
			ix := slices.IndexFunc(h.uris[i], func(n xml.Namespace) bool {
				return n.Prefix == name.Prefix
			})
			if ix >= 0 {
				return true
			}
		}
		return false
	}
	if !find(el.Name) {
		msg := lintUnknownNamespace(el.Name, "element")
		h.pushMessage(msg)
	}
	for _, a := range el.Attributes {
		if a.Name.Prefix == "" || a.Name.Prefix == "xml" {
			continue
		}
		ok := find(a.Name)
		if !ok {
			msg := lintUnknownNamespace(a.Name, "attribute")
			h.pushMessage(msg)
		}
	}
}

func (h *lintHandler) checkDuplicateNamespaces(el xml.Element) {
	for _, n := range el.NS {
		for i := len(h.uris) - 1; i >= 0; i-- {
			var (
				duplicate bool
				redundant bool
			)
			for _, x := range h.uris[i] {
				if x.Prefix == n.Prefix {
					duplicate = true
				}
				if x.Prefix == n.Prefix && x.URI == n.URI {
					redundant = true
				}

				if duplicate || redundant {
					break
				}
			}
			if redundant {
				msg := lintRedundantNamespace(el.Name, n.URI)
				h.pushMessage(msg)
			}
			if duplicate && !redundant {
				msg := lintDuplicateNamespace(el.Name, n.Prefix)
				h.pushMessage(msg)
			}
		}
	}
}

func (h *lintHandler) checkAttributes(el xml.Element) {
	seen := make(map[string]struct{})
	for _, a := range el.Attributes {
		_, ok := seen[a.ExpandedName()]
		if ok {
			msg := lintDuplicateAttr(el.Name, a.Name)
			h.pushMessage(msg)
		} else {
			seen[a.Name.ExpandedName()] = struct{}{}
		}
	}
}

func (h *lintHandler) checkId(el xml.Element) {
	id, err := el.GetAttribute("id")
	if err != nil {
		return
	}
	_, ok := h.idents[id.Value]
	if ok {
		msg := lintDuplicateId(el.Name, id.Value)
		h.pushMessage(msg)
	} else {
		h.idents[id.Value] = struct{}{}
	}
}

func (h *lintHandler) checkUnusedID() {
	for id := range h.idents {
		_, ok := h.refs[id]
		if !ok {
			msg := lintUnusedId(id)
			h.pushMessage(msg)
		}
	}
}

func (h *lintHandler) checkMaxDepth() {
	if h.maxDepthAllow > 0 && h.maxDepth >= h.maxDepthAllow {
		msg := lintMaxDepth(h.maxDepth, h.maxDepthAllow)
		h.pushMessage(msg)
	}
}

func (h *lintHandler) enter() {
	n := len(h.names)
	if n > 0 {
		h.names[n-1].Inc()
	}
}

func (h *lintHandler) pushName(name xml.Name) {
	n := &lintName{
		Name: name,
	}
	h.names = append(h.names, n)
	h.maxDepth = max(h.maxDepth, len(h.names))
}

func (h *lintHandler) pushNamespaces(ns []xml.Namespace) {
	h.uris = append(h.uris, ns)
}

func (h *lintHandler) popName() (*lintName, bool) {
	n := len(h.names)
	if n == 0 {
		return nil, false
	}

	name := h.names[n-1]
	h.names = h.names[:n-1]
	return name, true
}

func (h *lintHandler) popNamespaces() {
	n := len(h.uris)
	if n == 0 {
		return
	}
	h.uris = h.uris[:n-1]
}

func (h *lintHandler) pushMessage(msg LintMessage) {
	h.messages = append(h.messages, msg)
}

func lintForbiddenXmlPI() LintMessage {
	return LintMessage{
		Severity: Warning,
		Code:     CodeForbiddenXmlPI,
		Message:  "processing instruction xml only allow at beginning of document",
	}
}

func lintDuplicateId(name xml.Name, id string) LintMessage {
	msg := fmt.Sprintf("duplicate id %q on element %s", id, name.QualifiedName())
	return LintMessage{
		Severity: Warning,
		Code:     CodeDuplicateID,
		Message:  msg,
	}
}

func lintUnusedId(id string) LintMessage {
	msg := fmt.Sprintf("id %q is defined but never used in document", id)
	return LintMessage{
		Severity: Warning,
		Code:     CodeUnusedID,
		Message:  msg,
	}
}

func lintDuplicateAttr(name, attr xml.Name) LintMessage {
	msg := fmt.Sprintf("duplicate attribute %q on element %s", attr.QualifiedName(), name.QualifiedName())
	return LintMessage{
		Severity: Warning,
		Code:     CodeDuplicateAttr,
		Message:  msg,
	}
}

func lintDuplicateNamespace(name xml.Name, prefix string) LintMessage {
	msg := fmt.Sprintf("duplicate namespace with prefix %q on element %s", prefix, name.QualifiedName())
	return LintMessage{
		Severity: Warning,
		Code:     CodeDuplicateNamespacePrefix,
		Message:  msg,
	}
}

func lintRedundantNamespace(name xml.Name, uri string) LintMessage {
	msg := fmt.Sprintf("duplicate namespace uri %q on element %s", uri, name.QualifiedName())
	return LintMessage{
		Severity: Warning,
		Code:     CodeDuplicateNamespaceUri,
		Message:  msg,
	}
}

func lintUnknownNamespace(name xml.Name, kind string) LintMessage {
	msg := fmt.Sprintf("unknown prefix used for %s %s", kind, name.QualifiedName())
	return LintMessage{
		Severity: Warning,
		Code:     CodeUnknownNamespace,
		Message:  msg,
	}
}

func lintEmptyElement(name xml.Name) LintMessage {
	msg := fmt.Sprintf("%s has no children", name.QualifiedName())
	return LintMessage{
		Severity: Warning,
		Code:     CodeEmptyElement,
		Message:  msg,
	}
}

func lintMaxDepth(maxDepth, maxDepthAllow int) LintMessage {
	msg := fmt.Sprintf("document has max depth of %d - max allow %d", maxDepth, maxDepthAllow)
	return LintMessage{
		Severity: Warning,
		Code:     CodeDepthElement,
		Message:  msg,
	}
}

func lintChildCount(name xml.Name, maxCount, maxCountAllow int) LintMessage {
	msg := fmt.Sprintf("%s has %d children - max allow %d", name.QualifiedName(), maxCount, maxCountAllow)
	return LintMessage{
		Severity: Warning,
		Code:     CodeChildElement,
		Message:  msg,
	}
}
