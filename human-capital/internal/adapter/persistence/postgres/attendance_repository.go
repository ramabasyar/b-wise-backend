package postgres

import (
	"strings"

	"gorm.io/gorm"

	entity "github.com/rama/b-wise/human-capital/internal/domain/entity"
	"github.com/rama/b-wise/human-capital/internal/domain/repository"
)

// attendanceRepository — implementasi AttendanceRepository (Fase 2.2: absensi web ESS).
type attendanceRepository struct{ db *gorm.DB }

func NewAttendanceRepository(db *gorm.DB) repository.AttendanceRepository {
	return &attendanceRepository{db: db}
}

// ==================== SETTING ====================

func (r *attendanceRepository) GetSetting(key string) (*entity.AttendanceSetting, error) {
	var s entity.AttendanceSetting
	if err := r.db.Where("\"key\" = ?", key).First(&s).Error; err != nil { // "key" = keyword SQL — wajib double-quote (Postgres), bukan backtick (MySQL)
		return nil, err
	}
	return &s, nil
}

func (r *attendanceRepository) CreateSetting(s *entity.AttendanceSetting) error { return r.db.Create(s).Error }

func (r *attendanceRepository) UpdateSetting(s *entity.AttendanceSetting) error { return r.db.Save(s).Error }

// ==================== RECORD ====================

func (r *attendanceRepository) CreateRecord(rec *entity.AttendanceRecord) error { return r.db.Create(rec).Error }

func (r *attendanceRepository) GetByEmployeeDate(employeeID, date string) (*entity.AttendanceRecord, error) {
	var rec entity.AttendanceRecord
	err := r.db.Where("employee_id = ? AND date = ?", employeeID, date).First(&rec).Error
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *attendanceRepository) UpdateRecord(rec *entity.AttendanceRecord) error { return r.db.Save(rec).Error }

func (r *attendanceRepository) ListByEmployee(employeeID, from, to string, page, size int) ([]entity.AttendanceRecord, int64, error) {
	base := r.db.Model(&entity.AttendanceRecord{}).Where("employee_id = ?", employeeID)
	if from != "" {
		base = base.Where("date >= ?", from)
	}
	if to != "" {
		base = base.Where("date <= ?", to)
	}
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, size = leavePage(page, size)
	var rows []entity.AttendanceRecord
	err := base.Order("date DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error
	return rows, total, err
}

// BoardByDate — semua pegawai aktif + record tanggal tsb (LEFT JOIN):
// baris dengan CheckIn NULL = pegawai yang belum absen pada tanggal itu.
func (r *attendanceRepository) BoardByDate(date string) ([]entity.AttendanceBoardRow, error) {
	var rows []entity.AttendanceBoardRow
	err := r.db.Raw(`
		SELECT e.id AS employee_id, e.employee_number, e.full_name,
		       COALESCE(d.name, '') AS department,
		       ar.check_in, ar.check_out,
		       COALESCE(ar.late_minutes, 0) AS late_minutes,
		       COALESCE(ar.work_minutes, 0) AS work_minutes
		FROM employees e
		LEFT JOIN attendance_records ar ON ar.employee_id = e.id AND ar.date = ?
		LEFT JOIN departments d ON d.id = e.department_id
		WHERE e.deleted_at IS NULL AND e.status = 'active'
		ORDER BY (ar.check_in IS NULL) ASC, ar.check_in DESC, e.full_name ASC`,
		date).Scan(&rows).Error
	return rows, err
}

func (r *attendanceRepository) ListRecords(f repository.AttendanceRecordFilter) ([]entity.AttendanceRecord, int64, error) {
	base := r.db.Model(&entity.AttendanceRecord{})
	if f.From != "" {
		base = base.Where("attendance_records.date >= ?", f.From)
	}
	if f.To != "" {
		base = base.Where("attendance_records.date <= ?", f.To)
	}
	if f.EmployeeID != "" {
		base = base.Where("attendance_records.employee_id = ?", f.EmployeeID)
	}
	if f.Query != "" {
		like := "%" + strings.ToLower(f.Query) + "%"
		base = base.Joins("JOIN employees ON employees.id = attendance_records.employee_id").
			Where("LOWER(employees.full_name) LIKE ? OR LOWER(employees.employee_number) LIKE ?", like, like)
	}
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, size := leavePage(f.Page, f.PageSize)
	var rows []entity.AttendanceRecord
	err := base.Preload("Employee").
		Order("attendance_records.date DESC, attendance_records.check_in DESC").
		Offset((page - 1) * size).Limit(size).Find(&rows).Error
	return rows, total, err
}
