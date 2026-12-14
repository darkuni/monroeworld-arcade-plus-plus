module github.com/darkuni/monroeworld-arcade-plus-plus

go 1.24

// golang.org isn't reachable from every build machine; GitHub mirrors work everywhere.
replace golang.org/x/sys => github.com/golang/sys v0.25.0

replace golang.org/x/sync => github.com/golang/sync v0.8.0

replace golang.org/x/image => github.com/golang/image v0.20.0

replace golang.org/x/text => github.com/golang/text v0.18.0

require github.com/hajimehoshi/ebiten/v2 v2.8.8

require (
	github.com/darkuni/blackwidow-arcade-recomp v0.0.0-20261214200637-59a6f15c3dbe
	github.com/darkuni/burgertime-arcade-landscape-recomp v1.4.1-0.20261211004416-00eab5fec209
	github.com/darkuni/burnin-rubber-arcade-recomp v0.0.0-20261214204537-cc4f7dea1200
	github.com/darkuni/gryruss-plus-plus-port v1.2.1-0.20261211004420-1a7a43cbf0e0
	github.com/darkuni/jackal-arcade-recomp v0.0.0-20261214215256-1a02197ebbb9
	github.com/darkuni/kicker-arcade-recomp v1.0.1-0.20261211004426-106a399119a5
	github.com/darkuni/ladybug-arcade-recomp v0.0.0-20261214191413-8ed1ba15cee9
	github.com/darkuni/mrdo-arcade v1.0.3-0.20261211004418-d399e373f783
	github.com/darkuni/phoenix-arcade-recomp v1.0.1-0.20261211004411-4f701ddd606a
	github.com/darkuni/pooyan-arcade-recomp v1.0.1-0.20261211004422-19c44f850bbc
	github.com/darkuni/satans-hollow-arcade-recomp v0.0.0-20261214205957-4821b6acbb6e
	github.com/darkuni/scramble-arcade-recomp v1.0.1-0.20261211004424-2cd5d8b18424
	github.com/darkuni/sinistar-arcade-recomp v0.0.0-20261214214932-82df21c49caf
	github.com/darkuni/star-trek-arcade-recomp v1.1.1-0.20261211004429-92af9d92527e
	github.com/darkuni/starwars-arcade-recomp v1.2.1-0.20261211004431-eb19d5d14aa9
	github.com/darkuni/tacscan-arcade-recomp v0.0.0-20261214185623-a3d2b3f84c04
	github.com/darkuni/zookeeper-arcade-landscape v1.0.1-0.20261210014925-9c19e0546360
	github.com/gen2brain/mpeg v0.3.2-0.20240412154320-a2ac4fc8a46f
)

require (
	github.com/hajimehoshi/go-mp3 v0.3.4 // indirect
	github.com/jfreymuth/oggvorbis v1.0.5 // indirect
	github.com/jfreymuth/vorbis v1.0.2 // indirect
)

require (
	github.com/darkuni/time-pilot-arcade-landscape-recomp v1.2.1-0.20261211004413-3d6fe9035ef6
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
