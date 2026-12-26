package sheet

import (
	"strings"

	"github.com/xuri/excelize/v2"

	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

type Table struct {
	Name string
	Head []string
	Rows [][]any
}

func File(name string, tables ...Table) (web.File, error) {
	f := excelize.NewFile()
	defer f.Close()
	bold, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		return web.File{}, err
	}
	for i, t := range tables {
		if i == 0 {
			err = f.SetSheetName("Sheet1", t.Name)
		} else {
			_, err = f.NewSheet(t.Name)
		}
		if err != nil {
			return web.File{}, err
		}
		if err := write(f, t, bold); err != nil {
			return web.File{}, err
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return web.File{}, err
	}
	return web.File{Name: name, Type: contentType, Body: buf.Bytes()}, nil
}

func write(f *excelize.File, t Table, bold int) error {
	w, err := f.NewStreamWriter(t.Name)
	if err != nil {
		return err
	}
	if err := w.SetColWidth(1, max(len(t.Head), 1), 20); err != nil {
		return err
	}
	head := make([]any, len(t.Head))
	for i, title := range t.Head {
		head[i] = excelize.Cell{StyleID: bold, Value: title}
	}
	if err := w.SetRow("A1", head); err != nil {
		return err
	}
	for i, row := range t.Rows {
		cell, err := excelize.CoordinatesToCellName(1, i+2)
		if err != nil {
			return err
		}
		if err := w.SetRow(cell, safe(row)); err != nil {
			return err
		}
	}
	return w.Flush()
}

func safe(row []any) []any {
	out := make([]any, len(row))
	for i, v := range row {
		if s, ok := v.(string); ok && s != "" && strings.ContainsRune("=+-@", rune(s[0])) && len(s) > 1 {
			v = "'" + s
		}
		out[i] = v
	}
	return out
}
