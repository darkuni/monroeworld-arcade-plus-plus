module github.com/darkuni/monroeworld-arcade-plus-plus

go 1.24

// golang.org isn't reachable from every build machine; GitHub mirrors work everywhere.
replace golang.org/x/sys => github.com/golang/sys v0.25.0

replace golang.org/x/sync => github.com/golang/sync v0.8.0

replace golang.org/x/image => github.com/golang/image v0.20.0

replace golang.org/x/text => github.com/golang/text v0.18.0

require github.com/hajimehoshi/ebiten/v2 v2.8.8

require (
	github.com/darkuni/burgertime-arcade-landscape-recomp v1.4.1-0.20261209222205-f736d8588e20
	github.com/darkuni/gryruss-plus-plus-port v1.2.1-0.20261209222205-ae5c3d3b9e7e
	github.com/darkuni/kicker-arcade-recomp v1.0.1-0.20261209222204-904e86797316
	github.com/darkuni/mrdo-arcade v1.0.3-0.20261209222204-d36c00a18518
	github.com/darkuni/phoenix-arcade-recomp v1.0.1-0.20261209222204-ca91ecb33663
	github.com/darkuni/pooyan-arcade-recomp v1.0.1-0.20261209222204-cdf29a5b3a02
	github.com/darkuni/scramble-arcade-recomp v1.0.1-0.20261209222204-bbcbfddb5618
	github.com/darkuni/star-trek-arcade-recomp v1.1.1-0.20261209034753-8852d1ba39b9
	github.com/darkuni/starwars-arcade-recomp v1.2.1-0.20261209222204-776ce6ac816e
	github.com/darkuni/zookeeper-arcade-landscape v1.0.1-0.20261209233618-9f8432a873a5
	github.com/gen2brain/mpeg v0.3.2-0.20240412154320-a2ac4fc8a46f
)

require (
	github.com/hajimehoshi/go-mp3 v0.3.4 // indirect
	github.com/jfreymuth/oggvorbis v1.0.5 // indirect
	github.com/jfreymuth/vorbis v1.0.2 // indirect
)

require (
	github.com/darkuni/time-pilot-arcade-landscape-recomp v1.2.1-0.20261209222204-e65f95485157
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
