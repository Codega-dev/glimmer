package diagram

import "strings"

// C4Data is the C4 payload of a node: what kind of element it is, its
// technology and description, the sprite and tags it names, and the fields
// `UpdateElementStyle` sets. Its colours are not here: they are the node's
// Style (fill, stroke and color for the background, border and font colour).
//
// A boundary, a deployment node and a relation have no payload of their own;
// their C4 facts are in Extras under the namespace [C4Namespace] (see the C4
// key constants).
type C4Data struct {
	// Type is the element's kind as C4 names it: "person", "system",
	// "container" or "component", with `_db` or `_queue` for a database or a
	// queue, and `external_` in front for an element outside the system
	// ("external_system_db", "container_queue", ...).
	Type string
	// Technology and Description are the element's own texts; either may be empty.
	Technology, Description Text
	// Sprite and Tags are kept as written and never drawn.
	Sprite, Tags string
	// Shadowing, Shape, LegendText and LegendSprite are what UpdateElementStyle
	// set and nothing draws. StyleSprite and StyleTechn are its `sprite` and
	// `techn`, which replace the element's own in Mermaid's database; they are
	// kept apart so an edit of the element's technology never lands in a
	// style statement.
	Shadowing, Shape, LegendText, LegendSprite string
	StyleSprite, StyleTechn                    string
}

// The Extras keys, in the namespace C4Namespace, of the C4 facts that have no
// typed home.
//
// A boundary has C4TypeKey (the word shown in brackets under its title),
// C4DescrKey, C4TechnKey, C4SpriteKey, C4TagsKey and C4LinkKey; a deployment
// node also C4NodeKey ("node", "nodeL" or "nodeR"); UpdateElementStyle's other
// fields on one are C4ShadowingKey, C4ShapeKey, C4LegendTextKey and
// C4LegendSpriteKey. A relation has C4TypeKey ("rel", "birel", "rel_u",
// "rel_d", "rel_l", "rel_r" or "rel_b"), C4TechnKey, C4DescrKey, C4SpriteKey,
// C4TagsKey, C4LinkKey, C4IndexKey (the first argument of RelIndex) and the
// offsets of UpdateRelStyle, C4OffsetXKey and C4OffsetYKey, as decimal
// integers. The document has C4ShapesPerRowKey and C4BoundariesPerRowKey when
// an UpdateLayoutConfig set them.
const (
	C4Namespace           = "c4"
	C4TypeKey             = "type"
	C4DescrKey            = "descr"
	C4TechnKey            = "techn"
	C4SpriteKey           = "sprite"
	C4TagsKey             = "tags"
	C4LinkKey             = "link"
	C4NodeKey             = "node"
	C4IndexKey            = "index"
	C4OffsetXKey          = "offsetX"
	C4OffsetYKey          = "offsetY"
	C4ShadowingKey        = "shadowing"
	C4ShapeKey            = "shape"
	C4LegendTextKey       = "legendText"
	C4LegendSpriteKey     = "legendSprite"
	C4StyleSpriteKey      = "styleSprite"
	C4StyleTechnKey       = "styleTechn"
	C4ShapesPerRowKey     = "shapesPerRow"
	C4BoundariesPerRowKey = "boundariesPerRow"
)

// C4Level is the part of a C4 element type that names its level: "person",
// "system", "container" or "component", or "" for a type that is none of them.
func C4Level(typ string) string {
	t := strings.TrimPrefix(typ, "external_")
	t = strings.TrimSuffix(strings.TrimSuffix(t, "_db"), "_queue")
	switch t {
	case "person", "system", "container", "component":
		return t
	}
	return ""
}

// C4External reports whether a C4 element type is an element outside the
// system (`Person_Ext`, `System_Ext`, ...).
func C4External(typ string) bool { return strings.HasPrefix(typ, "external_") }

// C4Database reports whether a C4 element type is a database (`SystemDb`, ...).
func C4Database(typ string) bool { return strings.HasSuffix(typ, "_db") }

// C4Queue reports whether a C4 element type is a queue (`ContainerQueue`, ...).
func C4Queue(typ string) bool { return strings.HasSuffix(typ, "_queue") }

// ValidC4Type reports whether typ is one of the 20 element types.
func ValidC4Type(typ string) bool {
	switch typ {
	case "person", "external_person":
		return true
	}
	level := C4Level(typ)
	if level == "" || level == "person" {
		return false
	}
	t := strings.TrimPrefix(typ, "external_")
	return t == level || t == level+"_db" || t == level+"_queue"
}
