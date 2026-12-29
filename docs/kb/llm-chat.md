# LLM chat

The `llmchat` package answers an `inputs.Chat` from any OpenAI-compatible
server. `inputs.Chat` hands each message to an `inputs.ChatService` and
never touches the network; `llmchat` supplies one service implementation
in its own package, which `inputs` never imports. The package uses
`net/http` only, so it builds for the browser as well (subject to the
cross-site note below).

## What it speaks

- `GET <base>/models` — the model list, filled into the composer's picker.
- `POST <base>/chat/completions` with `stream: true` — streamed chat
  completions, with tools and reasoning.

`Client` is built with `NewClient(baseURL)` (the address before
`/chat/completions`, for example `http://127.0.0.1:8089/v1`; a trailing
slash is ignored). `SetBearer` sends `Authorization: Bearer <token>` (an
empty token sends no header) and `SetHTTPClient` swaps the HTTP client.

## Model list shapes

`Client.Models` returns `[]inputs.ChatModel`, in the server's order.
`ID` is `id`, `Label` is `name` when present, `Group` is `owned_by`.
Reasoning efforts come from one of two shapes:

- Basalt: `reasoning.supported_efforts` (ordered lowest first by the fixed
  order none, minimal, low, medium, high, xhigh, max, with any other value
  kept after those in the order received) and `reasoning.default_effort`
  for `DefaultEffort`.
- OpenCode Go: `capabilities.reasoning.effort`, ordered the same way.

## Session

A `Session` is one conversation implementing `inputs.ChatService`:

- `NewSession(c *Client)`, then `SetSystem`, `SetTools`, `SetApprover`,
  `SetAttachmentEncoder`, `SetMaxSteps` (default `DefaultMaxSteps`, 12;
  0 means the default), `SetDefaultModel`, `SetHeader` (an empty value
  removes a header).
- `Messages` / `SetMessages` / `Reset` hold the history.
- `Respond` appends the user message (image attachments become `image_url`
  parts — encoded by the `AttachmentEncoder` when set, `data:` URIs
  otherwise), sends the whole list with `model` from the request context
  (else the default model), `reasoning_effort` when set, the tools, and
  `stream: true`, then sinks accumulated `ChatChunk.Rows`: one thinking row
  for reasoning, one assistant row per reply, one tool row per call with
  `Meta["status"]` of running / done / error / declined. Tool calls run in
  order, asking the approver first when `NeedsApproval` (a refusal yields
  `The person declined this tool call.`). At the step limit a system row
  reports it and `Respond` returns nil. Cancellation keeps a partial
  assistant text; a non-2xx response removes the appended user message. A
  `data:` payload carrying a top-level `error` (an object with `message` /
  `code`, or a plain string) ends the round with that error — its `message`,
  else its `code`, else "the server reported an error" — text and thinking
  already sunk stay in the rows, and the failed partial reply is not saved,
  as with a non-2xx response.
- The last round before the step limit is sent with `tool_choice: "none"`, so
  a message ends in an answer from what was read; a model that calls a tool all
  the same gets no result, and the system row says that the limit was reached.
- `SetMaxToolCalls` bounds the tools of one message, and `SetMaxToolResult` the
  characters of a result that the model gets. The model is told of both; the
  row keeps the whole result.

## Tools

`ToolSource` provides tools and runs them. `Combine` merges sources
(first source wins a name clash), `Only` filters by exact name or `*`
prefix. `NewActionSource` exposes a registry's available actions as
approval-required tools, running them through a UI-goroutine dispatch.

## Demo

`cmd/llmchat-demo` opens one window holding a Chat, fills the picker from
`Client.Models`, and binds a `Session` with the Chat as approver:

```
go run ./cmd/llmchat-demo -url http://127.0.0.1:8089/v1 -key <token> -model <id>
```

## Browser note

A page in a browser can only call a server that answers cross-site
requests: the server must send CORS headers permitting the page's origin.
A server without them is unreachable from the page even though the
package itself builds for wasm.
