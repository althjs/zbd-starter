package holiday

import (
	"testing"
	"time"

	"zbd.kr/be/internal/jsx"
)

// 정책: 공휴일 = 코드 표 + 설정 COMMON.holydays, 같은 날은 설정이 이긴다 (2026-10-16)

func TestHolidayMergePolicy(t *testing.T) {
	defer SetExtra(nil)
	if Name("2026-10-09") != "한글날" || !Is("2026-12-25") || Is("2026-10-16") {
		t.Fatal("코드 표")
	}
	SetExtra([]any{
		jsx.Obj("ymd", "2026-10-16", "name", "임시공휴일"),
		jsx.Obj("ymd", "2026-10-09", "name", "한글날(설정)"),
		jsx.Obj("ymd", "2026/10/20", "name", "모양 틀림"),
		"문자열",
	})
	if Name("2026-10-16") != "임시공휴일" || Name("2026-10-09") != "한글날(설정)" {
		t.Error("설정이 이기지 않음")
	}
	if Is("2026/10/20") {
		t.Error("모양 틀린 줄이 들어감")
	}
	b := Between("2026-10-01", "2026-10-31")
	want := []string{"2026-10-03", "2026-10-05", "2026-10-09", "2026-10-16"}
	if len(b) != len(want) {
		t.Fatalf("10월 %v", b)
	}
	for i, d := range b {
		if d.Ymd != want[i] {
			t.Errorf("%d: %s", i, d.Ymd)
		}
	}
	SetExtra(nil)
	if Is("2026-10-16") {
		t.Error("설정을 비워도 남음")
	}
}

// 정책: 코드 표는 해마다 우주항공청 월력요항의 집계와 맞아야 한다 — 하루라도 빠지면 여기서 걸린다(2026-12-29 노동절·제헌절이 빠져 있었다)
func TestHolidayYearTotals(t *testing.T) {
	SetExtra(nil)
	for _, w := range []struct{ year, red, off int }{{2026, 72, 120}, {2027, 72, 119}} {
		red, off := 0, 0
		for d := time.Date(w.year, 1, 1, 0, 0, 0, 0, time.UTC); d.Year() == w.year; d = d.AddDate(0, 0, 1) {
			r := d.Weekday() == time.Sunday || Is(d.Format("2006-01-02"))
			if r {
				red++
			}
			if r || d.Weekday() == time.Saturday {
				off++
			}
		}
		t.Logf("%d: 공휴일 %d, 주 5일제 휴일 %d", w.year, red, off)
		if red != w.red || off != w.off {
			t.Errorf("%d: 공휴일 %d(기대 %d), 휴일 %d(기대 %d)", w.year, red, w.red, off, w.off)
		}
	}
}
