package main

import (
	"fmt"
	"math"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	termbox "github.com/nsf/termbox-go"
)

var events = make(chan termbox.Event)

func DrawGame(game *GameState, paused bool) {
	termbox.Clear(termbox.ColorDefault, termbox.ColorDefault)
	termw, termh := termbox.Size()

	width := game.board.width*2 + 2 + 10
	left := (termw - width) / 2

	height := game.board.height + 2
	top := (termh - height) / 2
	bottom := top + height

	for x := 0; x < game.board.width; x += 1 {
		for y := 0; y < game.board.height; y += 1 {
			printC(left+2*x, top+y, termbox.ColorBlue, "· ")
		}
	}

	for _, ep := range game.board.entrypoints {
		print(left+ep.Position.x*2, top+ep.Position.y, string(ep.sign))
	}

	for _, navaid := range game.board.navaids {
		print(left+navaid.x*2, top+navaid.y, "*")
	}

	for _, nf := range game.board.nofly {
		printC(left+nf.x*2, top+nf.y, termbox.ColorBlue, "XX")
	}

	col := left + game.board.width*2 + 2
	row := top

	printPlane := func(plane *Plane, color termbox.Attribute) {
		if plane != nil && plane.IsFlying() {
			printC(left+plane.Position.x*2, top+plane.Position.y,
				color, plane.Marker())
		}
	}

	for _, p := range game.planes {
		if row >= bottom {
			row = top
			col += 10
		}

		if p.IsVisible() {
			print(col, row, p.Flightplan(), " *")
			row += 1
		} else if p.IsActive() {
			print(col, row, p.Flightplan())
			row += 1
		}

		printPlane(p, termbox.ColorDefault)
	}

	// always show last commanded plane on top
	printPlane(game.ci.last_commanded_plane, termbox.ColorDefault)

	x := left
	y := top + game.board.height + 1

	x = print(x, y, game.clock.String(), "  ")
	if game.end_reason != nil {
		x0 := print(x, y+0, "-- ", game.end_reason.message, " --")

		for _, p := range game.end_reason.planes {
			printPlane(p, termbox.ColorRed)
			x0 = print(x0, y, " ", p.Marker())
		}
		print(x, y+1, "(Press Esc to quit / R to restart same game)")
	} else if paused {
		printC(x, y, termbox.AttrReverse, " PAUSED ", "  / Resume  ? Help  Tab Planes  Esc Quit ")
	} else if game.ci.buf == "" && game.ci.last == "" {
		print(x, y, "/ Pause  ? Help  Tab Planes  Esc Quit")
	} else {
		print(x, y, game.ci.StatusLine())
	}
}

func RunGame(rules *GameRules, board *Board, diff *Difficulty, seed int64) error {
	for {
		game, err := NewGame(rules, board, diff, seed)
		if err != nil {
			return err
		}
		restart, err := playGame(game, events, drawScreen)
		if err != nil || !restart {
			return err
		}
	}
}

func drawScreen(game *GameState, ui *gameControls) error {
	DrawGame(game, ui.paused)
	switch {
	case ui.confirming:
		DrawWindow("Quit this game?", "", []string{
			"Your progress will be lost.",
			"",
			"Y  Quit     N / Esc  Cancel",
		}, nil)
	case ui.help:
		DrawHelp(ui.page)
	case ui.planes:
		ui.planes = DrawPlanes(game)
	}
	return termbox.Flush()
}

func playGame(game *GameState, input <-chan termbox.Event, draw func(*GameState, *gameControls) error) (restart bool, err error) {
	ui := gameControls{nextTick: time.Now().Add(tickInterval)}
	timer := time.NewTimer(tickInterval)
	defer timer.Stop()
	for {
		if err := draw(game, &ui); err != nil {
			return false, err
		}

		if ui.frozen() || game.end_reason != nil {
			timer.Stop()
		} else {
			timer.Reset(time.Until(ui.nextTick))
		}
		select {
		case <-timer.C:
			game.Tick()
			ui.nextTick = time.Now().Add(tickInterval)
		case ev := <-input:
			if ev.Type != termbox.EventKey {
				continue // redraw on resize
			}
			switch ui.key(game, ev, time.Now()) {
			case leaveGame:
				return false, nil
			case restartGame:
				return true, nil
			}
		}
	}
}

func MainMenu() {
	rules := &DEFAULT_RULES
	board := DEFAULT_BOARD
	diff := DIFFICULTIES[0]

	active := 0
	for {
		menu := []string{
			"Start Game",
			"",
			Pad(30, "Board", "["+board.name+"]"),
			Pad(30, "Rules", "["+rules.name+"]"),
			Pad(30, "Difficulty", "["+diff.name+"]"),
			"",
			"Options",
			"",
			"Quit",
		}

		res := RunMenu("ATC - Air Traffic Control", menu, active)
		switch res {
		case MENU_ESCAPE, 8:
			return
		case 0:
			seed := RandSeed()
			if err := RunGame(rules, board, diff, seed); err != nil {
				RunMenu(err.Error(), []string{"Back to menu"}, 0)
			}
		case 2:
			board = BoardMenu(board)
		case 3:
			rules = RulesMenu(rules)
		case 4:
			diff = DifficultyMenu(diff)
		case 6:
			rules = OptionsMenu(rules)
		}
		active = res
	}
}

func BoardMenu(board *Board) *Board {
	menu := make([]string, len(BOARDS))
	active := 0
	for nr, b := range BOARDS {
		menu[nr] = b.name
		if b == board {
			active = nr
		}
	}

	for {
		res := RunMenu("Choose Board", menu, active)
		switch {
		case res == MENU_ESCAPE:
			return board
		case res >= 0:
			return BOARDS[res]
		}
	}
}

func RulesMenu(rules *GameRules) *GameRules {
	menu := make([]string, len(RULES))
	active := 0
	for nr, r := range RULES {
		menu[nr] = r.name
		if r == rules {
			active = nr
		}
	}

	for {
		res := RunMenu("Select Rules", menu, active)
		switch {
		case res == MENU_ESCAPE:
			return rules
		case res >= 0:
			return RULES[res]
		}
	}
}

func DifficultyMenu(diff *Difficulty) *Difficulty {
	menu := make([]string, len(DIFFICULTIES))
	active := 0
	for nr, d := range DIFFICULTIES {
		menu[nr] = d.name
		if d == diff {
			active = nr
		}
	}

	for {
		res := RunMenu("Select difficulty", menu, active)
		switch {
		case res == MENU_ESCAPE:
			return diff
		case res >= 0:
			return DIFFICULTIES[res]
		}
	}
}

func OptionsMenu(rules *GameRules) *GameRules {
	WIDTH := 25
	active := 0

	mark := func(x bool) string {
		if x {
			return "[X]"
		} else {
			return "[ ]"
		}
	}

	r := *rules

	for {
		menu := []string{
			"Main Menu",
			"",
			Pad(WIDTH, "Jet", mark(r.have_jet)),
			Pad(WIDTH, "Prop", mark(r.have_prop)),
			Pad(WIDTH, "Helicopter", mark(r.have_heli)),
			Pad(WIDTH, "Blackbird", mark(r.have_blackbird)),
			"",
			Pad(WIDTH, "Show pending planes", mark(r.show_pending_planes)),
			Pad(WIDTH, ". delays commands", mark(r.delayed_commands)),
			Pad(WIDTH, ", skips to next tick", mark(r.skip_to_next_tick)),
		}
		res := RunMenu("Choose options", menu, active)
		switch res {
		case MENU_ESCAPE, 0:
			if r == *rules {
				return rules
			} else {
				r.name = "Custom"
				return &r
			}
		case 2:
			r.have_jet = !r.have_jet
		case 3:
			r.have_prop = !r.have_prop
		case 4:
			r.have_heli = !r.have_heli
		case 5:
			r.have_blackbird = !r.have_blackbird
		case 7:
			r.show_pending_planes = !r.show_pending_planes
		case 8:
			r.delayed_commands = !r.delayed_commands
		case 9:
			r.skip_to_next_tick = !r.skip_to_next_tick
		}
		active = res
	}
}

func parseArgs(args []string) (*Difficulty, error) {
	if len(args) == 0 {
		return nil, nil // interactive menu
	}
	usage := fmt.Errorf("usage: atc [minutes [planes]]")
	if len(args) > 2 {
		return nil, usage
	}
	minutes, err := strconv.Atoi(args[0])
	if err != nil || minutes > math.MaxInt/TICKS_PER_MINUTE {
		return nil, usage
	}
	duration := Ticks(Max(minutes, 16)) * Minutes
	count := 26
	if len(args) == 2 {
		count, err = strconv.Atoi(args[1])
		// At most 26 callsigns can be active in any one tick.
		if err != nil || count <= 0 || (count-1)/26 >= int(duration) {
			return nil, fmt.Errorf("invalid aircraft count for this game duration")
		}
	}
	return &Difficulty{duration: duration, num_planes: count}, nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	diff, err := parseArgs(os.Args[1:])
	if err != nil {
		return err
	}
	if err := termbox.Init(); err != nil {
		return fmt.Errorf("cannot open interactive terminal: %w", err)
	}
	defer termbox.Close()
	termbox.HideCursor()

	sigterm := make(chan os.Signal, 1)
	signal.Notify(sigterm, syscall.SIGTERM)
	go func() {
		<-sigterm
		termbox.Close()
		os.Exit(1)
	}()

	go func() {
		for {
			ev := termbox.PollEvent()
			if ev.Ch == 0 && ev.Key == termbox.KeyCtrlC {
				// always terminate on Ctrl+C
				termbox.Close()
				os.Exit(1)
			}
			if ev.Type == termbox.EventError {
				termbox.Close()
				fmt.Println(ev)
				os.Exit(1)
			}
			events <- ev
		}
	}()

	if diff != nil {
		return RunGame(&ATC_ORIGINAL_RULES, DEFAULT_BOARD, diff, RandSeed())
	}
	MainMenu()
	return nil
}
