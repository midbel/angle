package svg

import (
	"github.com/midbel/angle/xml"
)

type Text struct {
	*Attributes

	origin Point
	value  string

	anchor   string
	baseline string

	fill Color
	font Font
}

func NewText(x, y float64, text string) *Text {
	return &Text{
		Attributes: NewAttributes(),
		origin:     NewPoint(x, y),
		value:      text,
		fill:       Black,
		font:       NewFont(DefaultFontSize, SansSerif, WeightNormal),
	}
}

func (t *Text) Element() (xml.Node, error) {
	if err := t.Validate(); err != nil {
		return nil, err
	}
	attrs := []*xml.Attribute{
		xml.NewAttribute(xml.NewName("fill"), string(t.fill)),
		xml.NewAttribute(xml.NewName("text-anchor"), t.anchor),
		xml.NewAttribute(xml.NewName("dominant-baseline"), t.baseline),
	}
	attrs = append(attrs, t.origin.attributes()...)
	attrs = append(attrs, t.font.attributes()...)
	attrs = append(attrs, t.Attributes.attributes()...)

	el := xml.NewElement(xml.NewName("text"))
	for _, a := range cleanAttrs(attrs) {
		if err := el.AddAttribute(a); err != nil {
			return nil, err
		}
	}
	if err := el.AppendChild(xml.NewText(t.value)); err != nil {
		return nil, err
	}
	return el, nil
}

func (t *Text) Move(x, y float64) *Text {
	t.origin.Move(x, y)
	return t
}

func (t *Text) Baseline(base string) *Text {
	t.baseline = base
	return t
}

func (t *Text) Anchor(anchor string) *Text {
	t.anchor = anchor
	return t
}

func (t *Text) Fill(fill Color) *Text {
	t.fill = fill
	return t
}

func (t *Text) Font(font Font) *Text {
	t.font = font
	return t
}

func (t *Text) Width() float64 {
	return t.font.EstimateWidth(t.value)
}

func (t *Text) Validate() error {
	if err := t.origin.Validate(); err != nil {
		return err
	}
	if err := t.font.Validate(); err != nil {
		return err
	}
	return nil
}
