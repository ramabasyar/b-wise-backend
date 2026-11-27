package service

import (
	"testing"
	"time"

	entity "github.com/rama/b-wise/human-capital/internal/domain/entity"
)

// 2026-11-27 adalah Jumat; 2026-11-23 Senin; 2026-11-29 Minggu.
func wibTime(y int, m time.Month, d, hh, mm int) time.Time {
	return time.Date(y, m, d, hh, mm, 0, 0, wibLoc)
}

func TestISOWeekday(t *testing.T) {
	cases := []struct {
		in   time.Time
		want int
	}{
		{wibTime(2026, 11, 23, 8, 0), 1}, // Senin
		{wibTime(2026, 11, 27, 8, 0), 5}, // Jumat
		{wibTime(2026, 11, 28, 8, 0), 6}, // Sabtu
		{wibTime(2026, 11, 29, 8, 0), 7}, // Minggu
	}
	for _, c := range cases {
		if got := isoWeekday(c.in); got != c.want {
			t.Fatalf("isoWeekday(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestParseHHMM(t *testing.T) {
	if _, _, ok := parseHHMM("08:00"); !ok {
		t.Fatal(`"08:00" harus valid`)
	}
	if _, _, ok := parseHHMM("8:5"); !ok {
		t.Fatal(`"8:5" tetap valid secara numerik (0-23/0-59)`)
	}
	for _, v := range []string{"24:00", "08:60", "0800", "08", "ab:cd", "08:00:00", ""} {
		if _, _, ok := parseHHMM(v); ok {
			t.Fatalf("%q harus TIDAK valid", v)
		}
	}
}

func TestLateMinutes(t *testing.T) {
	st := &entity.AttendanceSetting{StartTime: "08:00", ToleranceMinutes: 15}
	cases := []struct {
		in   time.Time
		want int
	}{
		{wibTime(2026, 11, 27, 7, 59), 0},  // jauh lebih awal
		{wibTime(2026, 11, 27, 8, 15), 0},  // tepat batas toleransi
		{wibTime(2026, 11, 27, 8, 16), 1},  // telat 1 menit
		{wibTime(2026, 11, 27, 8, 20), 5},  // telat 5 menit
		{wibTime(2026, 11, 27, 10, 30), 135},
	}
	for _, c := range cases {
		if got := lateMinutes(c.in, st); got != c.want {
			t.Fatalf("lateMinutes(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestWorkMinutes(t *testing.T) {
	in := wibTime(2026, 11, 27, 8, 15)
	out := wibTime(2026, 11, 27, 17, 5)
	if got := workMinutes(&in, &out); got != 530 { // 08:15→17:05 = 8j50m = 530 menit
		t.Fatalf("workMinutes = %d, want 530", got)
	}
	earlier := wibTime(2026, 11, 27, 7, 0)
	if got := workMinutes(&in, &earlier); got != 0 {
		t.Fatalf("workMinutes(out<in) harus 0, dapat %d", got)
	}
	if got := workMinutes(nil, &out); got != 0 {
		t.Fatalf("workMinutes(nil) harus 0, dapat %d", got)
	}
}

func TestValidWorkDays(t *testing.T) {
	for _, v := range []string{"1,2,3,4,5", "1", "1,6,7", " 1,2 "} {
		if !validWorkDays(v) {
			t.Fatalf("%q harus valid", v)
		}
	}
	for _, v := range []string{"", "0", "8", "1,1", "1,a", "1,,2"} {
		if validWorkDays(v) {
			t.Fatalf("%q harus TIDAK valid", v)
		}
	}
}

func TestWorkDayMap(t *testing.T) {
	m := workDayMap("1,2,3,4,5")
	if !m[1] || !m[5] || m[6] || m[7] {
		t.Fatal("peta hari kerja Sen-Jum salah")
	}
}

func TestValidISODate(t *testing.T) {
	for _, v := range []string{"2026-11-27", "2026-01-01"} {
		if !validISODate(v) {
			t.Fatalf("%q harus valid", v)
		}
	}
	for _, v := range []string{"2026-11-32", "2026-13-01", "27-11-2026", "2026/11/27", ""} {
		if validISODate(v) {
			t.Fatalf("%q harus TIDAK valid", v)
		}
	}
}
