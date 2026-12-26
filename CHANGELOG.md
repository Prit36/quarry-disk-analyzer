# Changelog

## 0.0.7 - 2026-12-26

- Before a scan the table lists the drives, with used and free space, and recent folders, instead of instructions; the treemap pane appears with the results. Scan is the highlighted button of the toolbar, and Run as administrator is beside it while Quarry is not elevated.
- Use Go 1.27.5 and refresh dependencies (`golang.org/x/sys`, `image`, `net`, `text`, `crypto`, `klauspost/compress`); MyGO 0.11.1 is already the latest.

## 0.0.6 - 2026-12-02

- Update MyGO from v0.9.2 to v0.11.1 and refresh bundled Go dependencies (`golang.org/x/net`, `klauspost/compress`, `ulikunitz/xz`) and license notices.

## 0.0.5 - 2026-11-17

- Keep MyGo's default menu appearance and behavior without overrides or dependency patches.
- Align the About dialog and CLI version with the 0.0.x release series.

## 0.0.4 — 2026-11-16

- Use Go 1.27.4, MyGO 0.9.2 and updated runtime and packaging dependencies.
- Refresh bundled dependency license notices and build requirements.
- Include duplicate detection and memory performance reports and benchmarks.
- Resume the 0.0.x release series; this release supersedes 0.2.6.

## Unreleased

- **Scan comparison by folder.** Tools → Compare with Saved Scan lists what was
  added, removed, grew or shrank, folder by folder (double-click to go deeper)
  or as the largest changed files, largest change first, with filters. Current
  entries can be revealed in Tree View or listed in File View; entries found
  only in the previous scan are marked as no longer on disk.
- **Cleanup basket.** Add to Cleanup Basket (Ctrl+B) collects items from
  anywhere in the scan; its review (Ctrl+Shift+B) shows each path, size,
  estimated disk space and status (protected, changed or missing items are
  left alone, items inside a basket folder are counted once) before anything
  is moved to the Recycle Bin or deleted. It is not saved.
- **Storage insights and folder details** (Ctrl+I, or right-click a folder →
  More → Folder Details): largest folder inside, dominant kind of file, large
  files unchanged for a year, possible duplicates, temporary files, installers
  and archives, online-only files and unreadable items, with File Age and
  Categories tabs. Every number opens its files in File View.
- **Search:** `age:` (time since the last change), `cat:` (kind of file) and
  `is:cloud`/`is:hardlink`/`is:incomplete`; operator suggestions while typing
  (Tab accepts); a Filters button for size, age and kind; Quick Filters for
  files over 100 MB, 1 GB and 10 GB, old large files, old downloads and more.
- **Treemap match highlighting.** While File View lists a search or
  duplicates, tiles without a match are dimmed (View → Highlight Matches in
  Treemap).
- **Duplicate review.** After Verify Contents, groups offer Keep This Copy, Select the Others and Select Copies in Every
  Group (first, newest, oldest, shortest path). Before verified copies are
  deleted, at least one copy of each group must remain and the files are read
  again to confirm they did not change. Deleting unverified candidates warns.
- **Refresh This Folder** rescans one folder into the current results. Scan
  Issues gains Retry and Skip in Future Scans; any folder's menu has Skip This
  Folder in Future Scans, with an explanation first.
- **Online-only cloud files** (OneDrive and similar) are detected by both scan
  methods, marked in the lists, searchable and counted in the insights.
- **Opt-in scan history** (Options → Remember Scans for Trends): small
  summaries and the last few full scans per folder; Tools → Scan History shows
  the trend and folder growth between scans, compares a kept scan in detail,
  and can alert when a folder grows past a chosen size.
- **HTML report** (File → Export → Report) with options to replace user names
  or hide every file and folder name.
- Extensions view: a Category column and Show Files in Category.
- After a deletion the status bar says how many items went where and that the
  Recycle Bin still holds their space until it is emptied.

## 0.2.6 - 2026-10-31

- **One layout from the start.** The window opens on its usual toolbar, tabs,
  table and treemap, empty until the first scan, instead of a page of drives.
  Nothing is scanned until Scan is pressed.
- **Drive drop-down and one Scan button** at the start of the toolbar replace
  the Scan menu and the separate Rescan button. Choosing a drive, a recent
  folder, Scan Folder… or Open Saved Scan… selects; Scan (F5) starts and is
  Stop while scanning.
- **Info bar.** The drive header's stacked values, legend and large number
  are one line of labeled values in one size: usage bar, percent used, free of
  capacity, file system, scanned and unlisted space, files, folders and scan
  method and time, followed by partial-scan, skipped, unreadable and filter
  notices. Scan progress, counts and elapsed time are shown here once.
- **Duplicates only** is a check box beside the tabs. Its results, match
  method, Minimum size and Verify Contents are a line above the table instead
  of a menu and a tooltip.
- Tree View hides Allocated and Files hides Extension by default; they
  repeated Size and the file name.
- Parallelize metadata duplicate matching, eliminate per-singleton allocations,
  and reuse prepared group ordering in Files.
- Batch content verification across file sizes and sample the start, middle
  and end of large files before full SHA-256. Small files are read once;
  matching samples still require a full content hash.
- Show duplicate checking in Files with group numbers, normal file
  selection/actions/export, scope and searchable results.
- Default to a fast name-and-size check without reading file contents. Content
  verification is an explicit optional action; scope and scan changes return
  to the fast check. Include empty files when the minimum size is 0.
- Share candidate eligibility rules, stabilize duplicate and hard-link ordering,
  report skipped-file details, complete progress when files are skipped, and
  reject obsolete results after cancellation, navigation or snapshot changes.
- Use file identities on Windows to avoid quadratic alias checks for large
  groups of identical files, with a portable fallback.

## 0.2.4 - 2026-10-24

- Publish from the cleaned public repository with MIT licensing, corrected
  asset provenance, and application and dependency license notices in downloads.
- Retain the scanning, search and interface improvements from 0.2.3.

## 0.2.3 - 2026-10-24

- Reduce first-load preparation: specialize the unrestricted Files query,
  share root extension summaries, and replace treemap work arrays with sibling
  ranges. Prepare initial tree rows in scan/load workers, allocate wide child
  lists once, and defer forced scan-memory cleanup until after the ready frame.
- Show in Explorer opens faster from an administrator window through a
  short-lived helper at the desktop user's level, preserves multi-selection,
  and passes foreground permission so Explorer receives focus.
- Folder and Extension heading direction changes reuse exact group lengths
  from the first sort, preserving each group's name/size order and selections.
- Full-path searches reuse a path buffer during traversal.
- Unrestricted searches share an output array across workers, reducing
  temporary allocation by about 16–17% with essentially unchanged latency.
- Show/Hide Filters combine matching, relinking, aggregation and empty-folder
  isolation, with the same totals, stable IDs and removal flags.
- Measurements against 0.2.2 and reproduction details are in
  [PERFORMANCE-INTERACTIONS.md](docs/PERFORMANCE-INTERACTIONS.md).

Faster sorting, filtering and searching, measured on the same saved scan of
C:\ (1.45 million entries) against `38f9eeb`, with identical results (all 484
complete-output digests match):

- **Show/Hide Filter** 44–58 → 22–24 ms. Which files to keep is decided on
  all cores first (the include query as a parallel search, name exclusions in
  parallel ranges), and separate subtrees are rebuilt in parallel; the split
  folders are finished last in the same order, so totals, IDs and removal
  flags are unchanged.
- **Sorting File View** by Extension 30 → 14 ms, Size and Modified 14 → 8 ms,
  Folder 58 → 40 ms, Name 51 → 42 ms. Extensions are interned once per
  entry on all cores; the numeric sort reads and packs keys in parallel;
  names compare and fold eight bytes at a time and small groups sort by a
  folded eight-byte key first; folder paths reuse the previous parent's
  ancestors.
- **Full-path searches** such as `path:C:\Windows\System32` 57 → 22 ms: a
  term found in a folder's path holds for everything below it, and otherwise
  only the end of the folder's path and the rest are searched.
- **Showing all files** 19.5 → 13.9 ms, `type:folder` 9.8 → 7.8 ms, name
  searches 3–9% faster: the search loop calls the matcher directly.
- Details in [PERFORMANCE-SORTS-FILTERS.md](docs/PERFORMANCE-SORTS-FILTERS.md).

## 0.2.2 - 2026-10-18

Less on screen, nothing lost: every total was shown up to four times at once.

- **Drive header.** Under the toolbar, ranked like a dashboard: the drive with its file system and how full it is; a bar of its space in three parts, what the scan holds, used space it does not list (or, for a folder, the rest of the drive) and free space, named with sizes by a legend below it; free space as the one large number, with a warning icon and color at 90 % or more; then Files, Folders and Scanned with (method and time, whose tooltip still explains the method) as small labeled values. These moved out of the status bar, which now shows the item under the pointer or selected, the selection count and scan issues. A saved scan shows its folder and size only, since the drive may have changed.
- **% of Parent beside Name in Tree View.** The bar comes right after the name and fills the column, so widening the column lengthens it; the percentage follows it. A column order saved by an earlier version is reset once so the new order shows.
- **File types beside the tree.** Tree View has a panel on the right listing the kinds of files in the scope, largest first, with the treemap's colors, so it is also the treemap's legend. Double-click or Enter lists a type's files. View → File Types Panel (F8) shows or hides it; the divider sets its width.
- **Calmer colors.** One blue for selection, focus and share bars. A focused table's selected rows are a soft tint of it with the normal text color, as in Explorer, instead of a saturated band with white text; unfocused selections stay grey.
- **Readable text contrast.** Every text color is tested against every background it is drawn on, by WCAG 2 contrast ratio (7:1 for text, 4.5:1 for secondary text, links and warnings, 3:1 for bars, focus marks and disabled controls) and by APCA lightness contrast (Lc 75 and Lc 60), which catches the light grey on dark backgrounds that WCAG 2 lets pass. Secondary text, links and errors in the dark theme are brighter, disabled toolbar buttons are a fixed grey instead of half-transparent, and treemap labels are at full opacity: in the dark theme always white with a soft shadow, on tiles deepened just enough for it (keeping their hue), in the light theme black or white, whichever contrasts more. The dark theme's backgrounds, treemap frames and neutral tiles are a step darker, and the drive header is more compact.

- **Clearing a search returns to Tree View.** Typing in the search box from Tree View switches to File View, as before; clearing it (Esc, the ✕, or erasing the text) now brings back Tree View with its location, expansion and selection, instead of leaving File View in its place. A view chosen with the tabs or Ctrl+1/2/3 stays.
- **File View and Extensions follow the current location.** Their scope used to stay on the entire scan after going into a folder. Scope → Current Location (the default) follows navigation; Entire Scan or a selected folder, and Search in This Folder, fix it until Current Location is chosen again. Advanced Search starts from the current location too.
- **No size metric control on screen.** Logical or allocated size is set in View → Size Metric or a column header's right-click menu (it also sets the tables' percentages and default sorting, so it was never only the treemap's). While allocated size is in use, "Allocated size" shows beside the view tabs; the default shows nothing.
- **Shorter context menus.** A row's menu went from about 21 commands to the everyday ones: Open, Show in Explorer, Cut, Copy, Copy Full Path, Go Into, Reveal, Search Here, Scan, Rename, Delete, Properties. Copy Name, Copy Size, Copy Rows, Focus in Treemap, Scan in New Window, Export Selection, Expand/Collapse Subtree and Delete Permanently are under **More**. The treemap's menu uses the same groups and order. Shortcuts and the menu bar are unchanged.
- **Clearer names for the two filters.** Analysis Filter is **Show/Hide Filter** (results already scanned) and Scan Exclusions is **Skip During Scan** (what future scans read). Both pattern lists say they take `;` or one pattern per line. A mistake in a search-syntax field (Show/Hide Filter, Advanced Search) is reported while typing, and Apply or Search stays disabled until it is fixed.
- **Skip During Scan → Save and Rescan** applies a changed list in one step.
- **Enter moves items to the Recycle Bin** in the confirmation, as in Explorer. Permanent deletion, and items inside Windows or Program Files, still default to Cancel.
- **Start page:** a click selects a drive and a double-click or Enter scans it, as in every other table; one stray click no longer starts a scan. Drives at 90 % or more show their use and free space in the warning color.
- **Errors in the status bar** have an icon and a dismiss button, and clear when the next command runs; before, one stayed until another message replaced it.
- **Warnings beside the view tabs** (saved scan, partial scan, skipped entries, outdated results) carry the same warning icon as the status bar's issue count.
- **Hints where they are needed:** the treemap's title has a tooltip on how to click, double-click and go back, instead of a line of text that was always shown; Extensions says double-click lists an extension's files; the search box in Extensions says it filters the list.
- The Folders column of Tree View is hidden by default (right-click a header to show it). Advanced Search's dates read "on or after" and "on or before", which is what they did.

- **No information bar.** Size, allocated size, files and folders are in the tree's root row; the volume's free space is in the drive header and is refreshed after deletions. Warnings (saved scan, partial scan, exclusions, outdated results, analysis filter with Clear) appear beside the view tabs only when they apply. "NTFS metadata hidden" is in the scan method's tooltip. View → Information Bar is gone.
- **Location bar works like Explorer's.** The separate scan-target box, which repeated the location, is gone. Click the empty part of the breadcrumbs or press Ctrl+L to type a path: a folder inside the scan is opened, a file is revealed in the tree, any other folder is scanned, and a saved scan file is opened. Esc or clicking elsewhere returns to the breadcrumbs.
- **Scan menu.** One Scan button lists drives with their free space, recent locations, Scan Folder… and Open Saved Scan…. Rescan becomes Stop while a scan runs, instead of a Stop button that was disabled the rest of the time.
- **Scan progress** (files, folders, elapsed time, phase and percentage) is in the status bar during a rescan and on the scanning page for a first scan.
- **Status bar** counts the selection only when more than one item is selected; a single item is already described on the left.
- **Treemap bar** no longer repeats the location and its size, and no longer holds the size metric.
- **Help dialogs** lay out Command Line, Search Syntax and Keyboard Shortcuts as tables with headings, not one monospace block. The command line dialog has a Copy button, documents `-workers` (missing before) and no longer breaks option descriptions at the left edge. `-help` prints the same reference.
- **Dates show in full** in the Modified column of Tree View, File View and the duplicates list, instead of being cut off. **Dialogs fit the smallest window** (760 × 480): Find Duplicates, Scan Issues and Scan Comparison shrink to the window rather than running off the edge.
- **Faster from Scan to results.** Measured on C:\ (1.44 million entries, directory scan): 6.9 → 6.4–6.5 s until the results and treemap are drawn, with a third less peak memory (about 320 → 220 MB working set). Folders are opened relative to their already-open parent, the scan's growing index is kept outside the garbage-collected heap, sizes are totalled in one pass, and the treemap's extension work runs on several cores. Memory is returned to Windows after the results are on screen instead of before. Details in `docs/PERFORMANCE.md`.
- **Start page** shows the drive table and recent folders, nothing else; one click scans either. Gone: the heading and instructions, the Scan Selected Drive, Scan Folder… and Open Saved Scan… buttons (all in the Scan menu), drive roots repeated under Recent, and the administrator paragraph, now one line with a link. While the first scan runs, its progress is shown once, on the page.

## 0.2.1 - 2026-10-18

Faster searching, sorting, opening saved scans and duplicate verification. Measured on a saved scan of C:\ (1.43 million entries), 0.2.0 against 0.2.1, alternating runs, medians; every search, sort, analysis, treemap layout, JSON export and duplicate result was checked to be identical in both versions. Details in `docs/benchmark-results.json`.

- **Opening a saved scan** 397 → 86 ms. Files written by 0.2.0 and later are decoded member by member on up to eight cores; older files, and any file that does not split cleanly, are read as before. The file format is unchanged.
- **Search** is 2–4× faster on large scopes: the walk is divided between cores and the results keep their order. `size:>100MB` 12.1 → 2.8 ms, `*.log` 21 → 7.6 ms, `microsoft` 67 → 25 ms, `path:node_modules` 86 → 45 ms.
- **Search as you type** runs once per pause in typing instead of once per keystroke; the 150 ms delay was being bypassed.
- **Sorting** a million files by name 257 → 210 ms, by date 55 → 43 ms: radix passes skip digits in which every entry agrees, and name keys are computed on all cores. File View by folder 384 → 346 ms, by extension 156 → 143 ms.
- **Extensions** analysis 32 → 25 ms, with 132 allocations instead of about 110,000.
- **Duplicates** verification 30 → 16 s on 499 files of 20 MB or more: candidates are compared on their first 4 KiB before being read in full, and files are hashed on up to eight workers. On a hard disk, parallel reads may be slower.
- Smaller changes with no measurable effect in this test: grid cell text and treemap tile colors are cached between frames, availability of Cut, Rename and Delete is cached per selection, plain-name scan exclusions no longer use a regular expression, and directory scans query folders with a 256 KiB buffer.
- Directory scans (about 6.7 s) and MFT scans (about 1.7 s, with about a third less CPU) take the same time as in 0.2.0.

## 0.2.0 - 2026-10-18

Performance and memory, measured on C:\ (1.09 million files) before and after; details in `docs/benchmark-results.json`.

- **MFT scans are faster, use half the memory and are complete.** 2.3 s → 1.7 s, peak working set 360 → 184 MB. Two readers with their own unbuffered volume handles (the MFT no longer floods the file cache), records parsed into per-chunk arenas without allocating, and the `$MFT`'s `$BITMAP` sizes the index exactly and skips unused regions. Records whose folder's name is stored in an MFT extension record are now placed correctly: before, 14,755 entries (all of `C:\Windows\WinSxS`, among others) were listed at the root as unresolved, without paths.
- **Folder scans** (without administrator rights): 9.5 s → 6.7 s, peak working set 447 → 279 MB, allocations 1.15 GB → 0.45 GB. Up to eight workers instead of four, names decoded straight into pooled arenas, folders opened through a reused UTF-16 buffer, the index grown in chunks instead of by copying, and hard links found by sorting file IDs after the scan instead of a hash set during it.
- **Quarry uses far less memory.** After a scan of C:\ the app settles at about 175 MB instead of 390–440 MB. Hiding NTFS metadata no longer keeps a second copy of the index; index nodes are 48 bytes instead of 56 (modification times before 1970 are shown as 1970); the garbage collector runs before the heap doubles; scan buffers are returned to Windows when a scan ends.
- **Select All no longer freezes the window.** With a million files selected, every frame took 0.3 s and refreshing the menus 9 s; the selection and what depends on it (on disk, total size) are now cached between frames: 10 ms.
- **File View and Extensions no longer restart while loading.** Moving the pointer while a query ran restarted it, so the view could take many seconds to appear. Extensions shows its table at once (1.6 s → 65 ms) and fills in Explorer's type names in the background.
- **Sorting and searching.** Sorting a million files by size 342 → 73 ms, by name 715 → 266 ms, by extension 1.2 s → 0.18 s; `*.log` searches 213 → 33 ms.
- **Saving, loading and exporting.** Save Scan 767 → 144 ms (parallel compression; the file format is unchanged and readable by earlier releases), Open 555 → 428 ms, CSV export 1.2 s → 0.44 s with 100× fewer allocations.
- The treemap caches tile colors and labels instead of recomputing them on every frame.
- Benchmarks: `scripts/bench.go`, `TestPerfReport` and the elevated `TestMFTDiagnostics` (see `docs/ARCHITECTURE.md`).

## 0.1.1 - 2026-10-17

- **NTFS sizes.** Sparse named streams count the space they occupy, not their length: `$BadClus` no longer shows the size of the whole volume and `$Extend` (the USN journal) no longer tens of gigabytes, so drive totals are no longer inflated past the disk size. Sparse files keep their logical size.
- **Treemap context menu.** Commands act on the tile that was right-clicked. Before, the menu followed the pointer, so Open, Show in Explorer, Copy, Delete or Go Into could do nothing or act on the previous selection. The menu names its tile and adds Copy Name, Up One Level and Search in This Folder.
- **Treemap hover.** A tip beside the pointer, without delay, names the tile with its size, share, type and date; the status bar gives its path. The tile is outlined. Previously one delayed tooltip sat at the top of the map. The treemap bar names the folder shown.
- **Explorer.** Show in Explorer and Open on folders start File Explorer as its own process when Quarry runs as administrator, where the shell call opened nothing. A drive root opens the drive. Show in Explorer is limited to 8 folders at once.
- **NTFS metadata is hidden by default.** `$MFT`, `$LogFile`, `$BadClus`, `$Extend` and the other filesystem records of MFT scans, plus records whose folder could not be resolved, are no longer listed or counted in totals, searches, extensions or the treemap. The information bar says "NTFS metadata hidden" (its tooltip gives the size); Options → Show NTFS Metadata Files lists them again. When shown, they no longer offer Open, Show in Explorer or Properties, which failed and wrongly marked the results as outdated.
- **Status bar** shows the full path and size of the row or tile under the pointer, or of the focused entry, instead of "Ready". Notifications give way after 5 seconds; errors stay.
- **Extensions view** highlights the chosen extension's tiles in the treemap and dims the rest.
- Rows under the pointer are easier to follow; Advanced Search's scope also updates Extensions.

## 0.1.0 - 2026-10-17

A rebuild of the interface as a compact Windows utility, released under a new name: **Stratum is now Quarry**, with a new logo. The scan engines and index format are unchanged.

- **Name.** Executable `Quarry.exe`, settings in `%APPDATA%\Quarry`, saved scans use `.quarry` (`.stratum` files from earlier releases still open), `QUARRY_CONFIG_DIR` overrides the settings folder.
- **Layout.** Native title bar and menu bar (File, Edit, View, Tools, Options, Help), one compact toolbar, a one-line information bar, Tree/Files/Extensions views over a resizable treemap, and a status bar. Removed: the summary strip, quick-stat cards, the permanent analytics panel, sunburst and file-type charts, the treemap zoom slider and repeated totals.
- **Commands.** One command table drives menus, context menus and shortcuts, with availability based on the selection, the scan and the item type.
- **Tree View.** Incremental expand/collapse with stable selection, Explorer keyboard behaviour, multi-select, expand/collapse one level, collapse all, bounded expand subtree, % of parent and % of scan, sortable, resizable, movable and hideable columns with auto-size and reset.
- **Explorer integration.** Open, Show in Explorer with selection, Properties (Alt+Enter), Cut/Copy as shell items, Copy Full Path (Ctrl+Alt+C), copy rows as text, drag to Explorer, drop folders to scan, Recycle Bin and permanent delete, F2 rename, optional "Analyze with Stratum" Explorer verb.
- **Search.** Wildcards, phrases, negation, `ext:`, `size:`, `modified:`, `path:`, `type:` and `regex:`; Advanced Search dialog; visible scope; search history; the File View lists every match.
- **Filters.** Analysis filters recompute totals for what remains; scan exclusions skip folders or name patterns and are reported.
- **Treemap.** Synchronized with the tree, drill-in and back, color by extension (aggregated blocks by dominant type), top-level folder or monochrome, logical or allocated size, hide, maximize.
- **Duplicates.** Candidate (name and size) or verified (SHA-256) groups in a Tools dialog, with a minimum size and scope.
- **Snapshots and CLI.** Save and open scans, compare with a saved scan; `-scan`, `-csv`, `-save`, `-json`, `-exclude`, `-quiet` with documented exit codes.
- **Behaviour change.** Automatic scanning now falls back to directory enumeration when direct MFT reading is not permitted, and says so in the status bar, instead of refusing to scan.

Verified on Windows 11 with the built executable: scans of a fixture tree and of C:\ (1.07 million files, 9 s warm, about 390 MB with a 200,000-row expansion), tree keyboard and mouse navigation, search and filters, extension drill-down, treemap selection and drill-down, back/forward, rename, Recycle Bin delete with index update, Properties, shell clipboard, duplicate verification, snapshot save/open, CLI exit codes, Explorer verb install/removal, theme and layout persistence. Not verified here: elevated MFT scans, removable drives, drag and drop with Explorer, screen readers and high-contrast themes.

## 0.0.3 - 2026-10-17

- Nested treemap tiles are now clearly distinct: depth-aware borders and stable within-family shading replace gaps that blended into the parent fill, in both the live map and the PNG export.
- Distribute hierarchy detail with a shared budget across folders so one large directory cannot consume the entire visualization; compact deep-level headers preserve space for their children.
- Extend nested-selection visibility and app-wide detail polish: sunburst rings, file-type bars, selected-row metadata and statistics separators.
- Add regression coverage for nested tile edges and selection, zoom clamping, viewport zoom/pan and exported nested tiles; refresh the reference-comparison QA evidence.

## 0.0.2 - 2026-10-17

- Rebuild the native interface around the supplied visual reference: compact title/toolbar/summary, resizable explorer and analytics panes, Segoe UI typography, Fluent and Windows Shell icons, dark/light themes and responsive statistics.
- Add scoped overview, extension distribution, top files, contextual quick statistics and verified duplicate analysis.
- Add interactive treemap zoom/pan, sunburst, file-type visualization, saved scan history and same-root comparisons.
- Add advanced indexed filters, explicit export scopes, CSV/JSON/text/PNG exports and persisted layout, columns, theme, units and recent locations.
- Preserve independent scan, navigation, selection and analysis scopes; distinguish logical size, physical allocation and filesystem capacity.
- Fix indexed navigation/selection synchronization, explicit logical Size sorting, allocation ratios and narrow-window/light-theme presentation.
- Expand regression coverage for million-entry virtualization, keyboard navigation, zoom/pan, preferences, snapshots, duplicates, exports and responsive layout.

Builds remain unsigned. Physical-volume elevated NTFS performance, physical monitor transitions, screen-reader narration and Windows high-contrast validation remain release-environment checks.

## 0.0.1

- Initial native Windows disk-analyzer release.
