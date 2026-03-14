# ATC Air traffic controller game

This is a fork of [ndecker/atc](https://github.com/ndecker/atc), which is itself based on [Fastie ATC](https://atc.fastie.com/).

## Installation

Download the latest binary from the GitHub Releases page.

### Instructions for MacOS and Linux

Download the binary for your platform, make it executable and run it:

(example)
```
curl -LO https://github.com/martinkaptein/atc/releases/latest/download/atc_macOS-64bit
chmod +x atc_macOS-64bit
./atc_macOS-64bit
```
 
Alternatively place it in your path to run it everywhere from the terminal:
```
cp atc_macOS-64bit /usr/local/bin/atc
```

*Substitute atc_macOS-64bit with your binary name according to your platform.*

Now you can run it by just typing `atc` in the terminal.

If any of the commands don't work, put a `sudo` before.
Keep in mind that the binary builds may be outdated, for latest features please compile.

## Building and compiling

Install Go 1.22+ for your platform from [the Go website](https://go.dev/dl/).

Clone this repo:

`git clone https://github.com/martinkaptein/atc.git`
`cd atc`

Run `go build ./...`.

A `atc` should appear in the working folder.

Make it executable and run it:

`chmod +x atc`
`./atc`

Alternatively place it in your $PATH.

## Windows

Download the Windows executable from the GitHub Releases page.

Windows build instructions:

```
go build ./...
go test ./...
```

Tested and working on cygwin.

## Manual

The original manual (pdf) for playing can be found under `/manual/ATC_Users_Guide.pdf` [here](/manual/ATC_Users_Guide.pdf).
It is from [here](https://atc.fastie.com/instructions/how-to-play-atc.php).
