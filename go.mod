module github.com/ricochet2200/glimmer

go 1.26.0

require (
	github.com/fsnotify/fsnotify v1.10.0
	github.com/go-text/typesetting v0.3.5
	github.com/hajimehoshi/ebiten/v2 v2.9.9
	github.com/ricochet2200/ariadne v0.1.0
	github.com/srwiley/rasterx v0.0.0-20220730225603-2ab79fcdd4ef
	github.com/yuin/goldmark v1.8.2
	go.yaml.in/yaml/v3 v3.0.5
	golang.org/x/image v0.47.0
	golang.org/x/mod v0.42.0
	golang.org/x/net v0.61.0
	golang.org/x/tools v0.52.0
)

// local checkout until ariadne v0.1.0 is tagged; delete this line then
replace github.com/ricochet2200/ariadne => ../ariadne

require (
	github.com/ebitengine/gomobile v0.0.0-20260820040257-d11f821a26a6 // indirect
	github.com/ebitengine/hideconsole v1.0.0 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	golang.org/x/sync v0.24.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)

// ahead-of-time shaders: hajimehoshi/ebiten PR 4135; delete this line once upstream releases them
replace github.com/hajimehoshi/ebiten/v2 => github.com/ricochet2200/ebiten/v2 v2.0.0-20261223125316-4224c42db4ac
