package handler

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/rama/b-wise/human-capital/internal/adapter/api/http/middleware"
	entity "github.com/rama/b-wise/human-capital/internal/domain/entity"
	"github.com/rama/b-wise/human-capital/internal/domain/repository"
	service "github.com/rama/b-wise/human-capital/internal/domain/service"
	"github.com/rama/b-wise/human-capital/pkg/response"
)

// AttendanceHandler — absensi web ESS + monitoring admin (Fase 2.2 ROADMAP HC).
type AttendanceHandler struct {
	svc *service.AttendanceService
}

func NewAttendanceHandler(svc *service.AttendanceService) *AttendanceHandler {
	return &AttendanceHandler{svc: svc}
}

// attendanceErrStatus — mapping error service → HTTP status.
func attendanceErrStatus(c *gin.Context, err error) {
	switch {
	case err == nil:
		return
	case errors.Is(err, service.ErrAttNoProfile), errors.Is(err, service.ErrAttNotIn):
		response.NotFound(c, err.Error())
	case errors.Is(err, service.ErrAttAlreadyIn), errors.Is(err, service.ErrAttAlreadyOut):
		response.Conflict(c, err.Error())
	case errors.Is(err, service.ErrAttSettingInvalid),
		errors.Is(err, service.ErrAttDateInvalid),
		errors.Is(err, service.ErrAttRange):
		response.BadRequest(c, err.Error())
	default:
		response.Error(c, err)
	}
}

// ==================== ABSENSI SAYA (ESS — cukup autentikasi, self-scoped) ====================

// MyToday — status absen hari ini + parameter jam kerja (kartu ESS).
func (h *AttendanceHandler) MyToday(c *gin.Context) {
	out, err := h.svc.MyToday(middleware.GetUserID(c))
	if err != nil {
		attendanceErrStatus(c, err)
		return
	}
	response.Success(c, out)
}

// ClockIn — catat jam masuk (jam server WIB; telat vs parameter jam kerja).
func (h *AttendanceHandler) ClockIn(c *gin.Context) {
	rec, err := h.svc.ClockIn(middleware.GetUserID(c))
	if err != nil {
		attendanceErrStatus(c, err)
		return
	}
	response.Created(c, rec)
}

// ClockOut — tutup absen hari ini + durasi kerja.
func (h *AttendanceHandler) ClockOut(c *gin.Context) {
	rec, err := h.svc.ClockOut(middleware.GetUserID(c))
	if err != nil {
		attendanceErrStatus(c, err)
		return
	}
	response.Success(c, rec)
}

// MyHistory — riwayat absen sendiri (from/to opsional, default 30 hari).
func (h *AttendanceHandler) MyHistory(c *gin.Context) {
	page, size := leavePageParams(c)
	rows, total, err := h.svc.MyHistory(middleware.GetUserID(c), c.Query("from"), c.Query("to"), page, size)
	if err != nil {
		attendanceErrStatus(c, err)
		return
	}
	leaveListEnvelope(c, rows, total, page, size)
}

// ==================== ADMIN (monitoring & parameter) ====================

// Board — papan "siapa telat/belum absen" satu tanggal (default: hari ini).
func (h *AttendanceHandler) Board(c *gin.Context) {
	out, err := h.svc.Board(c.Query("date"))
	if err != nil {
		attendanceErrStatus(c, err)
		return
	}
	response.Success(c, out)
}

// ListRecords — rekap kehadiran per periode (filter tanggal/pegawai/nama).
func (h *AttendanceHandler) ListRecords(c *gin.Context) {
	page, size := leavePageParams(c)
	rows, total, err := h.svc.ListRecords(repository.AttendanceRecordFilter{
		Page: page, PageSize: size,
		From:       c.Query("from"),
		To:         c.Query("to"),
		EmployeeID: c.Query("employee_id"),
		Query:      c.Query("q"),
	})
	if err != nil {
		attendanceErrStatus(c, err)
		return
	}
	leaveListEnvelope(c, rows, total, page, size)
}

// GetSetting — baca parameter jam kerja (admin).
func (h *AttendanceHandler) GetSetting(c *gin.Context) {
	st, err := h.svc.GetSetting()
	if err != nil {
		attendanceErrStatus(c, err)
		return
	}
	response.Success(c, st)
}

// UpdateSetting — ubah parameter jam kerja (admin; histori tidak dihitung ulang).
func (h *AttendanceHandler) UpdateSetting(c *gin.Context) {
	var in entity.AttendanceSetting
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	st, err := h.svc.UpdateSetting(middleware.GetUserID(c), &in)
	if err != nil {
		attendanceErrStatus(c, err)
		return
	}
	response.Success(c, st)
}
