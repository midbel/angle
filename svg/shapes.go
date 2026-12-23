package svg

import (
	"slices"
	"strings"

	"github.com/midbel/angle/xml"
)

type Rect struct {
	*Attributes

	origin Point
	size   Size

	radius Radius

	fill   Color
	stroke Stroke
}

func NewRect(x, y, width, height float64) *Rect {
	return &Rect{
		Attributes: NewAttributes(),
		origin:     NewPoint(x, y),
		size:       NewSize(width, height),
	}
}

func (r *Rect) Element() (xml.Node, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	attrs := []*xml.Attribute{
		xml.NewAttribute(xml.NewName("fill"), string(r.fill)),
	}
	attrs = append(attrs, r.origin.attributes()...)
	attrs = append(attrs, r.size.attributes()...)
	attrs = append(attrs, r.radius.attributes()...)
	attrs = append(attrs, r.stroke.attributes()...)
	attrs = append(attrs, r.Attributes.attributes()...)

	el := xml.NewElement(xml.NewName("rect"))
	for _, a := range cleanAttrs(attrs) {
		if err := el.AddAttribute(a); err != nil {
			return nil, err
		}
	}
	return el, nil
}

func (r *Rect) Resize(width, height float64) *Rect {
	r.size.Resize(width, height)
	return r
}

func (r *Rect) Move(x, y float64) *Rect {
	r.origin.Move(x, y)
	return r
}

func (r *Rect) Radius(rx, ry float64) *Rect {
	r.radius = NewRadius(rx, ry)
	return r
}

func (r *Rect) Fill(fill Color) *Rect {
	r.fill = fill
	return r
}

func (r *Rect) Stroke(stroke Stroke) *Rect {
	r.stroke = stroke
	return r
}

func (r *Rect) Validate() error {
	if err := r.origin.Validate(); err != nil {
		return err
	}
	if err := r.radius.Validate(); err != nil {
		return err
	}
	if err := r.size.Validate(); err != nil {
		return err
	}
	if err := r.stroke.Validate(); err != nil {
		return err
	}
	return nil
}

type Polygon struct {
	*Attributes

	points []Point
	fill   Color
	stroke Stroke
}

func NewPolygon(points ...Point) Polygon {
	return Polygon{
		Attributes: NewAttributes(),
		points:     slices.Clone(points),
	}
}

func (p Polygon) Fill(fill Color) Polygon {
	p.fill = fill
	return p
}

func (p Polygon) Stroke(stroke Stroke) Polygon {
	p.stroke = stroke
	return p
}

func (p Polygon) Validate() error {
	for i := range p.points {
		if err := p.points[i].Validate(); err != nil {
			return err
		}
	}
	if err := p.stroke.Validate(); err != nil {
		return err
	}
	return nil
}

func (p Polygon) Element() (xml.Node, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	attrs := []*xml.Attribute{
		xml.NewAttribute(xml.NewName("points"), p.getPoints()),
		xml.NewAttribute(xml.NewName("fill"), string(p.fill)),
	}
	attrs = append(attrs, p.stroke.attributes()...)
	el := xml.NewElement(xml.NewName("polygon"))
	for _, a := range cleanAttrs(attrs) {
		if err := el.AddAttribute(a); err != nil {
			return nil, err
		}
	}
	return el, nil
}

func (p Polygon) getPoints() string {
	var str strings.Builder
	for i := range p.points {
		if i > 0 {
			str.WriteString(", ")
		}
		str.WriteString(f2s(p.points[i].x))
		str.WriteRune(' ')
		str.WriteString(f2s(p.points[i].y))
	}
	return str.String()
}

type Circle struct {
	*Attributes

	origin Point
	radius float64

	fill   Color
	stroke Stroke
}

func NewCircle(x, y, r float64) *Circle {
	return &Circle{
		Attributes: NewAttributes(),
		origin:     NewPoint(x, y),
		radius:     r,
	}
}

func (c *Circle) Move(x, y float64) *Circle {
	c.origin.Move(x, y)
	return c
}

func (c *Circle) Resize(r float64) *Circle {
	c.radius = r
	return c
}

func (c *Circle) Fill(fill Color) *Circle {
	c.fill = fill
	return c
}

func (c *Circle) Stroke(stroke Stroke) *Circle {
	c.stroke = stroke
	return c
}

func (c *Circle) Element() (xml.Node, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	attrs := []*xml.Attribute{
		xml.NewAttribute(xml.NewName("fill"), string(c.fill)),
		xml.NewAttribute(xml.NewName("r"), f2s(c.radius)),
	}
	attrs = append(attrs, c.origin.centerAttributes()...)
	attrs = append(attrs, c.stroke.attributes()...)
	attrs = append(attrs, c.Attributes.attributes()...)

	el := xml.NewElement(xml.NewName("circle"))
	for _, a := range cleanAttrs(attrs) {
		if err := el.AddAttribute(a); err != nil {
			return nil, err
		}
	}
	return el, nil
}

func (c *Circle) Validate() error {
	if err := isFinite(c.radius); err != nil {
		return err
	}
	if c.radius < 0 {
		return negative("radius")
	}
	if err := c.stroke.Validate(); err != nil {
		return err
	}
	if err := c.origin.Validate(); err != nil {
		return err
	}
	return nil
}

type Ellipse struct {
	*Attributes

	origin Point
	radius Radius

	fill   Color
	stroke Stroke
}

func NewEllipse(x, y, rx, ry float64) *Ellipse {
	return &Ellipse{
		Attributes: NewAttributes(),
		origin:     NewPoint(x, y),
		radius:     NewRadius(rx, ry),
	}
}

func (e *Ellipse) Move(x, y float64) *Ellipse {
	e.origin.Move(x, y)
	return e
}

func (e *Ellipse) Resize(rx, ry float64) *Ellipse {
	e.radius = NewRadius(rx, ry)
	return e
}

func (e *Ellipse) Fill(fill Color) *Ellipse {
	e.fill = fill
	return e
}

func (e *Ellipse) Stroke(stroke Stroke) *Ellipse {
	e.stroke = stroke
	return e
}

func (e *Ellipse) Element() (xml.Node, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}
	attrs := []*xml.Attribute{
		xml.NewAttribute(xml.NewName("fill"), string(e.fill)),
	}
	attrs = append(attrs, e.origin.centerAttributes()...)
	attrs = append(attrs, e.radius.attributes()...)
	attrs = append(attrs, e.stroke.attributes()...)
	attrs = append(attrs, e.Attributes.attributes()...)

	el := xml.NewElement(xml.NewName("ellipse"))
	for _, a := range cleanAttrs(attrs) {
		if err := el.AddAttribute(a); err != nil {
			return nil, err
		}
	}
	return el, nil
}

func (e *Ellipse) Validate() error {
	if err := e.radius.Validate(); err != nil {
		return err
	}
	if err := e.stroke.Validate(); err != nil {
		return err
	}
	if err := e.origin.Validate(); err != nil {
		return err
	}
	return nil
}
