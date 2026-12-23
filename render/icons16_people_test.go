package render

import "testing"

func TestPeople16Icons(t *testing.T) {
	small := make(map[string]int, len(iconList))
	for _, ic := range iconList {
		small[ic.name] = len(ic.frames)
	}
	if len(people16List) != 16 {
		t.Errorf("%d icons, want 16", len(people16List))
	}
	seen := make(map[string]bool, len(people16List))
	for _, ic := range people16List {
		if seen[ic.name] {
			t.Errorf("%s is listed twice", ic.name)
		}
		seen[ic.name] = true
		n, ok := small[ic.name]
		if !ok {
			t.Errorf("%s has no 8x8 version", ic.name)
			continue
		}
		if (n > 1) != (len(ic.frames) > 1) {
			t.Errorf("%s: %d frames at 16x16, %d at 8x8; both or neither must move", ic.name, len(ic.frames), n)
		}
		if len(ic.frames) < 1 || len(ic.frames) > 4 {
			t.Errorf("%s: %d frames, want 1 to 4", ic.name, len(ic.frames))
		}
		for f, rows := range ic.frames {
			if f > 0 && rows == ic.frames[f-1] {
				t.Errorf("%s: frame %d repeats the one before it", ic.name, f)
			}
			lit := 0
			for y, row := range rows {
				if len(row) != 16 {
					t.Errorf("%s: frame %d row %d is %d wide, want 16", ic.name, f, y, len(row))
				}
				for x := range len(row) {
					if row[x] == '.' {
						continue
					}
					lit++
					if _, ok := iconPalette[row[x]]; !ok {
						t.Errorf("%s: frame %d row %d has %q, which is not in iconPalette", ic.name, f, y, row[x])
					}
				}
			}
			if lit == 0 {
				t.Errorf("%s: frame %d is empty", ic.name, f)
			}
		}
	}
}
