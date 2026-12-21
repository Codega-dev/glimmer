# Stepper widget — visual verification

Each section pairs a PNG in `docs/shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image. Reference: https://mui.com/material-ui/react-stepper/.

## stepper-horizontal

![stepper-horizontal](../shots/stepper-horizontal.png)

**Config:** Default horizontal linear Stepper. Step 0 completed, step 1 active, step 2 not yet reached.

**Expect:** Row of three nodes: a Primary circle with a check ('Account'), a Primary circle numbered '2' ('Address', active), a muted circle numbered '3' ('Review'). The connector from node 1→2 is Primary (path done); node 2→3 is a muted OutlineVariant line. Labels sit to the right of each circle.

## stepper-alt-label

![stepper-alt-label](../shots/stepper-alt-label.png)

**Config:** AlternativeLabel=true — each label sits centered beneath its circle; the connector runs between the circles above the labels.

**Expect:** Three circles evenly spaced across the top with labels centered underneath ('Account', 'Address', 'Review'). Connectors run circle-to-circle at the icon centres. Step 0 is a completed check, step 1 the active '2', step 2 the muted '3'.

## stepper-optional

![stepper-optional](../shots/stepper-optional.png)

**Config:** An optional step carries a caption beneath its label. Step 2 ('Review') is optional; step 0 active.

**Expect:** Three-node row. 'Review' shows a small 'Optional' caption (OnSurfaceVariant) under its label. Step 0 is the active '1'; nothing completed so both connectors are muted.

## stepper-error

![stepper-error](../shots/stepper-error.png)

**Config:** An errored step: an Error-toned circle with an error glyph, and an Error-toned caption message. Step 1 ('Address') has an error; step 0 completed.

**Expect:** Three-node row. 'Address' is an Error-filled circle with an error icon and a red 'Enter a valid address' caption under its label. Step 0 is a completed check with a Primary connector into the error node.

## stepper-disabled

![stepper-disabled](../shots/stepper-disabled.png)

**Config:** A disabled step is dimmed and inert. Step 2 ('Review') disabled; step 0 active.

**Expect:** Three-node row where 'Review' (circle + label) is visibly dimmed (disabled content opacity) versus the other two. Step 0 is the active '1'.

## stepper-nonlinear-complete

![stepper-nonlinear-complete](../shots/stepper-nonlinear-complete.png)

**Config:** NonLinear=true with the first two steps completed — every node is a live click target at runtime (not visible in a static shot). Shows the all-connectors-done look.

**Expect:** Three-node row: two Primary check circles ('Account', 'Address') joined by a Primary connector, then the active '3' ('Review'). The connector into 'Review' is Primary because step 1 is completed.

## stepper-completed-through

![stepper-completed-through](../shots/stepper-completed-through.png)

**Config:** Linear Stepper with SetCompletedThrough(2): Cart and Ship completed, Pay current, Review upcoming.

**Expect:** Row of four nodes: 'Cart' and 'Ship' are Primary check circles, 'Pay' is the active numbered circle, 'Review' is a muted upcoming circle. Connectors into Pay are Primary; the one into Review is muted.

## stepper-vertical

![stepper-vertical](../shots/stepper-vertical.png)

**Config:** Vertical Stepper with inline StepContent under the active step. Step 0 active with a content panel; connector continues down the left rail.

**Expect:** Column of three nodes top-to-bottom ('Account', 'Address', 'Review'). Under the active first node, an indented content line ('Enter your account details') sits between it and the next node. Vertical connectors join the circle centres down the left.

## stepper-vertical-midstep

![stepper-vertical-midstep](../shots/stepper-vertical-midstep.png)

**Config:** Vertical Stepper mid-flow: step 0 completed, step 1 active and expanded, step 2 pending. The content panel moves to the active (middle) step and pushes step 2 down.

**Expect:** Three vertical nodes. 'Account' is a completed check with a Primary connector down to the active 'Address' node, which shows an indented content line ('Enter your shipping address'); 'Review' sits below the content, muted. Connector below the content is muted.

