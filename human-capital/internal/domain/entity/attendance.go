package entity

import "time"

// ==================== ATTENDANCE (Fase 2.2 ROADMAP — absensi web ESS) ====================

// AttendanceSetting — parameter jam kerja default + toleransi keterlambatan.
// Tabel parameter, BUKAN hardcode (prinsip arsitektur ROADMAP #3); nilai jam WIB.
// Satu baris aktif dengan Key "default" (seed idempoten; setelah itu milik admin HC).
type AttendanceSetting struct {
	ID               string    `json:"id" gorm:"type:varchar(36);primaryKey;default:gen_random_uuid()"`
	Key              string    `json:"key" gorm:"type:varchar(30);uniqueIndex;not null"` // "default"
	StartTime        string    `json:"start_time" gorm:"type:varchar(5);not null"`       // "08:00" WIB
	EndTime          string    `json:"end_time" gorm:"type:varchar(5);not null"`         // "17:00" WIB
	ToleranceMinutes int       `json:"tolerance_minutes" gorm:"not null;default:15"`     // telat jika masuk > start+toleransi
	WorkDays         string    `json:"work_days" gorm:"type:varchar(20);not null;default:'1,2,3,4,5'"` // ISO weekday Sen=1..Min=7
	Active           bool      `json:"active" gorm:"default:true"`
	CreatedBy        string    `json:"created_by,omitempty" gorm:"type:varchar(36)"`
	UpdatedBy        string    `json:"updated_by,omitempty" gorm:"type:varchar(36)"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (AttendanceSetting) TableName() string { return "attendance_settings" }

// AttendanceRecord — check-in/out harian per pegawai (Fase 2.2: metode web portal;
// kolom Method disiapkan utk "fingerprint"/"manual" di sub-fase berikutnya).
//
// Date disimpan STRING ISO "YYYY-MM-DD" — sengaja bukan time.Time: tanggal absen =
// tanggal WIB saat check-in, dan representasi string mencegah konversi UTC↔WIB
// diam-diam oleh driver/scanner kolom date. CheckIn/CheckOut tetap timestamptz
// (instan sesungguhnya); format WIB dilakukan di sisi tampilan.
type AttendanceRecord struct {
	ID          string     `json:"id" gorm:"type:varchar(36);primaryKey;default:gen_random_uuid()"`
	EmployeeID  string     `json:"employee_id" gorm:"type:varchar(36);uniqueIndex:uq_attendance_emp_date,priority:1;not null"`
	Date        string     `json:"date" gorm:"type:varchar(10);uniqueIndex:uq_attendance_emp_date,priority:2;not null;index"`
	CheckIn     *time.Time `json:"check_in,omitempty" gorm:"type:timestamptz"`
	CheckOut    *time.Time `json:"check_out,omitempty" gorm:"type:timestamptz"`
	Method      string     `json:"method" gorm:"type:varchar(20);not null;default:'web'"`
	LateMinutes int        `json:"late_minutes" gorm:"not null;default:0"`
	WorkMinutes int        `json:"work_minutes" gorm:"not null;default:0"`
	CreatedBy   string     `json:"created_by,omitempty" gorm:"type:varchar(36)"`
	UpdatedBy   string     `json:"updated_by,omitempty" gorm:"type:varchar(36)"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Employee *Employee `json:"employee,omitempty" gorm:"foreignKey:EmployeeID"`
}

func (AttendanceRecord) TableName() string { return "attendance_records" }

// AttendanceBoardRow — read model papan kehadiran harian admin (hasil JOIN
// employees × attendance_records; bukan tabel tersendiri).
type AttendanceBoardRow struct {
	EmployeeID     string     `json:"employee_id"`
	EmployeeNumber string     `json:"employee_number"`
	FullName       string     `json:"full_name"`
	Department     string     `json:"department,omitempty"`
	CheckIn        *time.Time `json:"check_in,omitempty"`
	CheckOut       *time.Time `json:"check_out,omitempty"`
	LateMinutes    int        `json:"late_minutes"`
	WorkMinutes    int        `json:"work_minutes"`
}
