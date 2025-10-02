package console

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings" // added for builders and string utilities
	"time"
	"unicode/utf8"

	"github.com/fatih/color"
	"golang.org/x/term"
)

// Cursor / screen control escape sequences (CSI based).
const (
	escHideCursor = "\x1b[?25l"
	escShowCursor = "\x1b[?25h"
	escClearAll   = "\x1b[2J"
	escHome       = "\x1b[H"
)

// hideCursor hides the terminal cursor (idempotent for most terminals).
func hideCursor(w io.Writer) { writeANSI(w, escHideCursor) }

// showCursor shows the terminal cursor.
func showCursor(w io.Writer) { writeANSI(w, escShowCursor) }

// clearScreen clears entire screen and moves cursor to 1,1.
func clearScreen(w io.Writer) {
	writeANSI(w, escClearAll)
	writeANSI(w, escHome)
}

// writeANSI writes raw escape sequences; intentionally not gated on TTY so
// tests capturing buffers can assert on output. If desired later, a TTY check
// can be added.
func writeANSI(w io.Writer, seq string) {
	if w == nil {
		return
	}
	_, _ = io.WriteString(w, seq)
}

// --------------------------- Title API ---------------------------------------

// Title renders a splash/title box with optional animated inner fill rings
// and alignment / sizing controls. It can either auto-size itself to the
// provided text content (default) or expand to a requested fixed size.
// Alignment independently controls where the text sits inside the inner
// content rectangle (after border + optional rings + padding).
//
// New features:
//   - Horizontal + vertical alignment (left/center/right, top/center/bottom)
//   - Text horizontal/vertical padding (space between text and first ring/border)
//   - BorderFillPad: blank ring thickness separating border from first fill
//   - Auto sizing based on text + padding (default) or explicit BoxSize
//   - Enhanced border character sets including tee / transitional runes
//   - ThickBorder variant
//
// Example:
//
//	Title([]string{"QSHARE", "Fast. Simple."},
//	    Align(AlignCenter, AlignTop),
//	    TextPadding(5,1),
//	    BorderFillPad(1),
//	    Fills('░','▒','▓'),
//	    AnimateRings(12*time.Millisecond),
//	)
func Title(text []string, opts ...TitleOption) {
	cfg := defaultTitleCfg()
	for _, o := range opts {
		o(&cfg)
	}

	// Detect terminal size early for auto-size capping & centering.
	termW, termH := detectSize(cfg.writer)

	// Determine desired box size (pre-cap).
	var w, h int
	if cfg.autoSize || cfg.boxWidth > 0 || cfg.boxHeight > 0 {
		w, h = computeAutoBoxSize(&cfg, text)
	} else {
		w, h = termW, termH
	}

	// Cap to terminal dimensions (hard limits).
	if w > termW {
		w = termW
	}
	if h > termH {
		h = termH
	}
	if w < 4 || h < 3 { // too small to render meaningful box
		for _, ln := range text {
			_, _ = cfg.text.Fprintln(cfg.writer, ln)
		}
		return
	}

	// Truncate lines only if they cannot fit after sizing adjustments.
	lines := prepareLinesForBox(&cfg, text, w, h)

	// Animation ring count (only real fills).
	numFillRings := cfg.numRings()

	// Compute centering offsets for whole box (optional).
	offsetX, offsetY := 0, 0
	if cfg.centerBox {
		if w < termW {
			offsetX = (termW - w) / 2
		}
		if h < termH {
			offsetY = (termH - h) / 2
		}
	}

	hideCursor(cfg.writer)
	clearScreen(cfg.writer)
	defer showCursor(cfg.writer)

	if cfg.animate && numFillRings > 0 {
		steps := numFillRings
		if steps == 0 {
			steps = 1
		}
		if cfg.fillInwards {
			for s := 1; s <= steps; s++ {
				drawFrame(cfg, w, h, lines, s, offsetX, offsetY)
				time.Sleep(cfg.animDelay)
			}
		} else {
			for s := steps; s >= 1; s-- {
				drawFrame(cfg, w, h, lines, s, offsetX, offsetY)
				time.Sleep(cfg.animDelay)
			}
		}
	}
	// Final frame.
	drawFrame(cfg, w, h, lines, numFillRings, offsetX, offsetY)

	if cfg.freeze {
		msg := "Press Enter to continue..."
		if cfg.helpMsg != "" {
			msg = cfg.helpMsg
		}
		// Move cursor just after box (below it) maintaining centering above.
		cursorDown := offsetY + h
		if cursorDown < termH { // position to first line after box for prompt message
			fmt.Fprintf(cfg.writer, "\x1b[%d;1H", cursorDown+1) // 1-based row addressing
		}
		_, _ = cfg.text.Fprintln(cfg.writer, msg)
		reader := bufio.NewReader(os.Stdin)
		_, _ = reader.ReadString('\n')
	}
}

// --- App constants & types ----------------------------------------------------

const AppProto = "QSHARE://"

type Kind int

const (
	Debug Kind = iota
	Info
	Warn
	Error
	OK
	Fail
	Generic
)

type kindMeta struct {
	Label string       // e.g., INFO
	Tag   string       // e.g., [INFO]
	Style *color.Color // default color/style for this kind
}

var kinds = map[Kind]kindMeta{
	Debug:   {"DEBUG", "[DEBUG]", color.New(color.FgHiBlack)},
	Info:    {"INFO", "[INFO]", color.New(color.FgHiCyan)},
	Warn:    {"WARN", "[WARN]", color.New(color.FgHiYellow)},
	Error:   {"ERROR", "[ERROR]", color.New(color.FgHiRed, color.Bold)},
	OK:      {"OKAY", "[OKAY]", color.New(color.FgHiGreen, color.Bold)},
	Fail:    {"FAIL", "[FAIL]", color.New(color.FgHiRed, color.Bold)},
	Generic: {"", "", color.New(color.Reset)},
}

// --- Functional options -------------------------------------------------------

type cfg struct {
	writer io.Writer
	style  *color.Color
	prefix string // when set, printed before message
}

type Option func(*cfg)

func WithWriter(w io.Writer) Option { return func(c *cfg) { c.writer = w } }
func WithPrefix(p string) Option    { return func(c *cfg) { c.prefix = p } }
func WithColorAttrs(a ...color.Attribute) Option {
	return func(c *cfg) { c.style = color.New(a...) }
}
func WithColorStyle(col *color.Color) Option { return func(c *cfg) { c.style = col } }

// --- Core formatters ----------------------------------------------------------

// Print prints a custom message without the QSHARE proto prefix,
// but still allows color/formatting and custom writers.
// Usage:
//
//	Print("hello %s", "world")
//	Print("custom", WithColorAttrs(color.FgHiMagenta, color.Bold))
func Print(format string, args ...any) {
	basePrint(false, format, args...)
}

// Out prints a message with the QSHARE proto prefix by default.
// Override prefix with WithPrefix("") or another string if needed.
// Usage:
//
//	Out("upload complete: %s", id, WithColorAttrs(color.FgHiWhite, color.Bold))
//	Out("no color just prefix")
func Out(format string, args ...any) {
	basePrint(true, format, args...)
}

// Status prints a standardized status line with default styling for the Kind,
// plus the QSHARE proto prefix and a bracketed tag (e.g. [INFO]).
// Usage:
//
//	Status(Info, "listening on %s", addr)
//	Status(Warn, "retrying in %ds", backoff)
//	Status(Error, "failed: %v", err)
func Status(k Kind, format string, args ...any) {
	meta, ok := kinds[k]
	if !ok {
		meta = kinds[Generic]
	}
	// Build: QSHARE://[TAG] message
	prefix := AppProto
	tag := meta.Tag
	msg := fmt.Sprintf(format, args...)

	line := msg
	if tag != "" {
		line = fmt.Sprintf("%s %s", tag, msg)
	}

	// Always write with prefix (AppProto).
	printLine(prefix, line, meta.Style, os.Stdout)
}

// --- Internals ---------------------------------------------------------------

func basePrint(withProto bool, format string, args ...any) {
	// Pull trailing options (if any)
	var opts []Option
	var fmtArgs []any

	// Allow: Print("foo %s", "bar", WithColorAttrs(...), WithWriter(...))
	// Detect Option by type-assertion.
	for i := range args {
		if opt, ok := args[i].(Option); ok {
			opts = append(opts, opt)
		} else {
			fmtArgs = append(fmtArgs, args[i])
		}
	}

	c := cfg{
		writer: os.Stdout,
		style:  color.New(color.Reset),
		prefix: "",
	}

	for _, o := range opts {
		o(&c)
	}

	if withProto && c.prefix == "" {
		c.prefix = AppProto
	}

	msg := fmt.Sprintf(format, fmtArgs...)
	printLine(c.prefix, msg, c.style, c.writer)
}

func printLine(prefix, msg string, style *color.Color, w io.Writer) {
	if prefix != "" {
		// prefix is not styled; style just the message (common practice)
		fmt.Fprint(w, prefix, " ")
	}
	// Style applies only to message content
	_, _ = style.Fprintf(w, "%s\n", msg)
}

// --------------------------- Options & Config --------------------------------

type TitleOption func(*titleCfg)

// Alignment enums.
type AlignH int
type AlignV int

const (
	AlignLeft AlignH = iota
	AlignCenter
	AlignRight
)
const (
	AlignTop    AlignV = iota
	AlignMiddle        // synonym for center vertically
	AlignBottom
)

// borderChars holds the glyphs needed to render a box and potential internal
// joins. Not every rune is currently consumed by Title, but exposing them
// allows future layout features (table rows, separators, etc.).
//
// Fields:
//
//	Top / Bottom / Left / Right: edge line runes
//	TL / TR / BL / BR: corners
//	TeeR / TeeL / TeeD / TeeU: T intersections (stem points inward)
//	Cross: full 4-way junction
//	TransTeeR / L / D / U: transitional T intersections (e.g. double vertical
//	  to single horizontal). Only populated for DoubleBorder.
type borderChars struct {
	Top, Bottom, Left, Right rune
	TL, TR, BL, BR           rune
	TeeR, TeeL, TeeD, TeeU   rune
	Cross                    rune
	TransTeeR, TransTeeL     rune
	TransTeeD, TransTeeU     rune
}

// Predefined border styles.
var (
	DoubleBorder = borderChars{
		Top: '═', Bottom: '═', Left: '║', Right: '║',
		TL: '╔', TR: '╗', BL: '╚', BR: '╝',
		TeeR: '╣', TeeL: '╠', TeeD: '╩', TeeU: '╦', Cross: '╬',
		TransTeeR: '╢', TransTeeL: '╟', TransTeeD: '╧', TransTeeU: '╤',
	}
	SingleBorder = borderChars{
		Top: '─', Bottom: '─', Left: '│', Right: '│',
		TL: '┌', TR: '┐', BL: '└', BR: '┘',
		TeeR: '┤', TeeL: '├', TeeD: '┴', TeeU: '┬', Cross: '┼',
	}
	ThickBorder = borderChars{
		Top: '━', Bottom: '━', Left: '┃', Right: '┃',
		TL: '┏', TR: '┓', BL: '┗', BR: '┛',
		TeeR: '┫', TeeL: '┣', TeeD: '┻', TeeU: '┳', Cross: '╋',
	}
)

// titleCfg captures all configurable rendering properties.
type titleCfg struct {
	writer        io.Writer
	border        borderChars
	fills         []rune
	fillChar      rune
	fillSize      int
	fillInwards   bool
	outerPad      int // blank space around entire box
	borderFillPad int // blank ring(s) between border and first fill ring
	animate       bool
	animDelay     time.Duration
	freeze        bool
	helpMsg       string

	// sizing
	autoSize  bool
	boxWidth  int
	boxHeight int
	textPadX  int
	textPadY  int

	// alignment
	alignH AlignH
	alignV AlignV

	// styles
	borderCol *color.Color
	fillCol   *color.Color
	text      *color.Color

	// centerBox toggles centering of the full box within the terminal window.
	centerBox bool
}

func defaultTitleCfg() titleCfg {
	return titleCfg{
		writer:        os.Stdout,
		border:        DoubleBorder,
		fills:         nil, // default: no fill rings
		fillChar:      ' ',
		fillSize:      0,
		fillInwards:   true,
		outerPad:      0,
		borderFillPad: 0,
		autoSize:      true,
		// Padding between text and border (horizontal & vertical = 5 as requested default)
		textPadX:  5,
		textPadY:  5,
		alignH:    AlignCenter,
		alignV:    AlignMiddle,
		animate:   true,
		animDelay: 10 * time.Millisecond,
		freeze:    false,
		helpMsg:   "",
		borderCol: color.New(color.FgHiGreen),
		fillCol:   color.New(color.FgGreen),
		text:      color.New(color.FgHiGreen, color.Bold),
		centerBox: true,
	}
}

// ringFills returns the slice of fill runes (respecting FillInwards) used for rings.
func (c titleCfg) ringFills() []rune {
	if len(c.fills) > 0 {
		if c.fillInwards {
			rev := make([]rune, len(c.fills))
			for i := range c.fills {
				rev[i] = c.fills[len(c.fills)-1-i]
			}
			return rev
		}
		return c.fills
	}
	if c.fillSize <= 0 {
		return nil
	}
	out := make([]rune, c.fillSize)
	for i := range out {
		out[i] = c.fillChar
	}
	return out
}

func (c titleCfg) numRings() int { return len(c.ringFills()) }

// --------------------------- Options & Config --------------------------------

// Writer directs all output to w (defaults to Stdout).
func Writer(w io.Writer) TitleOption { return func(c *titleCfg) { c.writer = w } }

// Border sets the border character set.
func Border(b borderChars) TitleOption { return func(c *titleCfg) { c.border = b } }

// Fills sets the ring fill characters (outermost first unless FillInwards is true).
func Fills(rs ...rune) TitleOption { return func(c *titleCfg) { c.fills = append([]rune{}, rs...) } }

// FillInwards reverses the visual order so rings appear to “flow” inward.
func FillInwards(v bool) TitleOption { return func(c *titleCfg) { c.fillInwards = v } }

// FillCharSize uses a single character repeated for N rings (used only if Fills is empty).
func FillCharSize(ch rune, size int) TitleOption {
	return func(c *titleCfg) { c.fillChar, c.fillSize = ch, size }
}

// OuterPad adds empty rows/cols around the entire box.
func OuterPad(n int) TitleOption { return func(c *titleCfg) { c.outerPad = maxNum(0, n) } }

// BorderFillPad leaves N blank ring layers between the border and first fill ring.
func BorderFillPad(n int) TitleOption { return func(c *titleCfg) { c.borderFillPad = maxNum(0, n) } }

// Colors lets you override styles.
func Colors(border, fill, text *color.Color) TitleOption {
	return func(c *titleCfg) {
		if border != nil {
			c.borderCol = border
		}
		if fill != nil {
			c.fillCol = fill
		}
		if text != nil {
			c.text = text
		}
	}
}

// AnimateRings toggles ring animation and sets per-frame delay.
func AnimateRings(delay time.Duration) TitleOption {
	return func(c *titleCfg) { c.animate, c.animDelay = true, delay }
}

// NoAnimation disables the ring animation.
func NoAnimation() TitleOption { return func(c *titleCfg) { c.animate = false } }

// Freeze waits for Enter after rendering (useful for splash screens).
func Freeze() TitleOption { return func(c *titleCfg) { c.freeze = true } }

// FreezeWithMessage waits for Enter and prints a custom message below the box.
func FreezeWithMessage(msg string) TitleOption {
	return func(c *titleCfg) { c.freeze, c.helpMsg = true, msg }
}

// Align sets horizontal & vertical alignment of text within the content area.
func Align(h AlignH, v AlignV) TitleOption { return func(c *titleCfg) { c.alignH, c.alignV = h, v } }

// TextPadding sets horizontal & vertical padding (spaces) between text and its surrounding ring/border.
func TextPadding(x, y int) TitleOption {
	return func(c *titleCfg) {
		if x >= 0 {
			c.textPadX = x
		}
		if y >= 0 {
			c.textPadY = y
		}
	}
}

// AutoSize toggles automatic size calculation based on text + padding.
func AutoSize(v bool) TitleOption { return func(c *titleCfg) { c.autoSize = v } }

// BoxSize explicitly sets the box dimensions (outer width/height excluding terminal clearing). Overrides auto size for that dimension when >0.
func BoxSize(w, h int) TitleOption { return func(c *titleCfg) { c.boxWidth, c.boxHeight = w, h } }

// CenterBox toggles centering of the full box within the terminal window.
func CenterBox(v bool) TitleOption { return func(c *titleCfg) { c.centerBox = v } }

// MatrixTheme convenience option.
func MatrixTheme() TitleOption {
	return func(c *titleCfg) {
		c.borderCol = color.New(color.FgHiGreen)
		c.fillCol = color.New(color.FgGreen)
		c.text = color.New(color.FgHiGreen, color.Bold)
		c.fills = []rune{'⯁', '▒', '▓'}
		c.fillInwards = true
		c.animate = true
	}
}

// --------------------------- Drawing -----------------------------------------

// computeAutoBoxSize derives the full outer box dimensions including:
//
//	outer padding + border + optional blank ring gap + fill rings + text padding + text.
//
// Geometry (horizontal):
//
//	width = 2*outerPad + 2 /*border*/ + 2*(borderFillPad + fillRings) + 2*textPadX + maxLineLen
//
// Vertical analogous using number of lines.
func computeAutoBoxSize(cfg *titleCfg, lines []string) (int, int) {
	maxLine := 0
	for _, ln := range lines {
		if l := visibleLen(ln); l > maxLine {
			maxLine = l
		}
	}
	fillRings := cfg.numRings()
	ringsEffective := cfg.borderFillPad + fillRings

	textW := maxLine
	textH := len(lines)

	innerContentW := 2 /*border*/ + 2*ringsEffective + 2*cfg.textPadX + textW
	innerContentH := 2 /*border*/ + 2*ringsEffective + 2*cfg.textPadY + textH

	width := innerContentW + 2*cfg.outerPad
	height := innerContentH + 2*cfg.outerPad

	if cfg.boxWidth > 0 && cfg.boxWidth > width {
		width = cfg.boxWidth
	}
	if cfg.boxHeight > 0 && cfg.boxHeight > height {
		height = cfg.boxHeight
	}
	return width, height
}

// prepareLinesForBox truncates lines & drops excess that can't fit inside the
// computed box (after applying width/height caps). Only truncates after sizing.
func prepareLinesForBox(cfg *titleCfg, lines []string, boxW, boxH int) []string {
	fillRings := cfg.numRings()
	ringsEffective := cfg.borderFillPad + fillRings
	innerW := boxW - 2*cfg.outerPad
	innerH := boxH - 2*cfg.outerPad
	// Remove border & rings & text padding to obtain usable text rectangle.
	usableW := innerW - 2 - 2*ringsEffective - 2*cfg.textPadX
	usableH := innerH - 2 - 2*ringsEffective - 2*cfg.textPadY
	if usableW < 1 || usableH < 1 {
		return []string{}
	}
	if len(lines) > usableH {
		lines = lines[:usableH]
	}
	res := make([]string, len(lines))
	for i, ln := range lines {
		if visibleLen(ln) > usableW {
			ln = truncateVisiblePreserveANSI(ln, usableW)
		}
		res[i] = ln
	}
	return res
}

func drawFrame(cfg titleCfg, width, height int, lines []string, activeFillRings int, offsetX, offsetY int) {
	padCols := cfg.outerPad
	padRows := cfg.outerPad
	innerW := width - padCols*2
	innerH := height - padRows*2
	fills := cfg.ringFills()
	fillRings := len(fills)
	ringsEffective := cfg.borderFillPad + fillRings
	textW := innerW - 2 - 2*ringsEffective
	textH := innerH - 2 - 2*ringsEffective
	if textW < 0 {
		textW = 0
	}
	if textH < 0 {
		textH = 0
	}

	fmt.Fprint(cfg.writer, "\x1b[H")
	for i := 0; i < offsetY; i++ {
		fmt.Fprint(cfg.writer, "\n")
	}

	// Top outer vertical padding
	for r := 0; r < padRows; r++ {
		if offsetX > 0 {
			fmt.Fprint(cfg.writer, spaces(offsetX))
		}
		fmt.Fprint(cfg.writer, spaces(width), "\n")
	}

	for y := 0; y < innerH; y++ {
		if offsetX > 0 {
			fmt.Fprint(cfg.writer, spaces(offsetX))
		}
		if padCols > 0 {
			fmt.Fprint(cfg.writer, spaces(padCols))
		}
		for x := 0; x < innerW; x++ {
			dx := minNum(x, innerW-x-1)
			dy := minNum(y, innerH-y-1)
			ring := minNum(dx, dy)
			if ring == 0 {
				// Border region
				ch := cfg.border.Top
				switch {
				case y == 0 && x == 0:
					ch = cfg.border.TL
				case y == 0 && x == innerW-1:
					ch = cfg.border.TR
				case y == innerH-1 && x == 0:
					ch = cfg.border.BL
				case y == innerH-1 && x == innerW-1:
					ch = cfg.border.BR
				case y == 0:
					ch = cfg.border.Top
				case y == innerH-1:
					ch = cfg.border.Bottom
				case x == 0:
					ch = cfg.border.Left
				case x == innerW-1:
					ch = cfg.border.Right
				}
				cfg.borderCol.Fprintf(cfg.writer, "%c", ch)
				continue
			}
			ringDepth := ring - 1
			if ringDepth < cfg.borderFillPad {
				fmt.Fprint(cfg.writer, " ")
				continue
			}
			fillIndex := ringDepth - cfg.borderFillPad
			if fillIndex >= 0 && fillIndex < activeFillRings && fillIndex < fillRings {
				cfg.fillCol.Fprintf(cfg.writer, "%c", fills[minNum(fillIndex, fillRings-1)])
				continue
			}
			// Text region test
			textOffset := 1 + ringsEffective
			textY := y - textOffset
			textX := x - textOffset
			if textY >= 0 && textY < textH && textX >= 0 && textX < textW {
				usableW := textW - 2*cfg.textPadX
				usableH := textH - 2*cfg.textPadY
				inAreaY := textY - cfg.textPadY
				if usableW > 0 && usableH > 0 && inAreaY >= 0 && inAreaY < usableH {
					contentLines := len(lines)
					startY := 0
					switch cfg.alignV {
					case AlignTop:
						startY = 0
					case AlignMiddle:
						if contentLines < usableH {
							startY = (usableH - contentLines) / 2
						}
					case AlignBottom:
						if contentLines < usableH {
							startY = usableH - contentLines
						}
					}
					lineIdx := inAreaY - startY
					if lineIdx >= 0 && lineIdx < contentLines {
						line := lines[lineIdx]
						lineLen := visibleLen(line)
						if lineLen > usableW {
							line = truncateVisiblePreserveANSI(line, usableW)
							lineLen = usableW
						}
						inAreaX := textX - cfg.textPadX
						if inAreaX >= 0 && inAreaX < usableW {
							startX := 0
							switch cfg.alignH {
							case AlignLeft:
								startX = 0
							case AlignCenter:
								if lineLen < usableW {
									startX = (usableW - lineLen) / 2
								}
							case AlignRight:
								if lineLen < usableW {
									startX = usableW - lineLen
								}
							}
							if inAreaX >= startX && inAreaX < startX+lineLen {
								r := runeAtVisiblePreserveANSI(line, inAreaX-startX)
								cfg.text.Fprintf(cfg.writer, "%c", r)
								continue
							}
						}
					}
				}
			}
			fmt.Fprint(cfg.writer, " ")
		}
		if padCols > 0 {
			fmt.Fprint(cfg.writer, spaces(padCols))
		}
		fmt.Fprint(cfg.writer, "\n")
	}

	for r := 0; r < padRows; r++ {
		if offsetX > 0 {
			fmt.Fprint(cfg.writer, spaces(offsetX))
		}
		fmt.Fprint(cfg.writer, spaces(width), "\n")
	}
}

// --------------------------- Helpers -----------------------------------------

func detectSize(w io.Writer) (int, int) {
	// Attempt FD from writer if it's *os.File
	if f, ok := w.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		cw, ch, err := term.GetSize(int(f.Fd()))
		if err == nil && cw > 0 && ch > 0 {
			return cw, ch
		}
	}
	// Fallback to stdout
	if term.IsTerminal(int(os.Stdout.Fd())) {
		cw, ch, err := term.GetSize(int(os.Stdout.Fd()))
		if err == nil && cw > 0 && ch > 0 {
			return cw, ch
		}
	}
	// Safe defaults
	return 80, 24
}

func centerVert(lines []string, h int) []string {
	if len(lines) > h {
		return append([]string{}, lines[:h]...)
	}
	out := make([]string, 0, h)
	topBlank := (h - len(lines)) / 2
	for i := 0; i < topBlank; i++ {
		out = append(out, "")
	}
	out = append(out, lines...)
	for len(out) < h {
		out = append(out, "")
	}
	return out
}

func spaces(n int) string {
	if n <= 0 {
		return ""
	}
	b := make([]byte, n)
	for i := range b {
		b[i] = ' '
	}
	return string(b)
}

func minNum(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func maxNum(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// ANSI-aware helpers
var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func visibleLen(s string) int {
	return len([]rune(ansiRe.ReplaceAllString(s, "")))
}

func truncateVisible(s string, width int) string {
	// naive but safe: remove ANSI, truncate, then lose styling; for title text you likely pass styled=plain
	rs := []rune(ansiRe.ReplaceAllString(s, ""))
	if len(rs) <= width {
		return string(rs)
	}
	return string(rs[:width])
}

// Enhanced ANSI-aware truncation preserving existing escape sequences.
func truncateVisiblePreserveANSI(s string, width int) string {
	if width <= 0 {
		return ""
	}
	var b strings.Builder
	visible := 0
	for i := 0; i < len(s) && visible < width; {
		// ANSI CSI sequence: ESC [ ... final byte in @-~ range
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && ((s[j] >= '0' && s[j] <= '9') || s[j] == ';') {
				j++
			}
			if j < len(s) {
				j++
			} // include final command char like 'm'
			b.WriteString(s[i:j])
			i = j
			continue
		}
		r, sz := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && sz == 1 { // invalid, skip
			i++
			continue
		}
		b.WriteRune(r)
		visible++
		i += sz
	}
	return b.String()
}

// runeAtVisiblePreserveANSI returns the rune at visible column idx ignoring ANSI sequences.
func runeAtVisiblePreserveANSI(s string, idx int) rune {
	visible := 0
	inEsc := false
	for _, r := range s {
		if inEsc {
			if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
				inEsc = false
			}
			continue
		}
		if r == '\x1b' {
			inEsc = true
			continue
		}
		if visible == idx {
			return r
		}
		visible++
	}
	return ' '
}

// -------------- Context-aware logging & multi-status helpers -----------------

// Context keys (unexported) for common metadata.
type ctxKey string

const (
	ctxReqID ctxKey = "reqID"
	ctxUser  ctxKey = "user"
)

// WithRequestID stores a request/correlation id into a context.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxReqID, id)
}

// WithUser stores user identity into context.
func WithUser(ctx context.Context, user string) context.Context {
	return context.WithValue(ctx, ctxUser, user)
}

// StatusCtx prints a status line augmented by context metadata if present.
func StatusCtx(ctx context.Context, k Kind, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if v := ctx.Value(ctxReqID); v != nil {
		msg = fmt.Sprintf("%s req=%v", msg, v)
	}
	if v := ctx.Value(ctxUser); v != nil {
		msg = fmt.Sprintf("%s user=%v", msg, v)
	}
	Status(k, "%s", msg)
}

// StatusMulti allows merging multiple kinds producing composite tag set like [INFO][WARN] message.
func StatusMulti(kindsList []Kind, format string, args ...any) {
	if len(kindsList) == 0 {
		Status(Generic, format, args...)
		return
	}
	msg := fmt.Sprintf(format, args...)
	builder := strings.Builder{}
	style := color.New()
	for i, k := range kindsList {
		meta, ok := kinds[k]
		if !ok {
			meta = kinds[Generic]
		}
		builder.WriteString(meta.Tag)
		if i == 0 {
			style = meta.Style
		}
	}
	printLine(AppProto, fmt.Sprintf("%s %s", builder.String(), msg), style, os.Stdout)
}

// ---------------- Additional Border / Box Styles (merged from cli.go) -------

// BoxStyle enumerates decorative box styles for PrintAdvanced / PrintBox.
type BoxStyle int

const (
	BoxNone BoxStyle = iota
	BoxSingle
	BoxDouble
	BoxRound
	BoxThick
)

// RoundBorder adds rounded corner variant.
var RoundBorder = borderChars{ // matches TS round style
	Top: '─', Bottom: '─', Left: '│', Right: '│',
	TL: '╭', TR: '╮', BL: '╰', BR: '╯',
	TeeR: '┤', TeeL: '├', TeeD: '┴', TeeU: '┬', Cross: '┼',
}

// borderForStyle maps BoxStyle to border characters.
func borderForStyle(bs BoxStyle) borderChars {
	switch bs {
	case BoxSingle:
		return SingleBorder
	case BoxDouble:
		return DoubleBorder
	case BoxRound:
		return RoundBorder
	case BoxThick:
		return ThickBorder
	default:
		return borderChars{}
	}
}

// ---------------- Advanced Printing (consolidated) --------------------------

// AlignMode for non-box text alignment.
type AlignMode int

const (
	AlignNone AlignMode = iota
	AlignCenterText
	AlignRightText
)

// AdvPrintOptions config for PrintAdvanced.
type AdvPrintOptions struct {
	Color     *color.Color
	Prefix    string
	Suffix    string
	Indent    int
	PreLines  int
	PostLines int
	Box       BoxStyle
	BoxTitle  string
	Align     AlignMode // only when BoxNone
	Action    func()
}

// AdvPrintOption functional option.
type AdvPrintOption func(*AdvPrintOptions)

// Option builders.
func AdvColor(c *color.Color) AdvPrintOption { return func(o *AdvPrintOptions) { o.Color = c } }
func AdvPrefix(p string) AdvPrintOption      { return func(o *AdvPrintOptions) { o.Prefix = p } }
func AdvSuffix(s string) AdvPrintOption      { return func(o *AdvPrintOptions) { o.Suffix = s } }
func AdvIndent(n int) AdvPrintOption {
	return func(o *AdvPrintOptions) {
		if n > 0 {
			o.Indent = n
		}
	}
}
func AdvPreLines(n int) AdvPrintOption {
	return func(o *AdvPrintOptions) {
		if n > 0 {
			o.PreLines = n
		}
	}
}
func AdvPostLines(n int) AdvPrintOption {
	return func(o *AdvPrintOptions) {
		if n > 0 {
			o.PostLines = n
		}
	}
}
func AdvBox(bs BoxStyle) AdvPrintOption   { return func(o *AdvPrintOptions) { o.Box = bs } }
func AdvBoxTitle(t string) AdvPrintOption { return func(o *AdvPrintOptions) { o.BoxTitle = t } }
func AdvCenter() AdvPrintOption           { return func(o *AdvPrintOptions) { o.Align = AlignCenterText } }
func AdvRight() AdvPrintOption            { return func(o *AdvPrintOptions) { o.Align = AlignRightText } }
func AdvAction(fn func()) AdvPrintOption  { return func(o *AdvPrintOptions) { o.Action = fn } }

// PrintAdvanced is the consolidated rich printing function (formerly PrintEx).
// It supports map / slice / string inputs, optional box rendering, alignment,
// prefix/suffix, indentation, and pre/post blank lines. It preserves existing
// simple Print / Out / Status APIs for lightweight usage.
func PrintAdvanced(message any, opts ...AdvPrintOption) {
	op := AdvPrintOptions{}
	for _, f := range opts {
		f(&op)
	}

	lines := advMaterializeLines(message)

	if op.Prefix != "" && len(lines) > 0 {
		lines[0] = op.Prefix + " " + lines[0]
	}
	if op.Suffix != "" && len(lines) > 0 {
		lines[len(lines)-1] = lines[len(lines)-1] + " " + op.Suffix
	}

	if op.Color != nil {
		for i := range lines {
			lines[i] = op.Color.Sprint(lines[i])
		}
	}

	// Box rendering
	if op.Box != BoxNone {
		lines = buildBoxLines(lines, op)
	} else if op.BoxTitle != "" { // title-only underline style
		titleStyled := color.New(color.Bold, color.Underline).Sprint(op.BoxTitle)
		lines = append([]string{titleStyled}, lines...)
	}

	// Alignment (only when not boxed)
	if op.Box == BoxNone && op.Align != AlignNone {
		w, _ := detectSize(os.Stdout)
		for i, l := range lines {
			pl := visibleLen(l)
			if pl >= w {
				continue
			}
			pad := w - pl
			switch op.Align {
			case AlignCenterText:
				left := pad / 2
				lines[i] = spaces(left) + l
			case AlignRightText:
				lines[i] = spaces(pad) + l
			}
		}
	}

	// Indent
	if op.Indent > 0 {
		ind := spaces(op.Indent)
		for i := range lines {
			lines[i] = ind + lines[i]
		}
	}

	for i := 0; i < op.PreLines; i++ {
		fmt.Println()
	}
	for _, l := range lines {
		fmt.Println(l)
	}
	for i := 0; i < op.PostLines; i++ {
		fmt.Println()
	}

	if op.Action != nil {
		op.Action()
	}
}

// Backwards compatibility alias (can be removed later).
func PrintEx(message any, opts ...AdvPrintOption) { PrintAdvanced(message, opts...) }

// advMaterializeLines normalizes supported input types to []string.
func advMaterializeLines(message any) []string {
	switch v := message.(type) {
	case nil:
		return []string{""}
	case string:
		return strings.Split(v, "\n")
	case []string:
		out := make([]string, len(v))
		copy(out, v)
		return out
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		bold := color.New(color.Bold)
		out := make([]string, 0, len(keys))
		for _, k := range keys {
			out = append(out, fmt.Sprintf("%s: %v", bold.Sprint(k), v[k]))
		}
		return out
	default:
		return []string{fmt.Sprint(v)}
	}
}

// buildBoxLines constructs a bordered box with optional title.
func buildBoxLines(lines []string, op AdvPrintOptions) []string {
	b := borderForStyle(op.Box)
	plainWidths := make([]int, len(lines))
	maxW := 0
	for i, l := range lines {
		w := visibleLen(l)
		plainWidths[i] = w
		if w > maxW {
			maxW = w
		}
	}
	var titleStyled string
	var titleLen int
	if op.BoxTitle != "" {
		titleStyled = " " + color.New(color.Bold).Sprint(op.BoxTitle) + " "
		titleLen = visibleLen(titleStyled)
		if titleLen-2 > maxW {
			maxW = titleLen - 2
		}
	}
	var top string
	if op.BoxTitle != "" {
		pad := maxW - (titleLen - 2)
		if pad < 0 {
			pad = 0
		}
		top = fmt.Sprintf("%c%s%s%c", b.TL, titleStyled, strings.Repeat(string(b.Top), pad), b.TR)
	} else {
		top = fmt.Sprintf("%c%s%c", b.TL, strings.Repeat(string(b.Top), maxW+2), b.TR)
	}
	bottom := fmt.Sprintf("%c%s%c", b.BL, strings.Repeat(string(b.Bottom), maxW+2), b.BR)
	boxed := make([]string, 0, len(lines)+2)
	boxed = append(boxed, top)
	for i, l := range lines {
		pad := maxW - plainWidths[i]
		if pad < 0 {
			pad = 0
		}
		boxed = append(boxed, fmt.Sprintf("%c %s%s %c", b.Left, l, spaces(pad), b.Right))
	}
	boxed = append(boxed, bottom)
	return boxed
}

// Convenience wrappers (descriptive short names) ----------------------------
var (
	colInfo    = color.New(color.FgCyan)
	colWarn    = color.New(color.FgYellow)
	colErr     = color.New(color.FgRed)
	colOK      = color.New(color.FgGreen)
	colDetail  = color.New(color.FgCyan)
	colTitleBG = color.New(color.FgWhite, color.BgBlue, color.Bold)
	colAlertBG = color.New(color.FgRed, color.BgWhite, color.Bold)
	colSubtle  = color.New(color.Faint)
	colHeader  = color.New(color.Bold, color.Underline)
)

func PrintOK(msg string)          { Status(OK, "%s", msg) }
func PrintFail(msg string)        { Status(Fail, "%s", msg) }
func PrintWarn(msg string)        { Status(Warn, "%s", msg) }
func PrintInfo(msg string)        { Status(Info, "%s", msg) }
func PrintError(msg string)       { Status(Error, "%s", msg) }
func PrintDetail(msg string)      { PrintAdvanced(msg, AdvColor(colDetail), AdvIndent(2)) }
func PrintHeader(msg string)      { PrintAdvanced(msg, AdvColor(colHeader)) }
func PrintSubtle(msg string)      { PrintAdvanced(msg, AdvColor(colSubtle)) }
func PrintTitleBanner(msg string) { PrintAdvanced(" "+msg+" ", AdvColor(colTitleBG), AdvPostLines(1)) }
func PrintAlert(msg string) {
	Separator(0, '─')
	PrintAdvanced(" "+msg+" ", AdvColor(colAlertBG), AdvCenter(), AdvPreLines(1), AdvPostLines(1))
	Separator(0, '─')
}
func PrintDebug(msg string) {
	if os.Getenv("DEBUG") != "" {
		PrintAdvanced(msg, AdvColor(color.New(color.FgMagenta)), AdvPrefix("DEBUG:"))
	}
}

// Structured helpers ---------------------------------------------------------

func PrintBox(message any, title string, style BoxStyle) {
	PrintAdvanced(message, AdvBox(style), AdvBoxTitle(title))
}

func PrintKeyValues(title string, data [][2]string) {
	if len(data) == 0 {
		return
	}
	maxKey := 0
	for _, kv := range data {
		if len(kv[0]) > maxKey {
			maxKey = len(kv[0])
		}
	}
	bold := color.New(color.Bold)
	lines := make([]string, len(data))
	for i, kv := range data {
		key := kv[0]
		padKey := key + spaces(maxKey-len(key))
		line := fmt.Sprintf("%s: %s", bold.Sprint(padKey), kv[1])
		lines[i] = line
	}
	PrintAdvanced(lines, AdvBox(BoxSingle), AdvBoxTitle(title))
}

func PrintStripedKeyValues(title string, data [][2]string) {
	if len(data) == 0 {
		return
	}
	maxKey := 0
	for _, kv := range data {
		if len(kv[0]) > maxKey {
			maxKey = len(kv[0])
		}
	}
	bold := color.New(color.Bold)
	lines := make([]string, len(data))
	for i, kv := range data {
		key := kv[0]
		padKey := key + spaces(maxKey-len(key))
		cell := fmt.Sprintf(" %s: %s ", bold.Sprint(padKey), kv[1])
		if i%2 == 0 {
			lines[i] = color.New(color.BgBlack).Sprint(cell)
		} else {
			lines[i] = color.New(color.BgWhite, color.FgBlack).Sprint(cell)
		}
	}
	PrintAdvanced(lines, AdvBoxTitle(title))
}

func PrintTable(title string, data [][]string) {
	if len(data) == 0 {
		return
	}
	cols := len(data[0])
	widths := make([]int, cols)
	for _, row := range data {
		for c, cell := range row {
			if l := visibleLen(cell); l > widths[c] {
				widths[c] = l
			}
		}
	}
	rows := make([]string, 0, len(data)+1)
	for i, row := range data {
		cells := make([]string, cols)
		for c, cell := range row {
			cells[c] = cell + spaces(widths[c]-visibleLen(cell))
		}
		line := strings.Join(cells, " | ")
		rows = append(rows, line)
		if i == 0 { // header underline
			sepParts := make([]string, cols)
			for c := range widths {
				sepParts[c] = strings.Repeat("-", widths[c])
			}
			rows = append(rows, strings.Join(sepParts, "-|-"))
		}
	}
	PrintAdvanced(rows, AdvBox(BoxSingle), AdvBoxTitle(title))
}

func PrintList(title string, items []string) {
	lines := make([]string, len(items))
	for i, it := range items {
		lines[i] = "• " + it
	}
	PrintAdvanced(lines, AdvBox(BoxSingle), AdvBoxTitle(title))
}

// Separator draws horizontal rule across provided length (or full width when 0).
func Separator(length int, ch rune) {
	if length <= 0 {
		w, _ := detectSize(os.Stdout)
		length = w
	}
	if ch == 0 {
		ch = '─'
	}
	fmt.Println(strings.Repeat(string(ch), length))
}

func HR() { Separator(0, '─') }

// Full-width colored line
func PrintFullWidthLine(message string) {
	w, _ := detectSize(os.Stdout)
	pl := visibleLen(message)
	if pl < w {
		message += spaces(w - pl)
	}
	PrintAdvanced(message, AdvColor(color.New(color.FgBlack, color.BgWhite)))
}

func PrintCenter(message string) { PrintAdvanced(message, AdvCenter()) }
func PrintRight(message string)  { PrintAdvanced(message, AdvRight()) }

func Pause(prompt string) {
	if prompt == "" {
		prompt = "Press Enter to continue..."
	}
	fmt.Print(prompt)
	_, _ = fmt.Scanln()
}

// DemoAll showcases major features.
func DemoAll() {
	PrintTitleBanner("Welcome to the Consolidated Demo")
	PrintSubtle("Demonstrating unified advanced printing + status logging")
	HR()
	PrintHeader("Status Kinds")
	PrintInfo("Server listening on :8080")
	PrintWarn("Cache nearing capacity")
	PrintOK("Background sync complete")
	PrintFail("Upload failed (network error)")
	PrintDetail("Detailed indented diagnostic message")
	HR()
	PrintHeader("Box & Table")
	PrintBox([]string{"Line A", "Line B", "Line C"}, "Sample Box", BoxDouble)
	PrintTable("Users", [][]string{{"ID", "Name", "Role"}, {"1", "Alice", "admin"}, {"2", "Bob", "user"}})
	PrintKeyValues("Config", [][2]string{{"Env", "dev"}, {"LogLevel", "debug"}, {"Region", "us-east"}})
	PrintList("Features", []string{"Unified printing", "Advanced boxes", "ANSI safe truncation"})
	HR()
	PrintHeader("Alignment & Full Width")
	PrintFullWidthLine("This is a padded full width banner")
	PrintCenter("Centered line")
	PrintRight("Right aligned line")
	HR()
	PrintAlert("High priority alert inside separators")
	PrintDebug("Visible only when DEBUG set")
}
