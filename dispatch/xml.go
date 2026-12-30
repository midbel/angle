package dispatch

import (
	"github.com/midbel/angle/xml"
)

type dispatchNodeType interface {
	xml.Node
	*xml.Comment | *xml.Text | *xml.PI
}
