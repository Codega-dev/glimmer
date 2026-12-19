package mermaid

import (
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

// validShapes is every name Mermaid 12.4.1's `shapes` map accepts in
// `@{ shape: name }` (shapes.ts: each shortName, alias and internal alias,
// and the undocumented shapes). A name outside it makes the statement an
// error in Mermaid, so here it is a raw statement.
var validShapes = func() map[string]bool {
	m := map[string]bool{}
	for _, n := range strings.Fields(`
anchor bang block_arrow bolt bow-rect bow-tie-rectangle bpmn-activity bpmn-annotation bpmn-boundary
bpmn-data bpmn-data-store bpmn-end bpmn-gateway bpmn-intermediate bpmn-start brace brace-l brace-r braces
browser bucket card choice circ circle classBox cloud collapsedGroup collate com-link comment composite
console cross-circ crossed-circle curv-trap curved-trapezoid cyl cylinder das data-store database
datastore db dbl-circ decision defaultMindmapNode delay diam diamond directory disk display div-proc
div-rect divided-process divided-rectangle doc docs document documents double-circle doublecircle erBox
event extract f-circ filled-circle flag flip-tri flipped-triangle folder fork forkJoin fr-circ fr-rect
framed-circle framed-rectangle h-cyl half-rounded-rectangle hex hexagon horizontal-cylinder hourglass
icon iconCircle iconRounded iconSquare imageSquare in-out internal-storage inv-trapezoid inv_trapezoid
join junction kanbanItem labelRect lean-l lean-left lean-r lean-right lean_left lean_right
lightning-bolt lin-cyl lin-doc lin-proc lin-rect lined-cylinder lined-document lined-process
lined-rectangle loop-limit manual manual-file manual-input mindmapCircle notch-pent notch-rect
notched-pentagon notched-rectangle note odd out-in paper-tape person pill prepare priority proc process
processes procs question rect rectWithTitle rect_left_inv_arrow rectangle requirementBox rounded
roundedRect shaded-process sl-rect sloped-rectangle small-circle squareRect st-doc st-rect
stacked-document stacked-rectangle stadium start state stateEnd stateStart stop stored-data subproc
subprocess subroutine summary tag-doc tag-proc tag-rect tagged-document tagged-process
tagged-rectangle terminal text trap-b trap-t trapezoid trapezoid-bottom trapezoid-top tri triangle
usecaseActor usecaseActorAwesome usecaseActorHollow usecaseActorIcon usecaseBusiness usecaseEllipse
usecaseJsonTable win-pane window-pane sm-circ`) {
		m[n] = true
	}
	return m
}()

// namedShapes maps the `@{ shape: name }` names glimmer draws to its shapes.
// A valid name not listed draws as a rectangle and keeps its name in Extras.
var namedShapes = map[string]diagram.Shape{
	"rect": diagram.ShapeRect, "proc": diagram.ShapeRect, "process": diagram.ShapeRect,
	"rectangle": diagram.ShapeRect, "squareRect": diagram.ShapeRect,
	"rounded": diagram.ShapeRound, "event": diagram.ShapeRound, "roundedRect": diagram.ShapeRound,
	"stadium": diagram.ShapeStadium, "terminal": diagram.ShapeStadium, "pill": diagram.ShapeStadium,
	"fr-rect": diagram.ShapeSubroutine, "subprocess": diagram.ShapeSubroutine,
	"subproc": diagram.ShapeSubroutine, "framed-rectangle": diagram.ShapeSubroutine,
	"subroutine": diagram.ShapeSubroutine,
	"cyl":        diagram.ShapeCylinder, "db": diagram.ShapeCylinder, "database": diagram.ShapeCylinder,
	"cylinder": diagram.ShapeCylinder,
	"circle":   diagram.ShapeCircle, "circ": diagram.ShapeCircle,
	"dbl-circ": diagram.ShapeDoubleCircle, "double-circle": diagram.ShapeDoubleCircle,
	"doublecircle": diagram.ShapeDoubleCircle,
	"diam":         diagram.ShapeDiamond, "decision": diagram.ShapeDiamond, "diamond": diagram.ShapeDiamond,
	"question": diagram.ShapeDiamond,
	"hex":      diagram.ShapeHexagon, "hexagon": diagram.ShapeHexagon, "prepare": diagram.ShapeHexagon,
	"lean-r": diagram.ShapeLeanRight, "lean-right": diagram.ShapeLeanRight, "in-out": diagram.ShapeLeanRight,
	"lean_right": diagram.ShapeLeanRight,
	"lean-l":     diagram.ShapeLeanLeft, "lean-left": diagram.ShapeLeanLeft, "out-in": diagram.ShapeLeanLeft,
	"lean_left": diagram.ShapeLeanLeft,
	"trap-b":    diagram.ShapeTrapezoid, "priority": diagram.ShapeTrapezoid,
	"trapezoid-bottom": diagram.ShapeTrapezoid, "trapezoid": diagram.ShapeTrapezoid,
	"trap-t": diagram.ShapeTrapezoidAlt, "manual": diagram.ShapeTrapezoidAlt,
	"trapezoid-top": diagram.ShapeTrapezoidAlt, "inv-trapezoid": diagram.ShapeTrapezoidAlt,
	"inv_trapezoid": diagram.ShapeTrapezoidAlt,
	"odd":           diagram.ShapeAsymmetric, "rect_left_inv_arrow": diagram.ShapeAsymmetric,
	"bang": diagram.ShapeMindBang, "cloud": diagram.ShapeMindCloud,
	"fork": diagram.ShapeFork, "join": diagram.ShapeFork, "forkJoin": diagram.ShapeFork,
	"choice": diagram.ShapeChoice, "note": diagram.ShapeNote,
	"sm-circ": diagram.ShapeStateStart, "start": diagram.ShapeStateStart,
	"small-circle": diagram.ShapeStateStart, "stateStart": diagram.ShapeStateStart,
	"fr-circ": diagram.ShapeStateEnd, "stop": diagram.ShapeStateEnd,
	"framed-circle": diagram.ShapeStateEnd, "stateEnd": diagram.ShapeStateEnd,
	"person": diagram.ShapeC4Person,
}

// classicShapes maps the vertex types the bracket syntax produces.
var classicShapes = map[string]diagram.Shape{
	"square": diagram.ShapeRect, "rect": diagram.ShapeRect, "round": diagram.ShapeRound,
	"circle": diagram.ShapeCircle, "doublecircle": diagram.ShapeDoubleCircle,
	"ellipse": diagram.ShapeEllipse, "stadium": diagram.ShapeStadium,
	"subroutine": diagram.ShapeSubroutine, "cylinder": diagram.ShapeCylinder,
	"diamond": diagram.ShapeDiamond, "hexagon": diagram.ShapeHexagon, "odd": diagram.ShapeAsymmetric,
	"trapezoid": diagram.ShapeTrapezoid, "inv_trapezoid": diagram.ShapeTrapezoidAlt,
	"lean_right": diagram.ShapeLeanRight, "lean_left": diagram.ShapeLeanLeft,
}
