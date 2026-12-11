// Package themes provides ready-made theme.Theme values built from a token
// recipe. Both themes share the same token-to-style helpers so the
// relationship between Tokens and per-widget styles is visible in code.
//
// **invariant:** every theme derives all per-widget styles from its Tokens
// through the shared recipe, so Light and Dark differ only in their tokens.
package themes
