package main

import (
	"github.com/rama/b-wise/human-capital/internal/adapter/logger"
	"github.com/rama/b-wise/human-capital/internal/domain/entity"
	"gorm.io/gorm"
)

// seedAttendance — parameter jam kerja default (Fase 2.2).
// IDEMPOTEN: hanya insert kalau tabel kosong; setelah itu milik admin HC
// (ubah via UI Pengaturan Absensi / PUT /api/attendance/settings).
func seedAttendance(db *gorm.DB, lg *logger.Logger) {
	if cnt(&entity.AttendanceSetting{}, db) == 0 {
		db.Create(&entity.AttendanceSetting{
			Key: "default", StartTime: "08:00", EndTime: "17:00",
			ToleranceMinutes: 15, WorkDays: "1,2,3,4,5", Active: true,
		})
		lg.Info("[seed] attendance_settings: default 08:00-17:00 WIB, Sen-Jum, toleransi 15 menit")
	}
}
