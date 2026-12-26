package editors

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"sync/atomic"
)

// ObserveLTS folds a remote stamp into the local counter (hybrid-logical
// clock receive rule): locally minted stamps stay above anything observed,
// so (LTS, Author) orders ops across peers without collisions. Call it for
// every remotely-received op before applying anything local.
func ObserveLTS(remote uint64) {
	for {
		cur := atomic.LoadUint64(&lamportCounter)
		if remote < cur {
			return
		}
		if atomic.CompareAndSwapUint64(&lamportCounter, cur, remote+1) {
			return
		}
	}
}

// Op codec: versioned JSON bytes for every op type, so peers exchange
// mutations without sharing memory. The envelope carries identity and
// ordering; payloads carry op fields; node subtrees (OpInsertNode) encode
// recursively with attr values in typed envelopes (JSON numbers would
// otherwise blur int/float64 and break tolerant readers).
//
// Replicas must be unique per author string: two devices sharing one
// username mint indistinguishable (LTS, Author) pairs and order ties
// between them stop being deterministic. Qualify Author per replica
// (user/device/session); Phase 5 maps the server-vouched actor ID.

// opCodecVersion goes up with every change to what an op's bytes mean, and that
// includes the runs a parsed document has: an op names them by number. 3 made an
// escape or a character reference a run of its own. 4 is an op that names its document
// (Origin) instead of a save, and marks as OpSplitRun and OpSetAttr.
const opCodecVersion = 4

// ErrOtherVersion is wrapped by what UnmarshalOp and AdoptSnapshot return for
// bytes from a peer whose editor is of another version. The two cannot edit one
// document: a host stops taking part, says that one side has to be reloaded, and
// does not take a save of the other's for a base of its own.
var ErrOtherVersion = errors.New("editors: the other side runs another version of the editor; the older one has to be reloaded")

type opEnvelope struct {
	V       int               `json:"v"`
	Type    string            `json:"type"`
	Author  string            `json:"author"`
	HLC     uint64            `json:"hlc"`
	Base    map[string]uint64 `json:"base,omitempty"`
	Origin  uint64            `json:"origin,omitempty"`
	Payload json.RawMessage   `json:"payload"`
}

// MarshalOp encodes op. Unknown op types (foreign flavors) fail rather
// than degrade: silent op loss across peers is never acceptable.
//
// The metadata ops ("set-meta", "set-meta-block") were added without a codec
// version bump. A peer built before them fails to decode one with an error
// that wraps ErrUnknownOpType, the same as any foreign op, so the transport
// sees the loss and can resync; the old peer never applies half an edit.
func MarshalOp(op Op) ([]byte, error) {
	typ := op.Type()
	var payload any
	switch o := op.(type) {
	case *OpInsertText:
		payload = map[string]any{"node": o.NodeID, "offset": o.Offset, "text": o.Text}
	case *OpDeleteRange:
		payload = map[string]any{
			"anchor": posWire(o.Range.Anchor),
			"focus":  posWire(o.Range.Focus),
		}
	case *OpReplaceRange:
		payload = map[string]any{
			"anchor": posWire(o.Range.Anchor),
			"focus":  posWire(o.Range.Focus),
			"text":   o.NewText,
		}
	case *OpSplitNode:
		payload = map[string]any{
			"leaf": o.LeafID, "offset": o.Offset,
			"newBlock": o.NewBlockID, "newLeaf": o.NewLeafID,
			"contCheckbox": o.ContinueCheckbox, "newEmbed": o.NewEmbedID,
		}
	case *OpSplitRun:
		payload = map[string]any{"leaf": o.LeafID, "offset": o.Offset, "newLeaf": o.NewLeafID}
	case *OpJoinRuns:
		payload = map[string]any{"left": o.LeftID, "right": o.RightID}
	case *OpJoinNodes:
		payload = map[string]any{"left": o.LeftBlockID, "right": o.RightBlockID}
	case *OpInsertNode:
		payload = map[string]any{
			"parent": o.ParentID, "index": o.Index, "node": encodeNode(o.Inserted),
		}
	case *OpRemoveNode:
		payload = map[string]any{"node": o.NodeID}
	case *OpSetAttr:
		payload = map[string]any{"node": o.NodeID, "key": o.Key, "value": encodeAttrValue(o.Value)}
	case *OpSetMeta:
		p := map[string]any{"node": o.NodeID, "key": o.Key, "raw": o.Raw, "index": o.Index}
		if o.Remove {
			p["remove"] = true
		}
		if o.DropEmpty {
			p["dropEmpty"] = true
		}
		payload = p
	case *OpSetMetaBlock:
		// A JSON null is "no block"; the empty string is never a block.
		var block any
		if o.Block != nil {
			block = *o.Block
		}
		payload = map[string]any{"node": o.NodeID, "block": block}
	default:
		return nil, fmt.Errorf("opcodec: unknown op type %T", op)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("opcodec: payload: %w", err)
	}
	return json.Marshal(opEnvelope{V: opCodecVersion, Type: typ, Author: op.Author(), HLC: op.LTS(), Base: op.Base(), Origin: op.Origin(), Payload: raw})
}

func posWire(p Position) map[string]any {
	return map[string]any{"node": p.NodeID, "offset": p.Offset}
}

func posUnwire(v any) (Position, error) {
	m, ok := v.(map[string]any)
	if !ok {
		return Position{}, fmt.Errorf("opcodec: position not an object")
	}
	id, _ := m["node"].(string)
	off, err := intOf(m["offset"])
	if err != nil {
		return Position{}, fmt.Errorf("opcodec: position offset: %v", err)
	}
	return Position{NodeID: id, Offset: off}, nil
}

// encodeAttrValue wraps non-JSON-native scalars so a codec round-trip
// preserves Go types: strings and bools pass through, numbers carry an
// explicit marker, maps and slices recurse, nil stays nil.
func encodeAttrValue(v any) any {
	switch t := v.(type) {
	case nil, string, bool:
		return v
	case int:
		return map[string]any{"$n": float64(t)}
	case int64:
		return map[string]any{"$n": float64(t)}
	case float64:
		return map[string]any{"$n": t}
	case []any:
		out := make([]any, len(t))
		for i, e := range t {
			out[i] = encodeAttrValue(e)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, e := range t {
			out[k] = encodeAttrValue(e)
		}
		return out
	default:
		// Renderer pointers and other process-local state never belong
		// in attrs (state-in-attrs rule); anything else stringifies
		// rather than failing the whole op.
		return fmt.Sprintf("%v", v)
	}
}

// decodeAttrValue inverts encodeAttrValue: $n markers decode to int when
// integral (matching what Go code stores), else float64.
func decodeAttrValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		if len(t) == 1 {
			if n, ok := t["$n"].(float64); ok {
				if n == float64(int64(n)) {
					return int(n)
				}
				return n
			}
		}
		out := make(map[string]any, len(t))
		for k, e := range t {
			out[k] = decodeAttrValue(e)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, e := range t {
			out[i] = decodeAttrValue(e)
		}
		return out
	default:
		return v
	}
}

func intOf(v any) (int, error) {
	// Tolerant: payloads may carry JSON numbers (float64) or Go ints.
	switch n := v.(type) {
	case int:
		return n, nil
	case int64:
		return int(n), nil
	case float64:
		return int(n), nil
	}
	return 0, fmt.Errorf("not a number (%T)", v)
}

func boolOf(v any) bool {
	b, _ := v.(bool)
	return b
}

func strOf(v any) string {
	s, _ := v.(string)
	return s
}

// UnmarshalOp decodes op bytes produced by MarshalOp. Node subtrees
// rebuild through flavor: plain shells come from NodeFactory, embed
// renderers from resolveEmbed (nil keeps a placeholder shell — attrs
// survive, paint degrades). Unknown types and versions fail: see MarshalOp and
// ErrOtherVersion.
func UnmarshalOp(data []byte, flavor Flavor, resolveEmbed func(kind string, attrs map[string]any) EmbedRenderer) (Op, error) {
	var env opEnvelope
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, fmt.Errorf("opcodec: envelope: %w", err)
	}
	if env.V != opCodecVersion {
		return nil, fmt.Errorf("%w (its ops are version %d, these %d)", ErrOtherVersion, env.V, opCodecVersion)
	}
	var payload map[string]any
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		return nil, fmt.Errorf("opcodec: payload: %w", err)
	}
	switch env.Type {
	case "insert-text":
		off, err := intOf(payload["offset"])
		if err != nil {
			return nil, err
		}
		return &OpInsertText{
			NodeID: strOf(payload["node"]), Offset: off,
			Text:     strOf(payload["text"]),
			AuthorID: env.Author, Stamp: env.HLC,
			BaseVec: env.Base, OriginVal: env.Origin,
		}, nil
	case "delete-range":
		a, err := posUnwire(payload["anchor"])
		if err != nil {
			return nil, err
		}
		f, err := posUnwire(payload["focus"])
		if err != nil {
			return nil, err
		}
		return &OpDeleteRange{
			Range:    Range{Anchor: a, Focus: f},
			AuthorID: env.Author, Stamp: env.HLC,
			BaseVec: env.Base, OriginVal: env.Origin,
		}, nil
	case "replace-range":
		a, err := posUnwire(payload["anchor"])
		if err != nil {
			return nil, err
		}
		f, err := posUnwire(payload["focus"])
		if err != nil {
			return nil, err
		}
		return &OpReplaceRange{
			Range:    Range{Anchor: a, Focus: f},
			NewText:  strOf(payload["text"]),
			AuthorID: env.Author, Stamp: env.HLC,
			BaseVec: env.Base, OriginVal: env.Origin,
		}, nil
	case "split-node":
		off, err := intOf(payload["offset"])
		if err != nil {
			return nil, err
		}
		return &OpSplitNode{
			LeafID: strOf(payload["leaf"]), Offset: off,
			NewBlockID: strOf(payload["newBlock"]), NewLeafID: strOf(payload["newLeaf"]),
			ContinueCheckbox: boolOf(payload["contCheckbox"]), NewEmbedID: strOf(payload["newEmbed"]),
			AuthorID: env.Author, Stamp: env.HLC,
			BaseVec: env.Base, OriginVal: env.Origin,
		}, nil
	case "split-run":
		off, err := intOf(payload["offset"])
		if err != nil {
			return nil, err
		}
		return &OpSplitRun{
			LeafID: strOf(payload["leaf"]), Offset: off, NewLeafID: strOf(payload["newLeaf"]),
			AuthorID: env.Author, Stamp: env.HLC,
			BaseVec: env.Base, OriginVal: env.Origin,
		}, nil
	case "join-runs":
		return &OpJoinRuns{
			LeftID: strOf(payload["left"]), RightID: strOf(payload["right"]),
			AuthorID: env.Author, Stamp: env.HLC,
			BaseVec: env.Base, OriginVal: env.Origin,
		}, nil
	case "join-nodes":
		return &OpJoinNodes{
			LeftBlockID: strOf(payload["left"]), RightBlockID: strOf(payload["right"]),
			AuthorID: env.Author, Stamp: env.HLC,
			BaseVec: env.Base, OriginVal: env.Origin,
		}, nil
	case "insert-node":
		idx, err := intOf(payload["index"])
		if err != nil {
			return nil, err
		}
		node, err := decodeNode(payload["node"], flavor, resolveEmbed)
		if err != nil {
			return nil, err
		}
		return &OpInsertNode{
			ParentID: strOf(payload["parent"]), Index: idx, Inserted: node,
			AuthorID: env.Author, Stamp: env.HLC,
			BaseVec: env.Base, OriginVal: env.Origin,
		}, nil
	case "remove-node":
		return &OpRemoveNode{
			NodeID:   strOf(payload["node"]),
			AuthorID: env.Author, Stamp: env.HLC,
			BaseVec: env.Base, OriginVal: env.Origin,
		}, nil
	case "set-attr":
		return &OpSetAttr{
			NodeID: strOf(payload["node"]), Key: strOf(payload["key"]),
			Value:    decodeAttrValue(payload["value"]),
			AuthorID: env.Author, Stamp: env.HLC,
			BaseVec: env.Base, OriginVal: env.Origin,
		}, nil
	case "set-meta":
		idx, err := intOf(payload["index"])
		if err != nil {
			return nil, err
		}
		return &OpSetMeta{
			NodeID: strOf(payload["node"]), Key: strOf(payload["key"]),
			Raw: strOf(payload["raw"]), Index: idx,
			Remove: boolOf(payload["remove"]), DropEmpty: boolOf(payload["dropEmpty"]),
			AuthorID: env.Author, Stamp: env.HLC,
			BaseVec: env.Base, OriginVal: env.Origin,
		}, nil
	case "set-meta-block":
		op := &OpSetMetaBlock{
			NodeID:   strOf(payload["node"]),
			AuthorID: env.Author, Stamp: env.HLC,
			BaseVec: env.Base, OriginVal: env.Origin,
		}
		if s, ok := payload["block"].(string); ok {
			op.Block = &s
		}
		return op, nil
	}
	return nil, fmt.Errorf("%w %q", ErrUnknownOpType, env.Type)
}

// encodeNode serializes a node subtree: type tag, stable ID, text, typed
// attrs, and children. Embed renderers stay process-local (only kind+attrs
// travel); container chrome travels as its kind string.
func encodeNode(n Node) map[string]any {
	if n == nil {
		return nil
	}
	attrs := n.Attrs()
	if _, ok := attrs[highlightAttr]; ok { // each editor works them out for itself
		attrs = maps.Clone(attrs)
		delete(attrs, highlightAttr)
	}
	m := map[string]any{
		"type":  n.Type(),
		"id":    n.NodeID(),
		"text":  n.Text(),
		"attrs": encodeAttrValue(attrs),
	}
	if eb, ok := n.(*EmbedNode); ok {
		m["kind"] = eb.Kind()
	}
	if c, ok := n.(*ContainerNode); ok {
		m["chrome"] = c.ChromeKind()
	}
	kids := make([]any, 0, len(n.Children()))
	for _, ch := range n.Children() {
		kids = append(kids, encodeNode(ch))
	}
	m["kids"] = kids
	return m
}

// decodeNode rebuilds a node subtree: shells from the flavor's
// NodeFactory (nil factory falls back to generic shells below), embed
// renderers from resolveEmbed, container chrome by kind. IDs, text, and
// attrs restore verbatim so anchors and undo-by-ID survive the trip.
func decodeNode(v any, flavor Flavor, resolveEmbed func(kind string, attrs map[string]any) EmbedRenderer) (Node, error) {
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("opcodec: node not an object")
	}
	typ := strOf(m["type"])
	var n Node
	if flavor != nil {
		n = flavor.NodeFactory(typ)
	}
	if n == nil {
		n = genericNodeShell(typ)
	}
	if n == nil {
		return nil, fmt.Errorf("opcodec: unknown node type %q", typ)
	}
	// Stable ID first: everything else addresses by it. One made up here would be
	// another on every replica.
	id := strOf(m["id"])
	if id == "" {
		return nil, fmt.Errorf("opcodec: a %s without an id", typ)
	}
	if bn := baseOf(n); bn != nil {
		bn.id = id
	}
	n.SetText(strOf(m["text"]))
	if attrs, ok := m["attrs"].(map[string]any); ok {
		for k, val := range attrs {
			n.SetAttr(k, decodeAttrValue(val))
		}
	}
	// A shell may come with content of its own, as a new code block does.
	n.SetChildren(nil)
	kids, _ := m["kids"].([]any)
	for _, k := range kids {
		ch, err := decodeNode(k, flavor, resolveEmbed)
		if err != nil {
			return nil, err
		}
		n.AppendChild(ch)
	}
	// Embeds need their process-local renderer back; unknown kinds (or a
	// nil resolver) keep a placeholder shell with attrs intact.
	if eb, ok := n.(*EmbedNode); ok {
		kind, _ := eb.Attr("kind").(string)
		if kind == "" {
			kind, _ = m["kind"].(string)
			if kind != "" {
				eb.SetAttr("kind", kind)
			}
		}
		if resolveEmbed != nil && kind != "" {
			if r := resolveEmbed(kind, eb.Attrs()); r != nil {
				eb.Renderer = r
			}
		}
	}
	// Containers restore their chrome by kind; unknown chromes stay
	// transparent rather than failing the op.
	if c, ok := n.(*ContainerNode); ok {
		chrome, _ := m["chrome"].(string)
		restoreChrome(c, chrome)
	}
	return n, nil
}

// restoreChrome gives a container the decoration its saved kind names; an
// unknown kind leaves it transparent.
func restoreChrome(c *ContainerNode, kind string) {
	if kind == "blockquote" {
		c.Chrome = blockquoteChrome{}
	}
}

// baseOf reaches a node's BaseNode for ID restoration (same package).
func baseOf(n Node) *BaseNode {
	switch t := n.(type) {
	case *DocNode:
		return &t.BaseNode
	case *ParagraphNode:
		return &t.BaseNode
	case *TextRunNode:
		return &t.BaseNode
	case *CodeBlockNode:
		return &t.BaseNode
	case *ListNode:
		return &t.BaseNode
	case *ListItemNode:
		return &t.BaseNode
	case *ThematicBreakNode:
		return &t.BaseNode
	case *HardBreakNode:
		return &t.BaseNode
	case *ContainerNode:
		return &t.BaseNode
	case *EmbedNode:
		return &t.BaseNode
	}
	return nil
}

// genericNodeShell builds an empty shell for core node types when the
// flavor's NodeFactory declines. Unknown types return nil (fail loud).
func genericNodeShell(typ string) Node {
	switch typ {
	case "doc":
		return NewDocNode()
	case "paragraph":
		return NewParagraphNode()
	case "text":
		return NewTextRunNode("")
	case "code_block":
		return NewCodeBlockNode("", "")
	case "list":
		return NewListNode(false)
	case "list_item":
		return NewListItemNode()
	case "thematic_break":
		return NewThematicBreakNode()
	case "hard_break":
		return NewHardBreakNode()
	case "container":
		return NewContainerNode(nil)
	case "embed":
		return NewEmbedNode(nil)
	}
	return nil
}
