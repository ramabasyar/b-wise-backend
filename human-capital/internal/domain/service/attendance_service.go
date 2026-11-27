package service

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	entity "github.com/rama/b-wise/human-capital/internal/domain/entity"
	"github.com/rama/b-wise/human-capital/internal/domain/repository"
)

// ==================== Errors (prefix ErrAtt* — hindari tabrakan dgn service lain) ====================

var (
	ErrAttNoProfile      = errors.New("akun ini belum terhubung ke data pegawai")
	ErrAttAlreadyIn      = errors.New("Anda sudah check-in hari ini")
	ErrAttNotIn          = errors.New("Anda belum check-in hari ini")
	ErrAttAlreadyOut     = errors.New("Anda sudah check-out hari ini")
	ErrAttSettingInvalid = errors.New("jam kerja tidak valid (format HH:MM, mulai < selesai, toleransi 0-120 menit, hari kerja 1-7 tanpa duplikat)")
	ErrAttDateInvalid    = errors.New("format tanggal tidak valid (YYYY-MM-DD)")
	ErrAttRange          = errors.New("rentang tanggal tidak valid (from lebih besar dari to)")
)

// wibLoc — zona operasional kampus. Tanggal absen & perhitungan telat selalu
// memakai zona ini, BUKAN timezone OS server (yang bisa saja UTC).
var wibLoc = func() *time.Location {
	if l, err := time.LoadLocation("Asia/Jakarta"); err == nil {
		return l
	}
	return time.FixedZone("WIB", 7*3600)
}()

func wibNow() time.Time  { return time.Now().In(wibLoc) }
func wibDateNow() string { return wibNow().Format("2006-01-02") }

// isoWeekday — Senin=1 .. Minggu=7 (Go: Sunday=0; konversi agar cocok dengan
// format WorkDays "1,2,3,4,5" yang manusiawi).
func isoWeekday(t time.Time) int { return (int(t.Weekday())+6)%7 + 1 }

var dayLabels = map[int]string{1: "Senin", 2: "Selasa", 3: "Rabu", 4: "Kamis", 5: "Jumat", 6: "Sabtu", 7: "Minggu"}

// AttendanceTodayView — status absen hari ini utk kartu ESS (Absensi Saya).
type AttendanceTodayView struct {
	Date             string                   `json:"date"`
	ServerTime       string                   `json:"server_time"` // HH:MM WIB
	IsWorkDay        bool                     `json:"is_work_day"`
	DayLabel         string                   `json:"day_label"` // "Senin" dst
	StartTime        string                   `json:"start_time"`
	EndTime          string                   `json:"end_time"`
	ToleranceMinutes int                      `json:"tolerance_minutes"`
	Record           *entity.AttendanceRecord `json:"record,omitempty"`
	Status           string                   `json:"status"` // not_checked_in | checked_in | checked_out
}

// AttendanceBoardSummary — ringkasan angka papan kehadiran.
type AttendanceBoardSummary struct {
	ActiveEmployees int `json:"active_employees"`
	Present         int `json:"present"`     // sudah check-in (masuk kerja / sudah pulang)
	NotYetIn        int `json:"not_yet_in"`  // belum absen
	Late            int `json:"late"`        // telat (late_minutes > 0)
	CheckedOut      int `json:"checked_out"` // sudah check-out
}

// AttendanceBoardRowView — baris papan + status turunan utk tampilan.
type AttendanceBoardRowView struct {
	entity.AttendanceBoardRow
	Status string `json:"status"` // checked_in | checked_out | not_yet_in
	Late   bool   `json:"late"`
}

// AttendanceBoardView — papan kehadiran admin utk satu tanggal.
type AttendanceBoardView struct {
	Date    string                   `json:"date"`
	Summary AttendanceBoardSummary   `json:"summary"`
	Rows    []AttendanceBoardRowView `json:"rows"`
}

// AttendanceService — absensi web ESS (Fase 2.2 ROADMAP): clock-in/out
// self-service, deteksi telat dari parameter jam kerja, papan & rekap admin.
type AttendanceService struct {
	repo    repository.AttendanceRepository
	empRepo repository.EmployeeRepository
	db      *gorm.DB
}

func NewAttendanceService(repo repository.AttendanceRepository, empRepo repository.EmployeeRepository, db *gorm.DB) *AttendanceService {
	return &AttendanceService{repo: repo, empRepo: empRepo, db: db}
}

func (s *AttendanceService) myEmployee(userID string) (*entity.Employee, error) {
	emp, err := s.empRepo.GetByUserID(userID)
	if err != nil || emp == nil {
		return nil, ErrAttNoProfile
	}
	return emp, nil
}

// setting — ambil parameter jam kerja "default"; seed-on-read kalau belum ada
// (race create paralel ditangkap unique index key).
func (s *AttendanceService) setting() (*entity.AttendanceSetting, error) {
	st, err := s.repo.GetSetting("default")
	if err == nil {
		return st, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	st = &entity.AttendanceSetting{
		Key: "default", StartTime: "08:00", EndTime: "17:00",
		ToleranceMinutes: 15, WorkDays: "1,2,3,4,5", Active: true,
	}
	if err := s.repo.CreateSetting(st); err != nil {
		if !isDup(err) {
			return nil, err
		}
		return s.repo.GetSetting("default")
	}
	return st, nil
}

// ==================== HELPER PARAMETER ====================

func parseHHMM(v string) (int, int, bool) {
	parts := strings.Split(strings.TrimSpace(v), ":")
	if len(parts) != 2 {
		return 0, 0, false
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, false
	}
	return h, m, true
}

func validWorkDays(v string) bool {
	if strings.TrimSpace(v) == "" {
		return false
	}
	seen := map[int]bool{}
	for _, p := range strings.Split(v, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n < 1 || n > 7 || seen[n] {
			return false
		}
		seen[n] = true
	}
	return true
}

func workDayMap(v string) map[int]bool {
	out := map[int]bool{}
	for _, p := range strings.Split(v, ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(p)); err == nil {
			out[n] = true
		}
	}
	return out
}

func normalizeWorkDays(v string) string {
	parts := strings.Split(v, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, ",")
}

func validISODate(v string) bool {
	_, err := time.Parse("2006-01-02", v)
	return err == nil
}

// lateMinutes — menit keterlambatan vs start+toleransi (dibulatkan ke bawah, min 0).
// Hanya dipanggil pada hari kerja.
func lateMinutes(now time.Time, st *entity.AttendanceSetting) int {
	h, m, ok := parseHHMM(st.StartTime)
	if !ok {
		return 0
	}
	deadline := time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, wibLoc).
		Add(time.Duration(st.ToleranceMinutes) * time.Minute)
	d := int(now.Sub(deadline).Minutes())
	if d < 0 {
		return 0
	}
	return d
}

// workMinutes — durasi menit check-in → check-out (min 0).
func workMinutes(in, out *time.Time) int {
	if in == nil || out == nil || out.Before(*in) {
		return 0
	}
	return int(out.Sub(*in).Minutes())
}

// ==================== ABSENSI SAYA (ESS) ====================

// ClockIn — catat jam masuk (instan server; tanggal & telat dihitung zona WIB).
// Clock-in di hari non-kerja tetap diperbolehkan (jam khusus dosen/unit);
// keterlambatan hanya dihitung pada hari kerja sesuai parameter.
func (s *AttendanceService) ClockIn(userID string) (*entity.AttendanceRecord, error) {
	emp, err := s.myEmployee(userID)
	if err != nil {
		return nil, err
	}
	st, err := s.setting()
	if err != nil {
		return nil, err
	}
	now := wibNow()
	date := now.Format("2006-01-02")
	if _, err := s.repo.GetByEmployeeDate(emp.ID, date); err == nil {
		return nil, ErrAttAlreadyIn
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	late := 0
	if workDayMap(st.WorkDays)[isoWeekday(now)] {
		late = lateMinutes(now, st)
	}
	rec := &entity.AttendanceRecord{
		EmployeeID: emp.ID, Date: date, CheckIn: &now,
		Method: "web", LateMinutes: late, CreatedBy: userID, UpdatedBy: userID,
	}
	if err := s.repo.CreateRecord(rec); err != nil {
		if isDup(err) { // race double-tap / request paralel
			return nil, ErrAttAlreadyIn
		}
		return nil, err
	}
	return rec, nil
}

// ClockOut — tutup absen hari ini + hitung durasi kerja.
// Guard kondisional (check_out IS NULL) mencegah double clock-out race.
func (s *AttendanceService) ClockOut(userID string) (*entity.AttendanceRecord, error) {
	emp, err := s.myEmployee(userID)
	if err != nil {
		return nil, err
	}
	date := wibDateNow()
	rec, err := s.repo.GetByEmployeeDate(emp.ID, date)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAttNotIn
		}
		return nil, err
	}
	if rec.CheckOut != nil {
		return nil, ErrAttAlreadyOut
	}
	now := wibNow()
	res := s.db.Model(&entity.AttendanceRecord{}).
		Where("id = ? AND check_out IS NULL", rec.ID).
		Updates(map[string]interface{}{
			"check_out":    now,
			"work_minutes": workMinutes(rec.CheckIn, &now),
			"updated_by":   userID,
		})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrAttAlreadyOut
	}
	return s.repo.GetByEmployeeDate(emp.ID, date)
}

// MyToday — status absen hari ini + parameter jam kerja (utk kartu ESS).
func (s *AttendanceService) MyToday(userID string) (*AttendanceTodayView, error) {
	emp, err := s.myEmployee(userID)
	if err != nil {
		return nil, err
	}
	st, err := s.setting()
	if err != nil {
		return nil, err
	}
	now := wibNow()
	date := now.Format("2006-01-02")
	wd := isoWeekday(now)
	rec, _ := s.repo.GetByEmployeeDate(emp.ID, date) // tidak ada = belum absen
	status := "not_checked_in"
	if rec != nil {
		if rec.CheckOut != nil {
			status = "checked_out"
		} else {
			status = "checked_in"
		}
	}
	return &AttendanceTodayView{
		Date: date, ServerTime: now.Format("15:04"),
		IsWorkDay: workDayMap(st.WorkDays)[wd], DayLabel: dayLabels[wd],
		StartTime: st.StartTime, EndTime: st.EndTime, ToleranceMinutes: st.ToleranceMinutes,
		Record: rec, Status: status,
	}, nil
}

// MyHistory — riwayat absen sendiri (default 30 hari terakhir bila from/to kosong).
func (s *AttendanceService) MyHistory(userID, from, to string, page, size int) ([]entity.AttendanceRecord, int64, error) {
	emp, err := s.myEmployee(userID)
	if err != nil {
		return nil, 0, err
	}
	now := wibNow()
	if from == "" {
		from = now.AddDate(0, 0, -30).Format("2006-01-02")
	}
	if to == "" {
		to = now.Format("2006-01-02")
	}
	if !validISODate(from) || !validISODate(to) {
		return nil, 0, ErrAttDateInvalid
	}
	if from > to {
		return nil, 0, ErrAttRange
	}
	return s.repo.ListByEmployee(emp.ID, from, to, page, size)
}

// ==================== ADMIN (monitoring & parameter) ====================

// Board — papan kehadiran admin utk satu tanggal (default hari ini WIB):
// semua pegawai aktif + status absen/telat + ringkasan.
func (s *AttendanceService) Board(date string) (*AttendanceBoardView, error) {
	if date == "" {
		date = wibDateNow()
	}
	if !validISODate(date) {
		return nil, ErrAttDateInvalid
	}
	rows, err := s.repo.BoardByDate(date)
	if err != nil {
		return nil, err
	}
	view := &AttendanceBoardView{Date: date, Rows: []AttendanceBoardRowView{}}
	sum := AttendanceBoardSummary{ActiveEmployees: len(rows)}
	for i := range rows {
		rv := AttendanceBoardRowView{AttendanceBoardRow: rows[i]}
		switch {
		case rows[i].CheckIn == nil:
			rv.Status = "not_yet_in"
			sum.NotYetIn++
		case rows[i].CheckOut == nil:
			rv.Status = "checked_in"
			sum.Present++
		default:
			rv.Status = "checked_out"
			sum.Present++
			sum.CheckedOut++
		}
		if rows[i].LateMinutes > 0 {
			rv.Late = true
			sum.Late++
		}
		view.Rows = append(view.Rows, rv)
	}
	view.Summary = sum
	return view, nil
}

// ListRecords — rekap kehadiran per periode (validasi tanggal; filter di repo).
func (s *AttendanceService) ListRecords(f repository.AttendanceRecordFilter) ([]entity.AttendanceRecord, int64, error) {
	if f.From != "" && !validISODate(f.From) {
		return nil, 0, ErrAttDateInvalid
	}
	if f.To != "" && !validISODate(f.To) {
		return nil, 0, ErrAttDateInvalid
	}
	if f.From != "" && f.To != "" && f.From > f.To {
		return nil, 0, ErrAttRange
	}
	return s.repo.ListRecords(f)
}

// GetSetting — parameter jam kerja aktif (admin).
func (s *AttendanceService) GetSetting() (*entity.AttendanceSetting, error) {
	return s.setting()
}

// UpdateSetting — ubah parameter jam kerja (validasi menyeluruh; histori absen
// TIDAK dihitung ulang — hanya clock-in berikutnya yang memakai nilai baru).
func (s *AttendanceService) UpdateSetting(userID string, in *entity.AttendanceSetting) (*entity.AttendanceSetting, error) {
	st, err := s.setting()
	if err != nil {
		return nil, err
	}
	sh, sm, ok1 := parseHHMM(in.StartTime)
	eh, em, ok2 := parseHHMM(in.EndTime)
	if !ok1 || !ok2 || sh > eh || (sh == eh && sm >= em) {
		return nil, ErrAttSettingInvalid
	}
	if in.ToleranceMinutes < 0 || in.ToleranceMinutes > 120 {
		return nil, ErrAttSettingInvalid
	}
	if !validWorkDays(in.WorkDays) {
		return nil, ErrAttSettingInvalid
	}
	st.StartTime = fmt.Sprintf("%02d:%02d", sh, sm)
	st.EndTime = fmt.Sprintf("%02d:%02d", eh, em)
	st.ToleranceMinutes = in.ToleranceMinutes
	st.WorkDays = normalizeWorkDays(in.WorkDays)
	st.UpdatedBy = userID
	if err := s.repo.UpdateSetting(st); err != nil {
		return nil, err
	}
	return st, nil
}
