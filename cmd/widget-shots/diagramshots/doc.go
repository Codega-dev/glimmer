// Package diagramshots renders the diagram view's building blocks for visual
// review: every node shape, the label forms (line breaks, bold, italic, sub and
// superscript, links, markdown wrapping) and the theme defaults beside a
// diagram's own raw style colours. The flowchart scenes (flowchart-*) draw
// diagrams of the anonymised wiki corpus through view.Build, the state-* scenes
// draw state diagrams, the er-* scenes entity relationship diagrams and the
// class-* scenes class diagrams, one element at a time, and flowchart-embed shows the editor's fence embed, drawn
// and not drawn.
//
// The flowchart, state, ER and class scenes are named flowchart-*, state-*, er-*
// and class-*, not diagram-*, because the shot registry groups a scene with the catalog widget its name starts with, and the
// catalog already has a Diagram (uml), whose scenes must share one canvas.
//
// **invariant:** every scene builds its widget fresh, from diagram/view's
// specimens or from a Mermaid source, so no scene shares state with another.
package diagramshots
