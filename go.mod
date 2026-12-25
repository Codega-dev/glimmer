module github.com/ricochet2200/glimmer

go 1.26.0

toolchain go1.26.2

require (
	github.com/fsnotify/fsnotify v1.10.0
	github.com/go-text/typesetting v0.3.0
	github.com/hajimehoshi/ebiten/v2 v2.9.9
	github.com/ricochet2200/ariadne v0.1.0
	github.com/srwiley/rasterx v0.0.0-20220730225603-2ab79fcdd4ef
	github.com/yuin/goldmark v1.8.2
	go.yaml.in/yaml/v3 v3.0.5
	golang.org/x/image v0.31.0
	golang.org/x/mod v0.28.0
	golang.org/x/tools v0.37.0
)

// local checkout until ariadne v0.1.0 is tagged; delete this line then
replace github.com/ricochet2200/ariadne => ../ariadne

require (
	github.com/ebitengine/gomobile v0.0.0-20250923094054-ea854a63cce1 // indirect
	github.com/ebitengine/hideconsole v1.0.0 // indirect
	github.com/ebitengine/purego v0.9.0 // indirect
	github.com/jezek/xgb v1.1.1 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	golang.org/x/sync v0.17.0 // indirect
	golang.org/x/sys v0.36.0 // indirect
	golang.org/x/text v0.29.0 // indirect
)

replace github.com/hajimehoshi/ebiten/v2 => github.com/ricochet2200/ebiten/v2 v2.0.0-20260710120053-5d4f53d7c199
