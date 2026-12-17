package main

var HELP []string = []string{
	`
      Commands:
        <aircraft>A0     approach airport
        <aircraft>A<1-5> assign altitude
        <aircraft>M      maintain current altitude
        <aircraft>L<0-4> turn left
        <aircraft>R<0-4> turn right
        <aircraft>P      proceed on current heading
        <aircraft>H      hold at navaid
        <aircraft>K      toggle helicopter hover
        <aircraft><airport>
                         turn towards airport at navaid

        <aircraft>S      status of aircraft

        /                pause or resume
        Esc              confirm quit (Y / N)
        ,                advance time
        ?                show help
        Tab              show planes`,
	`
      Airplanes:
        Jet (Mark: J)
          A jet is a very common plane that usually
          flies over or starts/lands at an airport.
          It has enough fuel for 15 minutes and needs
          to exit at waypoint markers at level 5

        Propeller aircraft (Mark: P)
          A propeller aircraft is slower than a jet.
          It has time for 21 minutes of flight and flies
          similar routes as the jets.

        Helicopter (Mark: H)
          Assign altitude to take off. Helicopters
          turn instantly and can hover in place.
          Use K after the callsign to stop or resume
          forward movement. Hovering uses fuel.

        Blackbird (Mark: B)
          A very rare, fast and high flying plane.
          Usually you should not mess with it.`,
}
