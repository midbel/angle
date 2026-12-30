package dispatch

import (
	"slices"

	"github.com/midbel/angle/xml"
)

type onPathHandler struct {
	Path
	OnElementFunc
}

type listeners struct {
	onOpenPath  []onPathHandler
	onClosePath []onPathHandler
	onOpen      map[xml.Name][]OnElementFunc
	onClose     map[xml.Name][]OnElementFunc
	onType      map[xml.NodeType][]OnTypeFunc
	onPi        map[xml.Name][]OnPiFunc
	onOpenAny   []OnElementFunc
	onCloseAny  []OnElementFunc
	onTypeAny   []OnTypeFunc
	onText      []OnTextFunc
	onComment   []OnCommentFunc
}

func createListeners() *listeners {
	s := &listeners{
		onOpen:  make(map[xml.Name][]OnElementFunc),
		onClose: make(map[xml.Name][]OnElementFunc),
		onPi:    make(map[xml.Name][]OnPiFunc),
		onType:  make(map[xml.NodeType][]OnTypeFunc),
	}
	return s
}

func (i *listeners) CommentFuncs() []OnCommentFunc {
	return slices.Clone(i.onComment)
}

func (i *listeners) OnComment(fn OnCommentFunc) {
	if fn == nil {
		return
	}
	i.onComment = append(i.onComment, fn)
}

func (i *listeners) DetachComment(at int) {
	if at < 0 || at >= len(i.onComment) {
		return
	}
	i.onComment = slices.Delete(i.onComment, at, at+1)
}

func (i *listeners) TextFuncs() []OnTextFunc {
	return slices.Clone(i.onText)
}

func (i *listeners) OnText(fn OnTextFunc) {
	if fn == nil {
		return
	}
	i.onText = append(i.onText, fn)
}

func (i *listeners) DetachText(at int) {
	if at < 0 || at >= len(i.onText) {
		return
	}
	i.onText = slices.Delete(i.onText, at, at+1)
}

func (i *listeners) PiFuncs(name xml.Name) []OnPiFunc {
	return slices.Clone(i.onPi[name])
}

func (i *listeners) OnPi(name xml.Name, fn OnPiFunc) {
	if fn == nil {
		return
	}
	i.onPi[name] = append(i.onPi[name], fn)
}

func (i *listeners) DetachPI(pi xml.PI, at int) {
	if at < 0 || at >= len(i.onPi[pi.Name]) {
		return
	}
	i.onPi[pi.Name] = slices.Delete(i.onPi[pi.Name], at, at+1)
}

func (i *listeners) OnType(kind xml.NodeType, fn OnTypeFunc) {
	if fn == nil {
		return
	}
	i.onType[kind] = append(i.onType[kind], fn)
}

func (i *listeners) TypeFuncs(kind xml.NodeType) []OnTypeFunc {
	return slices.Clone(i.onType[kind])
}

func (i *listeners) DetachType(kind xml.NodeType, at int) {
	if at < 0 || at >= len(i.onType[kind]) {
		return
	}
	i.onType[kind] = slices.Delete(i.onType[kind], at, at+1)
}

func (i *listeners) OnTypeAny(fn OnTypeFunc) {
	if fn == nil {
		return
	}
	i.onTypeAny = append(i.onTypeAny, fn)
}

func (i *listeners) TypeAnyFuncs() []OnTypeFunc {
	return slices.Clone(i.onTypeAny)
}

func (i *listeners) DetachTypeAny(at int) {
	if at < 0 || at >= len(i.onTypeAny) {
		return
	}
	i.onTypeAny = slices.Delete(i.onTypeAny, at, at+1)
}

func (i *listeners) OpenAnyFuncs() []OnElementFunc {
	return slices.Clone(i.onOpenAny)
}

func (i *listeners) OnOpenAny(fn OnElementFunc) {
	if fn == nil {
		return
	}
	i.onOpenAny = append(i.onOpenAny, fn)
}

func (i *listeners) DetachOpenAny(at int) {
	if at < 0 || at >= len(i.onOpenAny) {
		return
	}
	i.onOpenAny = slices.Delete(i.onOpenAny, at, at+1)
}

func (i *listeners) CloseAnyFuncs() []OnElementFunc {
	return slices.Clone(i.onCloseAny)
}

func (i *listeners) OnCloseAny(fn OnElementFunc) {
	if fn == nil {
		return
	}
	i.onCloseAny = append(i.onCloseAny, fn)
}

func (i *listeners) DetachCloseAny(at int) {
	if at < 0 || at >= len(i.onCloseAny) {
		return
	}
	i.onCloseAny = slices.Delete(i.onCloseAny, at, at+1)
}

func (i *listeners) OpenPathFuncs(path Path) []OnElementFunc {
	var all []OnElementFunc
	for _, h := range i.onOpenPath {
		ok := h.Equal(path)
		if !ok {
			continue
		}
		all = append(all, h.OnElementFunc)
	}
	return all
}

func (i *listeners) OnOpenPath(path Path, fn OnElementFunc) {
	if fn == nil {
		return
	}
	h := onPathHandler{
		Path:          path,
		OnElementFunc: fn,
	}
	i.onOpenPath = append(i.onOpenPath, h)
}

func (i *listeners) DetachOpenPath(path Path, at int) {
	// TODO
}

func (i *listeners) ClosePathFuncs(path Path) []OnElementFunc {
	var all []OnElementFunc
	for _, h := range i.onClosePath {
		ok := h.Equal(path)
		if !ok {
			continue
		}
		all = append(all, h.OnElementFunc)
	}
	return all
}

func (i *listeners) OnClosePath(path Path, fn OnElementFunc) {
	if fn == nil {
		return
	}
	h := onPathHandler{
		Path:          path,
		OnElementFunc: fn,
	}
	i.onClosePath = append(i.onClosePath, h)
}

func (i *listeners) DetachClosePath(path Path, at int) {
	// TODO
}

func (i *listeners) OpenFuncs(name xml.Name) []OnElementFunc {
	return slices.Clone(i.onOpen[name])
}

func (i *listeners) OnOpen(name xml.Name, fn OnElementFunc) {
	if fn == nil {
		return
	}
	i.onOpen[name] = append(i.onOpen[name], fn)
}

func (i *listeners) DetachOpen(name xml.Name, at int) {
	if at < 0 || at >= len(i.onOpen[name]) {
		return
	}
	i.onOpen[name] = slices.Delete(i.onOpen[name], at, at+1)
}

func (i *listeners) CloseFuncs(name xml.Name) []OnElementFunc {
	return slices.Clone(i.onClose[name])
}

func (i *listeners) OnClose(name xml.Name, fn OnElementFunc) {
	if fn == nil {
		return
	}
	i.onClose[name] = append(i.onClose[name], fn)
}

func (i *listeners) DetachClose(name xml.Name, at int) {
	if at < 0 || at >= len(i.onClose[name]) {
		return
	}
	i.onClose[name] = slices.Delete(i.onClose[name], at, at+1)
}
