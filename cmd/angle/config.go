package main

import (
	"os"
	"strconv"

	"github.com/midbel/angle"
	"github.com/midbel/angle/dispatch"
	"github.com/midbel/angle/xml"
	"github.com/midbel/angle/xpath"
)

func createContext(file string) (*xpath.Context, error) {
	r, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	var (
		ch = newContextHandler()
		rs = dispatch.New()
	)
	rs.SetDefaultNamespace(angle.NamespaceURI)
	rs.OnOpenPath("/angle/namespaces/namespace", ch.onNamespace)
	rs.OnOpenPath("/angle/variables/variable", ch.onVariable)
	if err := rs.Read(r); err != nil {
		return nil, err
	}
	return ch.ctx, nil
}

type contextHandler struct {
	ctx *xpath.Context
}

func newContextHandler() *contextHandler {
	return &contextHandler{
		ctx: xpath.DefaultContext(),
	}
}

func (c *contextHandler) onNamespace(r *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	prefix, err := el.GetAttribute("prefix")
	if err != nil {
		return dispatch.Done, nil
	}
	r.OnTextOnce(func(r *dispatch.Reader, ps dispatch.Path, txt xml.Text) (dispatch.Result, error) {
		c.ctx.RegisterNS(prefix.Value, txt.Content())
		return dispatch.Done, nil
	})
	return dispatch.Done, nil
}

func (c *contextHandler) onVariable(r *dispatch.Reader, ps dispatch.Path, el xml.Element) (dispatch.Result, error) {
	id, err := el.GetAttribute("ident")
	if err != nil {
		return dispatch.Done, nil
	}

	var kind string
	if kd, err := el.GetAttribute("type"); err == nil {
		kind = kd.Value
	}
	r.OnTextOnce(func(r *dispatch.Reader, ps dispatch.Path, txt xml.Text) (dispatch.Result, error) {
		var (
			value any
			err   error
		)
		switch str := txt.Content(); kind {
		case "float", "number":
			value, err = strconv.ParseFloat(str, 64)
		case "int", "integer":
			value, err = strconv.ParseInt(str, 0, 64)
		case "bool", "boolean":
			value, err = strconv.ParseBool(str)
		default:
			value = str
		}
		if err == nil {
			c.ctx.RegisterVar(id.Value, value)
		}
		return dispatch.Done, err
	})
	return dispatch.Done, nil
}
