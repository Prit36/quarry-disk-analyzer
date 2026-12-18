package desktop

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"quarry/internal/platform"
	"quarry/internal/scan"
)

func homeApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("QUARRY_CONFIG_DIR", t.TempDir())
	a := newAppState()
	a.prefs.Theme = "Dark"
	a.admin = false
	a.prefs.Recent = []string{`C:\`, `C:\Users\Alex\Videos`, `D:\Backups`}
	a.setDrives([]platform.Drive{
		{Path: `C:\`, Name: "Windows", FileSystem: "NTFS", Total: 298 * shotGiB, Free: 12 * shotGiB},
		{Path: `D:\`, Name: "Media", FileSystem: "NTFS", Total: 1863 * shotGiB, Free: 900 * shotGiB},
	})
	a.target = `C:\`
	return a
}

// Before a scan the window has the layout of the results, with the drives
// and recent folders in the table, and no treemap or instructions.
func TestHomeUsesResultsLayout(t *testing.T) {
	a := homeApp(t)
	tt := ui.NewTester(a.view, 1280, 800)
	tt.Frame()
	for _, want := range []string{"Scan", "Run as administrator", "Tree", "Files", "Extensions", "Name", "% Used", "Windows (C:)", "Media (D:)", "286.0 GiB", `C:\Users\Alex\Videos`, `D:\Backups`} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	for _, unwanted := range []string{"Treemap", "Not scanned", "Nothing scanned yet", "press Enter"} {
		if tt.HasText(unwanted) {
			t.Errorf("%q before a scan: %q", unwanted, tt.Texts())
		}
	}
	scanAt, _ := tt.Find("Scan")
	a.setBase(fixture(), "", nil, false)
	tt.Frame()
	if r, _ := tt.Find("Scan"); r != scanAt {
		t.Errorf("Scan moved from %+v to %+v with the results", scanAt, r)
	}
	if !tt.HasText("Treemap") || tt.HasText("% Used") {
		t.Errorf("results did not replace the drives: %q", tt.Texts())
	}
	a.admin = true
	tt.Frame()
	if tt.HasText("Run as administrator") {
		t.Error("an elevated window offers to run as administrator")
	}
}

func TestHomeSelection(t *testing.T) {
	a := homeApp(t)
	a.target = `E:\work\photos`
	tt := ui.NewTester(a.view, 1280, 800)
	tt.Frame()
	if err := tt.Click("Media (D:)"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.target != `D:\` || a.scanning {
		t.Fatalf("a click should only select: target %q scanning %v", a.target, a.scanning)
	}
	if !tt.HasText(`E:\work\photos`) {
		t.Fatal("the folder must stay listed after choosing a drive")
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if a.target != `C:\` {
		t.Fatalf("Up selected %q", a.target)
	}
	// Choosing elsewhere moves the row; the spelling does not matter.
	a.target = `d:`
	tt.Frame()
	tt.Frame()
	if a.target != `d:` || a.home.cursor != 1 {
		t.Fatalf("target %q, row %d", a.target, a.home.cursor)
	}
}

// Drives arrive after the first frame and must not change a saved target.
func TestHomeKeepsTargetWhenDrivesArrive(t *testing.T) {
	a := homeApp(t)
	drives := a.drives
	a.drives, a.drivesReady, a.target = nil, false, `D:\Backups`
	tt := ui.NewTester(a.view, 1280, 800)
	tt.Frame()
	a.setDrives(drives)
	tt.Frame()
	tt.Frame()
	if a.target != `D:\Backups` || a.home.cursor != 3 {
		t.Fatalf("target %q, row %d", a.target, a.home.cursor)
	}
}

func TestHomeScansWithEnterAndDoubleClick(t *testing.T) {
	for _, how := range []string{"enter", "double click"} {
		t.Run(how, func(t *testing.T) {
			a := homeApp(t)
			a.menu = &menuBar{}
			dir := t.TempDir()
			a.setDrives([]platform.Drive{{Path: dir, Name: "Volume", Total: 100, Free: 40}})
			a.target = dir
			tt := ui.NewTester(a.view, 1280, 800)
			tt.Frame()
			tt.Frame()
			if how == "enter" {
				tt.Key(0, ui.KeyEnter) // the table has the focus from the start
			} else {
				r, ok := tt.Find("40 B")
				if !ok {
					t.Fatal("no drive row")
				}
				tt.ClickAt(r.X+2, r.Y+2)
				tt.ClickAt(r.X+2, r.Y+2)
			}
			settle(tt, func() bool { return !a.scanning && a.snap != nil })
			if a.snap == nil || a.snap.Root != dir {
				t.Fatal("not scanned")
			}
		})
	}
}

func TestHomeDuringFirstScan(t *testing.T) {
	a := homeApp(t)
	a.scanning, a.progress, a.scanStart = true, &scan.Progress{}, time.Now()
	stopped := false
	a.cancelScan = func() { stopped = true }
	a.progress.Files.Store(1234)
	tt := ui.NewTester(a.view, 1280, 800)
	tt.Frame()
	if !tt.HasText("1,234") || tt.HasText("Treemap") {
		t.Errorf("first scan shows %q", tt.Texts())
	}
	_ = tt.Click("Media (D:)")
	tt.Frame()
	tt.Frame()
	if a.target != `C:\` || a.home.cursor != 0 {
		t.Fatalf("a running scan's target changed to %q, row %d", a.target, a.home.cursor)
	}
	if err := tt.Click("Stop"); err != nil || !stopped {
		t.Fatalf("stop: %v %v", err, stopped)
	}
}

// Everything in the toolbar stays inside the smallest window.
func TestToolbarFitsSmallestWindow(t *testing.T) {
	a := homeApp(t)
	tt := ui.NewTester(a.view, 760, 440)
	tt.Frame()
	for _, label := range []string{"Scan", "Run as administrator", "Search options"} {
		if r, ok := tt.Find(label); !ok || r.X < 0 || r.X+r.W > 760 {
			t.Errorf("%s at %+v, found %v", label, r, ok)
		}
	}
}
