module github.com/darkuni/monroeworld-arcade-plus-plus

go 1.24

// golang.org isn't reachable from every build machine; GitHub mirrors work everywhere.
replace golang.org/x/sys => github.com/golang/sys v0.25.0

replace golang.org/x/sync => github.com/golang/sync v0.8.0

replace golang.org/x/image => github.com/golang/image v0.20.0

replace golang.org/x/text => github.com/golang/text v0.18.0

require github.com/hajimehoshi/ebiten/v2 v2.8.8

require (
	github.com/darkuni/burgertime-arcade-landscape-recomp v1.4.1-0.20261209025800-fe780becbfa1
	github.com/darkuni/mrdo-arcade v1.0.3-0.20261209025934-d3e82054f988
	github.com/darkuni/zookeeper-arcade-landscape v1.0.1-0.20261209025851-0a3e758a3b4c
	github.com/gen2brain/mpeg v0.3.2-0.20240412154320-a2ac4fc8a46f
)

require (
	github.com/darkuni/time-pilot-arcade-landscape-recomp v1.2.1-0.20261209020244-24ddb68bf847
	github.com/ebitengine/gomobile v0.0.0-20240911145611-4856209ac325 // indirect
	github.com/ebitengine/hideconsole v1.0.0 // indirect
	github.com/ebitengine/oto/v3 v3.3.3 // indirect
	github.com/ebitengine/purego v0.8.0 // indirect
	github.com/go-text/typesetting v0.2.0 // indirect
	github.com/jezek/xgb v1.1.1 // indirect
	golang.org/x/image v0.20.0 // indirect
	golang.org/x/sync v0.8.0 // indirect
	golang.org/x/sys v0.25.0 // indirect
	golang.org/x/text v0.18.0 // indirect
)
