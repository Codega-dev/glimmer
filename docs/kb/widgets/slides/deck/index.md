# Deck

Part of `slides`: [overview and format](../index.md).

A slide deck written in markdown (SlideScript), shown as a page of slides and
presented full screen. It is as tall as its slides, so put it in a scrolling
Container.

- `SetSource` shows a text. One that is not a deck leaves the slides as they
  were, so nothing vanishes while the text is typed; `Show().Err()` says why.
- `SetFlavor` sets what reads the text and loads pictures, `Refresh` draws them
  when they have come.
- `SetGround` draws the slides on the window's surface instead of white: see
  [How a slide is drawn](../index.md#how-a-slide-is-drawn).
- `Present(i)` opens the deck full screen at slide `i`; `Speaker` lets it be read
  aloud.
- `SubscribeLinkFollowed` hears the links clicked on slides.
- `SlideAt` and `ScrollToSlide` keep another view, such as the source, at the same
  slide.

**Variants:**

- [`Page`](../../display/deck/page.md): the slides one under the other, as wide as
  the page.
