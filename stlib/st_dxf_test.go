package st

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadDxfPreservesEmptyValueLines(t *testing.T) {
	dxf := "  0\r\nSECTION\r\n  2\r\nENTITIES\r\n" +
		"  0\r\nLINE\r\n  5\r\n3664\r\n  8\r\nCOLUMN201\r\n" +
		" 10\r\n0.0\r\n 20\r\n0.0\r\n 30\r\n0.0\r\n" +
		" 11\r\n3000.0\r\n 21\r\n0.0\r\n 31\r\n4000.0\r\n" +
		"1001\r\nACAD\r\n1000\r\nDSTYLE\r\n1002\r\n{\r\n1070\r\n     5\r\n" +
		"1000\r\n\r\n" +
		"1070\r\n    41\r\n1040\r\n2.0\r\n1002\r\n}\r\n" +
		"  0\r\nENDSEC\r\n" +
		"  0\r\nSECTION\r\n  2\r\nOBJECTS\r\n" +
		"  0\r\nDICTIONARY\r\n  5\r\n10\r\n300\r\n\r\n  3\r\nPINPIN\r\n350\r\n20\r\n" +
		"  0\r\nGROUP\r\n  5\r\n20\r\n300\r\n\r\n340\r\n3664\r\n" +
		"  0\r\nENDSEC\r\n  0\r\nEOF\r\n"

	path := filepath.Join(t.TempDir(), "xdata_empty.dxf")
	if err := os.WriteFile(path, []byte(dxf), 0644); err != nil {
		t.Fatal(err)
	}

	f := NewFrame()
	if err := f.ReadDxf(path, []float64{0, 0, 0}, 1e-3); err != nil {
		t.Fatalf("ReadDxf failed on DXF with empty value lines: %v", err)
	}
	if len(f.Nodes) != 2 || len(f.Elems) != 1 {
		t.Fatalf("got %d nodes, %d elems; want 2 nodes, 1 elem", len(f.Nodes), len(f.Elems))
	}
	for _, el := range f.Elems {
		if el.Etype != COLUMN || el.Sect.Num != 201 {
			t.Fatalf("got etype=%d sect=%d, want COLUMN(1) sect=201", el.Etype, el.Sect.Num)
		}
		if el.Bonds[4] != Pin || el.Bonds[5] != Pin || el.Bonds[10] != Pin || el.Bonds[11] != Pin {
			t.Fatalf("GROUP PINPIN bonds were not applied after empty value line: %v", el.Bonds)
		}
	}
}
