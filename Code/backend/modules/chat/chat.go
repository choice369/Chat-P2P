package chat

import (
	"errors"
	"strings"
	"time"
)

// CuocTroChuyen lưu thtin hội thoại.
type CuocTroChuyen struct {
	ID           string    `json:"id"`
	NguoiThamGia []string  `json:"nguoi_tham_gia"`
	TaoLuc       time.Time `json:"tao_luc"`
	CapNhatLuc   time.Time `json:"cap_nhat_luc"`
}

// TaoCuocTroChuyen tạo hội thoại mới.
func TaoCuocTroChuyen(id, nguoiA, nguoiB string) (CuocTroChuyen, error) {
	id = strings.TrimSpace(id)
	nguoiA = strings.TrimSpace(nguoiA)
	nguoiB = strings.TrimSpace(nguoiB)

	if id == "" {
		return CuocTroChuyen{}, errors.New("mã cuộc hội thoại không được để trống")
	}

	if nguoiA == "" || nguoiB == "" {
		return CuocTroChuyen{}, errors.New("mã người tham gia không được để trống")
	}

	if nguoiA == nguoiB {
		return CuocTroChuyen{}, errors.New("hai người tham gia phải khác nhau")
	}

	thoiGianHienTai := time.Now()

	return CuocTroChuyen{
		ID:           id,
		NguoiThamGia: []string{nguoiA, nguoiB},
		TaoLuc:       thoiGianHienTai,
		CapNhatLuc:   thoiGianHienTai,
	}, nil
}

// KiemTraHopLe ktra thtin hội thoại.
func (c CuocTroChuyen) KiemTraHopLe() error {
	if strings.TrimSpace(c.ID) == "" {
		return errors.New("mã cuộc hội thoại không được để trống")
	}

	if len(c.NguoiThamGia) != 2 {
		return errors.New("cuộc hội thoại cá nhân phải có đúng hai người tham gia")
	}

	nguoiA := strings.TrimSpace(c.NguoiThamGia[0])
	nguoiB := strings.TrimSpace(c.NguoiThamGia[1])

	if nguoiA == "" || nguoiB == "" {
		return errors.New("mã người tham gia không được để trống")
	}

	if nguoiA == nguoiB {
		return errors.New("hai người tham gia phải khác nhau")
	}

	if c.TaoLuc.IsZero() {
		return errors.New("thời gian tạo cuộc hội thoại không hợp lệ")
	}

	if c.CapNhatLuc.IsZero() {
		return errors.New("thời gian cập nhật cuộc hội thoại không hợp lệ")
	}

	if c.CapNhatLuc.Before(c.TaoLuc) {
		return errors.New("thời gian cập nhật không được trước thời gian tạo")
	}

	return nil
}

// CoNguoiThamGia ktra một người có thuộc cuộc hội thoại hay không.
func (c CuocTroChuyen) CoNguoiThamGia(nguoiDungID string) bool {
	nguoiDungID = strings.TrimSpace(nguoiDungID)

	for _, nguoi := range c.NguoiThamGia {
		if nguoi == nguoiDungID {
			return true
		}
	}

	return false
}
