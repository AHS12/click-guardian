package smooth

import (
	"fmt"
	"image/color"
	"os"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
)

func TestFrameRate(t *testing.T) {
	for _, c := range []struct {
		screen  int
		wayland bool
		want    int
	}{{0, false, 0}, {60, false, 0}, {75, false, 75}, {120, false, 120}, {500, false, 240}, {0, true, 120}, {60, true, 120}, {144, true, 288}} {
		if got := frameRate(c.screen, c.wayland); got != c.want {
			t.Errorf("frameRate(%d, %v) = %d, want %d", c.screen, c.wayland, got, c.want)
		}
	}
}

func TestPace(t *testing.T) {
	const frame = 8 * time.Millisecond
	start := time.Now()
	next, wait := pace(start, start.Add(3*time.Millisecond), frame)
	if wait != 5*time.Millisecond || !next.Equal(start.Add(frame)) {
		t.Errorf("in time: waits %v", wait)
	}
	late := start.Add(100 * time.Millisecond)
	if next, wait = pace(start, late, frame); wait != 2*time.Millisecond || !next.Equal(late.Add(wait)) {
		t.Errorf("late: waits %v", wait)
	}
}

// With CLICK_GUARDIAN_WINDOW set, this opens a window instead of running the tests, and
// measures the time between frames, without the pacer and then with it. Fyne has to run on
// the main thread, which tests don't.
func TestMain(m *testing.M) {
	if os.Getenv("CLICK_GUARDIAN_WINDOW") == "" {
		os.Exit(m.Run())
	}
	a := app.New()
	w := a.NewWindow("Frames")
	box := canvas.NewRectangle(color.White)
	w.SetContent(box)
	w.Resize(fyne.NewSize(300, 300))
	a.Lifecycle().SetOnStarted(func() {
		go func() {
			time.Sleep(2 * time.Second)
			measure("Fyne alone", box)
			var p *Pacer
			fyne.DoAndWait(func() { p = Start(w) })
			p.For(time.Minute)
			frames := measure("with the pacer", box)
			if frames < 100 { // in 2 seconds: fewer than 50 a second
				fmt.Println("FAIL: too few frames")
				os.Exit(1)
			}
			os.Exit(0)
		}()
	})
	w.ShowAndRun()
}

// measure moves something for two seconds and returns how many frames it got.
func measure(name string, box *canvas.Rectangle) int {
	var ticks []time.Time
	fyne.DoAndWait(func() {
		fyne.NewAnimation(2*time.Second, func(f float32) {
			ticks = append(ticks, time.Now())
			box.CornerRadius = 100 * f
			box.Refresh()
		}).Start()
	})
	time.Sleep(2500 * time.Millisecond)
	var gaps []time.Duration
	fyne.DoAndWait(func() {
		for i := 1; i < len(ticks); i++ {
			gaps = append(gaps, ticks[i].Sub(ticks[i-1]))
		}
	})
	if len(gaps) == 0 {
		fmt.Println(name, "got no frames")
		return 0
	}
	slices.Sort(gaps)
	fmt.Printf("%s: %d frames, median %v, 95%% under %v, longest %v\n",
		name, len(gaps), gaps[len(gaps)/2], gaps[len(gaps)*95/100], gaps[len(gaps)-1])
	return len(gaps)
}
