package journey

import (
	"strings"
	"testing"

	"slowcoach/internal/clock"
	"slowcoach/internal/service"
)

const overnight = `# name: Overnight Line
# interchange: 10

station aaa 15 Ayton Central
station bbb 20 Beeford
station ccc 15 Ceeholme
station ddd 15 Deeworth

service EVE daily Evening Train
call EVE aaa - 18:30
call EVE bbb 21:45 -

service WKD mon-fri Weekday Morning
call WKD bbb - 08:20
call WKD ccc 11:05 -

service WKE sat,sun Weekend Morning
call WKE bbb - 08:40
call WKE ccc 11:25 -

service MWF mon,wed,fri Alternate Morning
call MWF bbb - 09:15
call MWF ccc 12:00 -

service ON daily Onward Train
call ON ccc - 13:00
call ON ddd 15:30 -
`

// TestATrainIsJudgedOnTheDayItIsCaughtNotTheDayTheJourneyBegan covers the note beside
// the column on the second morning. A journey that runs past midnight catches its later
// trains on later days: leave Ayton on the Friday evening, sleep in Beeford, and the
// train out of Beeford the next morning is caught on a Saturday.
//
// Judged against the Friday, a Saturdays-and-Sundays train is refused for a journey it
// runs perfectly well on, and a Mondays-to-Fridays train is passed for a journey it does
// not run on at all. Both readings are wrong and neither is obviously wrong, because
// the itinerary is printed with the days marked and the answer beside it is not: the
// report says the 08:40 is caught on the Saturday and then complains that it does not
// run on the Friday.
func TestATrainIsJudgedOnTheDayItIsCaughtNotTheDayTheJourneyBegan(t *testing.T) {
	s := paper(t)
	eve, wkd, wke, mwf, onward :=
		s.Of("EVE"), s.Of("WKD"), s.Of("WKE"), s.Of("MWF"), s.Of("ON")

	// Friday evening to Beeford, and the weekend train out of it on the Saturday
	// morning. Both trains run on the day they are caught, so this is a journey.
	j := New("aaa", "ccc", clock.Friday, clock.Minutes(18*60), []Leg{
		{Service: eve, From: "aaa", To: "bbb", Board: mark(0, 18, 30), Alight: mark(0, 21, 45)},
		{Service: wke, From: "bbb", To: "ccc", Board: mark(1, 8, 40), Alight: mark(1, 11, 25)},
	})
	if ok, why := j.Check(s.Stations); !ok {
		t.Fatalf("the weekend train caught on the Saturday was refused: %s", why)
	}
	if got := j.At(1).Board.String(); got != "08:40+1" {
		t.Fatalf("the second train is caught at %s", got)
	}
	if got := j.Day.Plus(j.At(1).Board.Day); got != clock.Saturday {
		t.Fatalf("the second train is caught on a %s", got)
	}

	// The weekday train out of Beeford on the same Saturday morning is not a journey,
	// though it runs on the Friday the traveller set out on.
	j = New("aaa", "ccc", clock.Friday, clock.Minutes(18*60), []Leg{
		{Service: eve, From: "aaa", To: "bbb", Board: mark(0, 18, 30), Alight: mark(0, 21, 45)},
		{Service: wkd, From: "bbb", To: "ccc", Board: mark(1, 8, 20), Alight: mark(1, 11, 5)},
	})
	ok, why := j.Check(s.Stations)
	if ok {
		t.Fatalf("a Mondays to Fridays train caught on a Saturday was accepted")
	}
	for _, want := range []string{"leg 2", "08:20+1", "WKD", "caught on a Saturday"} {
		if !strings.Contains(why, want) {
			t.Fatalf("%q, want it to mention %q", why, want)
		}
	}
	if strings.Contains(why, "caught on a Friday") {
		t.Fatalf("%q, want it to blame the day the train is caught on", why)
	}

	// The same two trains a day earlier are the other way round: the Thursday evening
	// and the Friday morning are both weekdays, so the weekday train is a journey and
	// the weekend one is not.
	j = New("aaa", "ccc", clock.Thursday, clock.Minutes(18*60), []Leg{
		{Service: eve, From: "aaa", To: "bbb", Board: mark(0, 18, 30), Alight: mark(0, 21, 45)},
		{Service: wkd, From: "bbb", To: "ccc", Board: mark(1, 8, 20), Alight: mark(1, 11, 5)},
	})
	if ok, why := j.Check(s.Stations); !ok {
		t.Fatalf("a Mondays to Fridays train caught on a Friday was refused: %s", why)
	}
	j = New("aaa", "ccc", clock.Thursday, clock.Minutes(18*60), []Leg{
		{Service: eve, From: "aaa", To: "bbb", Board: mark(0, 18, 30), Alight: mark(0, 21, 45)},
		{Service: wke, From: "bbb", To: "ccc", Board: mark(1, 8, 40), Alight: mark(1, 11, 25)},
	})
	if ok, _ := j.Check(s.Stations); ok {
		t.Fatalf("a weekend train caught on a Friday was accepted")
	}

	// Every day of the week, both ways round: a leg boarded on the day after is judged
	// on the day after, and a leg boarded on the day itself is judged on the day itself.
	for _, day := range clock.Weekdays() {
		next := day.Plus(1)
		for _, c := range []struct {
			name string
			held *service.Service
		}{
			{"the weekday train", wkd},
			{"the weekend train", wke},
			{"the Mondays, Wednesdays and Fridays train", mwf},
		} {
			at := mark(1, 9, 15)
			if c.held == wkd {
				at = mark(1, 8, 20)
			}
			if c.held == wke {
				at = mark(1, 8, 40)
			}
			legs := []Leg{
				{Service: eve, From: "aaa", To: "bbb", Board: mark(0, 18, 30), Alight: mark(0, 21, 45)},
				{Service: c.held, From: "bbb", To: "ccc", Board: at,
					Alight: mark(1, c.held.Call(1).Arrive.At.Hour(), c.held.Call(1).Arrive.At.Minute())},
			}
			j := New("aaa", "ccc", day, clock.Minutes(18*60), legs)
			ok, why := j.Check(s.Stations)
			if want := c.held.Days.Runs(next); ok != want {
				t.Errorf("leaving on a %s, %s caught on the %s came out usable=%v, want %v (%s)",
					day, c.name, next, ok, want, why)
			}
		}
	}

	// A leg on the third day is judged two days on, not one and not none.
	third := New("aaa", "ddd", clock.Thursday, clock.Minutes(18*60), []Leg{
		{Service: eve, From: "aaa", To: "bbb", Board: mark(0, 18, 30), Alight: mark(0, 21, 45)},
		{Service: wke, From: "bbb", To: "ccc", Board: mark(2, 8, 40), Alight: mark(2, 11, 25)},
		{Service: onward, From: "ccc", To: "ddd", Board: mark(2, 13, 0), Alight: mark(2, 15, 30)},
	})
	if ok, why := third.Check(s.Stations); !ok {
		t.Fatalf("a weekend train caught two days after a Thursday was refused: %s", why)
	}
	if got := third.Day.Plus(third.At(1).Board.Day); got != clock.Saturday {
		t.Fatalf("two days after a Thursday is a %s", got)
	}
	// And the same journey a day later runs into the Sunday, which the weekend train
	// also serves, while the weekday train would not.
	third = New("aaa", "ddd", clock.Friday, clock.Minutes(18*60), []Leg{
		{Service: eve, From: "aaa", To: "bbb", Board: mark(0, 18, 30), Alight: mark(0, 21, 45)},
		{Service: wke, From: "bbb", To: "ccc", Board: mark(2, 8, 40), Alight: mark(2, 11, 25)},
		{Service: onward, From: "ccc", To: "ddd", Board: mark(2, 13, 0), Alight: mark(2, 15, 30)},
	})
	if ok, why := third.Check(s.Stations); !ok {
		t.Fatalf("a weekend train caught on a Sunday was refused: %s", why)
	}
	third = New("aaa", "ddd", clock.Friday, clock.Minutes(18*60), []Leg{
		{Service: eve, From: "aaa", To: "bbb", Board: mark(0, 18, 30), Alight: mark(0, 21, 45)},
		{Service: wkd, From: "bbb", To: "ccc", Board: mark(2, 8, 20), Alight: mark(2, 11, 5)},
		{Service: onward, From: "ccc", To: "ddd", Board: mark(2, 13, 0), Alight: mark(2, 15, 30)},
	})
	if ok, _ := third.Check(s.Stations); ok {
		t.Fatalf("a Mondays to Fridays train caught on a Sunday was accepted")
	}

	// A journey whose every leg falls on the day it started is unaffected by any of
	// this, which is why the reading is easy to get wrong and hard to notice.
	same := New("ccc", "ddd", clock.Sunday, clock.Minutes(12*60), []Leg{
		{Service: onward, From: "ccc", To: "ddd", Board: mark(0, 13, 0), Alight: mark(0, 15, 30)},
	})
	if ok, why := same.Check(s.Stations); !ok {
		t.Fatalf("a journey inside one day was refused: %s", why)
	}
}

func paper(t *testing.T) *service.Sheet {
	t.Helper()
	held, err := service.ParseString("overnight.dat", overnight)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return held
}

func mark(day, hour, minute int) clock.Stamp {
	return clock.NewStamp(day, clock.Minutes(hour*60+minute))
}
