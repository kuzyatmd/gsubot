package schedule

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

type mergeBox struct {
	r1, c1, r2, c2 int
}

type grid struct {
	rows   int
	cols   int
	values [][]string
	merges [][]mergeBox
}

func loadSheetGrid(f *excelize.File, sheet string) (*grid, error) {
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, err
	}
	maxCols := 0
	for _, row := range rows {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}
	merges, err := f.GetMergeCells(sheet)
	if err != nil {
		return nil, err
	}
	boxes := make([]mergeBox, 0, len(merges))
	for _, m := range merges {
		c1, r1, err1 := excelize.CellNameToCoordinates(m.GetStartAxis())
		c2, r2, err2 := excelize.CellNameToCoordinates(m.GetEndAxis())
		if err1 != nil || err2 != nil {
			continue
		}
		if r1 > r2 {
			r1, r2 = r2, r1
		}
		if c1 > c2 {
			c1, c2 = c2, c1
		}
		boxes = append(boxes, mergeBox{r1: r1, c1: c1, r2: r2, c2: c2})
		if r2 > len(rows) {
			// Keep dimensions large enough for trailing merged empties.
		}
		if c2 > maxCols {
			maxCols = c2
		}
	}
	maxRows := len(rows)
	for _, b := range boxes {
		if b.r2 > maxRows {
			maxRows = b.r2
		}
	}
	if maxRows == 0 || maxCols == 0 {
		return &grid{}, nil
	}

	g := &grid{
		rows:   maxRows,
		cols:   maxCols,
		values: make([][]string, maxRows+1),
		merges: make([][]mergeBox, maxRows+1),
	}
	for r := 1; r <= maxRows; r++ {
		g.values[r] = make([]string, maxCols+1)
		g.merges[r] = make([]mergeBox, maxCols+1)
		if r-1 < len(rows) {
			for c := 1; c <= maxCols && c-1 < len(rows[r-1]); c++ {
				g.values[r][c] = rows[r-1][c-1]
			}
		}
	}
	for _, b := range boxes {
		origin := ""
		if b.r1 <= maxRows && b.c1 <= maxCols {
			origin = g.values[b.r1][b.c1]
		}
		if origin == "" {
			axis, _ := excelize.CoordinatesToCellName(b.c1, b.r1)
			if v, err := f.GetCellValue(sheet, axis); err == nil {
				origin = v
			}
		}
		for r := b.r1; r <= b.r2 && r <= maxRows; r++ {
			for c := b.c1; c <= b.c2 && c <= maxCols; c++ {
				if g.values[r][c] == "" {
					g.values[r][c] = origin
				}
				g.merges[r][c] = b
			}
		}
	}
	return g, nil
}

func (g *grid) cell(r, c int) string {
	if g == nil || r < 1 || c < 1 || r > g.rows || c > g.cols {
		return ""
	}
	return g.values[r][c]
}

func (g *grid) mergeAt(r, c int) mergeBox {
	if g == nil || r < 1 || c < 1 || r > g.rows || c > g.cols {
		return mergeBox{r1: r, c1: c, r2: r, c2: c}
	}
	b := g.merges[r][c]
	if b.r1 == 0 {
		return mergeBox{r1: r, c1: c, r2: r, c2: c}
	}
	return b
}

func (g *grid) isMergeOrigin(r, c int) bool {
	b := g.mergeAt(r, c)
	return b.r1 == r && b.c1 == c
}

func cellName(col, row int) string {
	name, err := excelize.CoordinatesToCellName(col, row)
	if err != nil {
		return fmt.Sprintf("R%dC%d", row, col)
	}
	return name
}

func parseNumericish(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	if _, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64); err == nil {
		return s
	}
	return s
}
