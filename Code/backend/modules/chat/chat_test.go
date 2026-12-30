package chat

import (
	"testing"
	"time"
)

// TestTaoCuocTroChuyen ktra tạo hội thoại.
func TestTaoCuocTroChuyen(t *testing.T) {
	cuocTroChuyen, err := TaoCuocTroChuyen("chat-1", "user-1", "user-2")

	if err != nil {
		t.Fatalf("không mong đợi lỗi: %v", err)
	}

	if cuocTroChuyen.ID != "chat-1" {
		t.Errorf("ID không đúng: %s", cuocTroChuyen.ID)
	}

	if len(cuocTroChuyen.NguoiThamGia) != 2 {
		t.Fatalf("số người tham gia không đúng")
	}

	if !cuocTroChuyen.CoNguoiThamGia("user-1") {
		t.Error("không tìm thấy người tham gia user-1")
	}

	if !cuocTroChuyen.CoNguoiThamGia("user-2") {
		t.Error("không tìm thấy người tham gia user-2")
	}

	if err := cuocTroChuyen.KiemTraHopLe(); err != nil {
		t.Errorf("cuộc hội thoại không hợp lệ: %v", err)
	}
}

// TestTaoCuocTroChuyenThieuID ktra ID trống.
func TestTaoCuocTroChuyenThieuID(t *testing.T) {
	_, err := TaoCuocTroChuyen("", "user-1", "user-2")

	if err == nil {
		t.Error("phải trả về lỗi khi ID trống")
	}
}

// TestTaoCuocTroChuyenThieuNguoi ktra người tham gia trống.
func TestTaoCuocTroChuyenThieuNguoi(t *testing.T) {
	_, err := TaoCuocTroChuyen("chat-1", "user-1", "")

	if err == nil {
		t.Error("phải trả về lỗi khi thiếu người tham gia")
	}
}

// TestTaoCuocTroChuyenTrungNguoi ktra hai người trùng nhau.
func TestTaoCuocTroChuyenTrungNguoi(t *testing.T) {
	_, err := TaoCuocTroChuyen("chat-1", "user-1", "user-1")

	if err == nil {
		t.Error("phải trả về lỗi khi hai người tham gia trùng nhau")
	}
}

// TestKiemTraHopLeSaiSoNguoi ktra số lượng người tham gia.
func TestKiemTraHopLeSaiSoNguoi(t *testing.T) {
	cuocTroChuyen := CuocTroChuyen{
		ID:           "chat-1",
		NguoiThamGia: []string{"user-1"},
		TaoLuc:       time.Now(),
		CapNhatLuc:   time.Now(),
	}

	if err := cuocTroChuyen.KiemTraHopLe(); err == nil {
		t.Error("phải trả về lỗi khi không đủ hai người")
	}
}

// TestCoNguoiThamGia ktra thành viên có thuộc cuộc hội thoại.
func TestCoNguoiThamGia(t *testing.T) {
	cuocTroChuyen, _ := TaoCuocTroChuyen("chat-1", "user-1", "user-2")

	if cuocTroChuyen.CoNguoiThamGia("user-3") {
		t.Error("user-3 không thuộc cuộc hội thoại")
	}
}
