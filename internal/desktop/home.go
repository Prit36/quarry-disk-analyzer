package desktop

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"quarry/internal/platform"
)

// Before results the window has the layout it has with them, except for the
// treemap, which has nothing to draw. The table lists what can be scanned:
// the drives, then recent folders. The first scan's results replace it.

var homeColumns = []ui.TableColumn{
	{Title: "Name", MinWidth: 160},
	{Title: "% Used", Width: 190, MinWidth: 80},
	{Title: "Used", Width: 92, MinWidth: 50, Align: ui.End},
	{Title: "Free", Width: 92, MinWidth: 50, Align: ui.End},
	{Title: "Size", Width: 92, MinWidth: 50, Align: ui.End},
	{Title: "File System", Width: 96, MinWidth: 50},
}

// homeModel is the table of drives and folders shown before a scan.
type homeModel struct {
	list    ui.ListState
	cursor  int
	focused bool   // took the keyboard focus once, so Enter scans at once
	extra   string // a target that is neither a listed drive nor recent
	synced  string // the target and row count the cursor was set for
	rows    int
}

type homeRow struct {
	drive platform.Drive // only Path for a folder
	title string
}

// pathKey compares locations: C:, c:\ and C:\ are the same drive.
func pathKey(path string) string { return strings.ToUpper(strings.TrimSuffix(path, `\`)) }

func (a *App) homeRows() []homeRow {
	if !a.drivesReady {
		return nil // rather than listing the folders first and moving them
	}
	var rows []homeRow
	seen := map[string]bool{}
	for _, d := range a.drives {
		seen[pathKey(d.Path)] = true
		rows = append(rows, homeRow{d, driveTitle(d)})
	}
	folder := func(path string) {
		if key := pathKey(path); key != "" && !seen[key] {
			seen[key] = true
			rows = append(rows, homeRow{platform.Drive{Path: path}, path})
		}
	}
	h := &a.home
	listed := seen[pathKey(a.target)]
	for _, r := range a.prefs.Recent {
		listed = listed || pathKey(r) == pathKey(a.target)
	}
	if !listed {
		h.extra = a.target // stays listed when another row is chosen
	}
	folder(h.extra)
	for _, r := range a.prefs.Recent {
		if len(pathKey(r)) > 2 { // a drive not listed above is not connected
			folder(r)
		}
	}
	return rows
}

func (a *App) homeWorkspace(c *ui.Context, pal palette) {
	ui.Column(c).Fill().MinHeight(0).Children(func() {
		ui.Row(c).Height(30).Shrink(0).Padding(0, 6).Gap(2).AlignItems(ui.Stretch).Background(pal.chrome).BorderWidth(0, 0, 1, 0).BorderColor(pal.separator).Children(func() {
			a.tabButtons(c, false)
		})
		prev := c.Theme()
		c.SetTheme(a.gridTheme(prev))
		a.homeTable(c, pal)
		c.SetTheme(prev)
	})
}

// homeTable selects what Scan scans, like the drop-down in the toolbar;
// Enter or a double click scans it.
func (a *App) homeTable(c *ui.Context, pal palette) {
	t := c.Theme()
	h := &a.home
	rows := a.homeRows()
	if h.synced != a.target || h.rows != len(rows) {
		h.synced, h.rows, h.cursor = a.target, len(rows), -1
		for i, r := range rows {
			if pathKey(r.drive.Path) == pathKey(a.target) {
				h.cursor = i
			}
		}
	}
	h.list.Selected = &h.cursor
	h.list.Key = func(i int) any { return pathKey(rows[i].drive.Path) }
	h.list.Label = func(i int) string { return rows[i].title }
	restore := tableTheme(c, &h.list, a.focused["home"], pal)
	table := ui.Table(c.Key("home"), &h.list, homeColumns, len(rows), func(row, col int) {
		if row >= len(rows) {
			return
		}
		r := rows[row]
		d := r.drive
		cell := cellBox(c, homeColumns[col].Align)
		cell.ContextMenu(func(m *ui.Menu) {
			if !a.scanning {
				a.target = d.Path
			}
			a.contextItems(m, "scan.rescan", "opt.admin")
		})
		if col == 0 {
			cell.Gap(6).Children(func() {
				a.homeIcon(c, d.Total > 0 || len(pathKey(d.Path)) == 2)
				ui.Text(c, r.title).SingleLine().TruncateMiddle().MinWidth(0).Shrink(1)
			})
			return
		}
		if d.Total == 0 {
			return
		}
		used := d.Total - min(d.Free, d.Total)
		cell.Children(func() {
			switch col {
			case 1:
				share := percent(used, d.Total)
				shareBar(c, share/100, 0, pal)
				txt := ui.Text(c, percentText(share)).SingleLine().Width(46 * a.zoom()).Shrink(0).TextAlign(ui.End).TextColor(t.TextMuted)
				if share >= 90 {
					txt.TextColor(t.Warning)
				}
			case 2:
				ui.Text(c, a.size(used)).SingleLine()
			case 3:
				ui.Text(c, a.size(d.Free)).SingleLine()
			case 4:
				ui.Text(c, a.size(d.Total)).SingleLine()
			case 5:
				ui.Text(c, d.FileSystem).SingleLine().TextColor(t.TextMuted)
			}
		})
	}).Grow(1).MinHeight(0).Background(pal.grid)
	restore()
	a.trackFocus(c, "home", &h.list)
	if !h.focused && len(rows) > 0 {
		h.focused = h.list.Focus(c)
	}
	if h.cursor >= 0 && h.cursor < len(rows) && pathKey(rows[h.cursor].drive.Path) != pathKey(a.target) {
		if a.scanning {
			h.synced = "" // the target of a running scan stays chosen
		} else {
			a.target = rows[h.cursor].drive.Path
			h.synced = a.target
		}
		c.Invalidate() // the toolbar above names the target
	}
	if table.Submitted() {
		a.exec("scan.rescan")
	}
}

func (a *App) homeIcon(c *ui.Context, drive bool) {
	stock, fallback := "folder", "folder_filled"
	if drive {
		stock, fallback = "drive", "hard_drive"
	}
	if b := a.shellIcons[stock]; b != nil {
		ui.Image(c, b).Size(16, 16).Shrink(0)
		return
	}
	ui.Icon(c, icons[fallback]).FontSize(15).Shrink(0)
}
