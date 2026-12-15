# MonroeWorld's Arcade++

Shane Monroe's native arcade ports in one cabinet: one window, one menu, one
set of controls. Every game is a from-scratch Go rewrite, not emulation, with
its "+" extras (side-panel statistics, records, on-screen DIP switches) and a
switch back to the original.

| Raster | Vector |
| --- | --- |
| Time Pilot+ (Konami, 1982) | Star Trek (Sega, 1982) |
| Burger Time+ (Data East, 1982) | Star Wars (Atari, 1983) |
| Zoo Keeper+ (Taito, 1982) | Tac/Scan+ (Sega, 1982) |
| Mr. Do!+ (Universal, 1982) | Black Widow (Atari, 1982) |
| Lady Bug+ (Universal, 1981) | |
| Burnin' Rubber+ (Data East, 1982) | |
| Satan's Hollow+ (Bally Midway, 1981) | |
| Sinistar+ (Williams, 1982) | |
| Jackal+ (Konami, 1986) | |
| Gorf+ (Midway, 1981) | |
| Gyruss++ (Konami, 1983) | |
| Phoenix+ (Amstar / Centuri, 1980) | |
| Scramble+ (Konami, 1981) | |
| Pooyan+ (Konami, 1982) | |
| Kicker+ (Konami, 1985) | |

## ROMs

No manufacturer data is included. Put your own MAME ROM zips in a `roms`
folder next to the program: `timeplt.zip`, `btime.zip` and/or `btimem.zip`,
`zookeep.zip`, `mrdo.zip`, `ladybug.zip`, `brubber.zip`, `shollow.zip`, `sinistar.zip`, `jackal.zip`, `gorf.zip` (+ `votrsc01a.zip` for its speech), `gyruss.zip`, `phoenix.zip`, `scramble.zip`,
`pooyan.zip`, `kicker.zip` (or `shaolins.zip`), `startrek.zip`,
`starwars.zip`, `tacscan.zip`, `bwidow.zip`.
Press F5 in the menu to rescan.

## Screenshots and videos

Each game's preview comes from `media\<rom set>\` next to the program, e.g.
`media\timeplt\`:

- `snap.png` (or `.jpg`) - the still, shown straight away
- `snap.mpg` - an MPEG-1 video that replaces the still once the game has been
  selected for 3 seconds, looping, with its sound (MP2, 48 kHz stereo) if it
  has any

Make the video from any capture with ffmpeg:

    ffmpeg -i capture.mp4 -vf scale=768:480 -c:v mpeg1video -q:v 3 -c:a mp2 -ar 48000 -ac 2 -b:a 192k -f mpeg snap.mpg

(`-an` in place of the `-c:a ...` options makes a silent one.)

## Menu music

Every `.wav` (8/16/24/32-bit or float), `.ogg` and `.mp3` in a `music` folder
next to the program plays in the menu, one after another (shuffled after the
first round). A track that ends on a decaying tail - a loop rendered with its
reverb left on - loops at the last whole second before the tail, with the
tail mixed over the start of the next pass, so the join is seamless. The
music fades out while a preview video plays its sound, and stops while a game
runs. M (or the left bumper) turns it on and off, - and = set its volume.

## Sound effects

Changing games plays a short built-in 8-bit chirp. A `sounds\move.wav` next to
the program replaces it.

## Controls

Menu: up/down (or the mouse wheel) to choose, Enter or A to play, O or X to
play the original (no extras), F11 / Alt+Enter or Y for full screen, Esc or B
to quit, F5 rescan, Tab or Select for Options. In a game, hold Select and
press Start to get back to the menu. Full screen is remembered, and applies to every game: a
game's own full-screen switch changes it too.
In a game, Esc (or holding Select + Start) ends the game in progress and goes
back to its title screen; on the title screen it asks "Return to menu?"
(A / Enter yes, B / Esc no). The vector games keep Esc for their
settings menu, which offers END GAME (back to the title screen) and EXIT TO
ARCADE++. Each game's own controls are unchanged from its standalone release.

## Options

Tab or the pad's Select opens Options: full screen, menu music and its volume,
achievements on or off, reset achievements and reset high scores (one game
or all of them; press A twice). The RetroAchievements sign-in is there but grayed out: it goes
live once these ports have official sets on RetroAchievements.

## High scores

Every game keeps its high-score table between sessions. Zoo Keeper and Star
Wars save their battery-backed RAM, as the real boards did. The others save
the table MAME's hiscore.dat names for them, in
`%AppData%\monroeworld-arcadepp\hiscores` (Windows) or
`~/.config/monroeworld-arcadepp/hiscores` (Linux / SteamOS). The standalone
builds share the same files. Options > Reset high scores puts one game, or
all of them, back to the factory table.

## Achievements

Time Pilot+, Burger Time+, Zoo Keeper+, Mr. Do!+, Lady Bug+, Burnin' Rubber+, Satan's Hollow+, Sinistar+, Jackal+, Gorf+, Tac/Scan+, Gyruss++, Phoenix+,
Scramble+, Pooyan+, Kicker+, Star Wars and Black Widow have achievement sets, listed beside the preview in the
menu with what's earned and the points. Where RetroAchievements has a set for
the arcade game (Time Pilot, BurgerTime, Mr. Do!, Gyruss, Phoenix, Pooyan,
Star Wars), ours is that set: the same achievements, points and rules, built
from the set's code notes. Scramble, Kicker, Zoo Keeper, Lady Bug, Burnin' Rubber, Satan's Hollow, Sinistar, Jackal, Gorf, Tac/Scan and Black Widow
have sets of our own. Star Trek is next. A pop-up and chime mark each unlock.

Progress is one file, shared by Arcade++ and the standalone builds, in
`%AppData%\monroeworld-arcadepp\achievements.json` (Windows) or
`~/.config/monroeworld-arcadepp/achievements.json` (Linux / SteamOS).
Achievements are earned only with the factory DIP switch settings (cabinet
type and demo sounds don't matter); with anything else changed, the game
says so at the bottom of the screen.

## Building

Each game lives in its own repository and is imported here as a Go module
(`<repo>/cabinet`). Windows: `GOOS=windows CGO_ENABLED=0 go build ./cmd/arcadepp`.
Linux needs `libgl1-mesa-dev xorg-dev libasound2-dev`.
