# ATC — Air Traffic Control

A real-time air traffic control game for the terminal. Guide aircraft to their
assigned exits and airports before the clock runs out. Keep them separated,
watch their fuel and steer clear of restricted airspace.

This is a fork of [ndecker/atc](https://github.com/ndecker/atc), based on
[Will Fastie's ATC](https://atc.fastie.com/).

## Play

Download a binary from [GitHub Releases](https://github.com/martinkaptein/atc/releases).
Choose `arm64` for Apple Silicon or `amd64` for an Intel Mac. Older releases
use different filenames and may lack the controls described here.
[Build from source](#build-from-source) for the latest changes.

On macOS or Linux, rename the download to `atc`, open a terminal in the
download directory and run the following commands.

```sh
chmod +x atc
./atc
```

On Windows, rename the download to `atc.exe` and run `.\atc.exe` in PowerShell.

Choose **Start Game** with the arrow keys and Enter. For your first game,
try **ATC Standard** on **Beginner**. Each tick lasts 15 seconds. Press
`,` to skip ahead while waiting for traffic.

## Controls

| Key | Action |
| --- | --- |
| `/` | Pause or resume. The clock, aircraft, fuel and queued commands all stop. |
| `Esc` | Ask to quit the current game. Press `Y` to quit or `N` or `Esc` to cancel. |
| `?` | Show help. Use the arrow keys or Space to change pages. |
| `Tab` | Show flight plans. |
| `,` | Advance one tick. |
| Space, Enter or Backspace | Clear the command line. |
| `R` after game over | Replay the same flight schedule. |

Help and flight plans leave the clock running unless you pause first.
Press `Esc` to close either panel. The quit prompt freezes play and preserves
any command in progress. Cancelling returns you to the previous state.
After game over, `Esc` leaves immediately. `Ctrl+C` interrupts the program
without confirmation.

### Your first commands

Type the aircraft's letter followed by a command. Commands take effect as
soon as you finish typing them. For example, if aircraft A is waiting at
an airport, type `AA3` to clear it for takeoff and climb to altitude 3.

| Example | Meaning |
| --- | --- |
| `AS` | Check A's status. |
| `AL2` or `AR2` | Turn left or right by two 45° steps. |
| `AP` | Continue on the current heading. |
| `AA1` through `AA5` | Assign an altitude. |
| `AM` | Maintain the current altitude. |
| `AH` | Hold at the next navigation aid (`*`). |
| `A=` or `A%` | Turn onto the airport heading at the next navigation aid. |
| `AA0` | Begin the approach. |
| `AK` | Toggle helicopter hover. Helicopters fly forward on takeoff and use fuel while hovering. |
| `.AR2` | Delay the turn by one tick when delays are enabled. Each extra dot adds a tick. |

The [original ATC manual](manual/ATC_Users_Guide.pdf) covers the classic
game and strategy. Use the in-game help for this version's controls.

## Build from source

Install [Go](https://go.dev/dl/) 1.26 or newer and Git.

```sh
git clone https://github.com/martinkaptein/atc.git
cd atc
go test ./...
go build .
```

Run `./atc` to open the menu. To start directly on the standard board with
the original rules, use `./atc MINUTES [PLANES]`. The minimum duration is
16 minutes and the default is 26 aircraft. For example, `./atc 30 12`
starts a 30-minute game with 12 aircraft.

## Releases

[GitHub Actions](.github/workflows/ci.yml) checks dependencies, runs
`go vet` and the race-enabled tests, and builds the game on pushes and pull
requests using the current and previous stable Go releases.

To prepare a release, push a new version tag such as `v1.1.0` on the intended
commit. Once the checks pass, Actions creates a **draft** with macOS, Linux
and Windows binaries for amd64 and arm64, an Android arm64 terminal binary,
and `SHA256SUMS`. Review the notes and test the downloads before publishing
the draft on GitHub. Ordinary branch pushes never create a release.
