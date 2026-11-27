package repository

import (
	"github.com/rama/b-wise/human-capital/internal/domain/entity"
)

// AttendanceRepository — absensi harian + parameter jam kerja (Fase 2.2 ROADMAP).
type AttendanceRepository interface {
	// parameter jam kerja (tabel attendance_settings; key tunggal "default")
	GetSetting(key string) (*entity.AttendanceSetting, error)
	CreateSetting(s *entity.AttendanceSetting) error
	UpdateSetting(s *entity.AttendanceSetting) error

	// record harian (unique index employee+date menangkap race double clock-in)
	CreateRecord(r *entity.AttendanceRecord) error
	GetByEmployeeDate(employeeID, date string) (*entity.AttendanceRecord, error)
	UpdateRecord(r *entity.AttendanceRecord) error
	ListByEmployee(employeeID, from, to string, page, size int) ([]entity.AttendanceRecord, int64, error)

	// admin: papan kehadiran satu tanggal (JOIN employees — termasuk pegawai yang belum absen)
	BoardByDate(date string) ([]entity.AttendanceBoardRow, error)

	// admin: rekap kehadiran per periode (JOIN employees utk filter nama/NIP)
	ListRecords(f AttendanceRecordFilter) ([]entity.AttendanceRecord, int64, error)
}

// AttendanceRecordFilter — filter rekap kehadiran (admin).
type AttendanceRecordFilter struct {
	Page, PageSize int
	From, To       string // ISO "YYYY-MM-DD" inklusif (opsional)
	EmployeeID     string // opsional
	Query          string // nama / NIP pegawai (opsional)
}
