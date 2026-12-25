// Package llmchat answers an inputs.Chat from any OpenAI-compatible
// chat completions server: GET <base>/models and POST
// <base>/chat/completions with stream: true. It uses net/http only, so it
// builds for the browser as well, and package inputs never imports it.
//
// **invariant:** a Session is one conversation: Messages holds the whole
// history in order, and Respond appends to it rather than replacing it.
// **invariant:** Respond sinks accumulated Rows for the turn so far, never
// deltas — sinking the same chunk twice is a repaint, not a duplication.
// **invariant:** a failed (non-2xx) request removes the user message it
// appended, so a retry does not send it twice.
// **invariant:** no runtime reflection is used; request and response shapes
// are decoded with encoding/json only.
package llmchat
