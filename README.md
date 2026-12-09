# MonroeWorld's Arcade++

Shane Monroe's native arcade ports in one cabinet: one window, one menu, one
set of controls. Every game is a from-scratch Go rewrite, not emulation, with
its "+" extras (side-panel statistics, records, on-screen DIP switches) and a
switch back to the original.

| Raster | Vector |
| --- | --- |
| Time Pilot+ (Konami, 1982) | Star Trek (Sega, 1982) |
| Burger Time+ (Data East, 1982) | Star Wars (Atari, 1983) |
| Zoo Keeper+ (Taito, 1982) | |
| Mr. Do!+ (Universal, 1982) | |
| Gyruss++ (Konami, 1983) | |

## ROMs

No manufacturer data is included. Put your own MAME ROM zips in a `roms`
folder next to the program: `timeplt.zip`, `btime.zip` (and `btimem.zip`),
`zookeep.zip`, `mrdo.zip`, `gyruss.zip`, `startrek.zip`, `starwars.zip`.
Press F5 in the menu to rescan.

## Controls

Menu: up/down to choose, Enter or A to play, Esc to quit, F11 full screen.
In a game, Esc (or holding Select + Start) goes back to the menu; each game's
own controls are unchanged from its standalone release.

## Building

Each game lives in its own repository and is imported here as a Go module
(`<repo>/cabinet`). Windows: `GOOS=windows CGO_ENABLED=0 go build ./cmd/arcadepp`.
Linux needs `libgl1-mesa-dev xorg-dev libasound2-dev`.
