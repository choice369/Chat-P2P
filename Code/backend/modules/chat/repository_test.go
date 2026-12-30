package chat

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

// TaoDuLieuTest tạo một cuộc hội thoại dùng trong kiểm thử
func TaoDuLieuTest(t *testing.T, id, nguoiA, nguoiB string) CuocTroChuyen {
	t.Helper()

	cuocTroChuyen, err := TaoCuocTroChuyen(id, nguoiA, nguoiB)
	if err != nil {
		t.Fatalf("không thể tạo dữ liệu kiểm thử: %v", err)
	}

	return cuocTroChuyen
}

// TestRepositorySave ktra lưu cuộc hội thoại
func TestRepositorySave(t *testing.T) {
	repository := NewChatRepository()
	cuocTroChuyen := TaoDuLieuTest(t, "chat-1", "user-1", "user-2")

	if err := repository.Save(cuocTroChuyen); err != nil {
		t.Fatalf("không mong đợi lỗi khi lưu: %v", err)
	}

	ketQua, err := repository.GetByID("chat-1")
	if err != nil {
		t.Fatalf("không tìm thấy cuộc hội thoại: %v", err)
	}

	if ketQua.ID != cuocTroChuyen.ID {
		t.Errorf("ID không đúng: %s", ketQua.ID)
	}
}

// TestRepositorySaveTrungID kiểm tra mã cuộc hội thoại trùng
func TestRepositorySaveTrungID(t *testing.T) {
	repository := NewChatRepository()

	cuocDau := TaoDuLieuTest(t, "chat-1", "user-1", "user-2")
	cuocSau := TaoDuLieuTest(t, "chat-1", "user-3", "user-4")

	if err := repository.Save(cuocDau); err != nil {
		t.Fatal(err)
	}

	err := repository.Save(cuocSau)
	if !errors.Is(err, LoiTrungMaCuocTroChuyen) {
		t.Errorf("mong đợi lỗi trùng ID, nhận được: %v", err)
	}
}

// TestRepositorySaveTrungCuocTroChuyen ktra không tạo trùng cặp người dùng
func TestRepositorySaveTrungCuocTroChuyen(t *testing.T) {
	repository := NewChatRepository()

	cuocDau := TaoDuLieuTest(t, "chat-1", "user-1", "user-2")
	cuocSau := TaoDuLieuTest(t, "chat-2", "user-2", "user-1")

	if err := repository.Save(cuocDau); err != nil {
		t.Fatal(err)
	}

	err := repository.Save(cuocSau)
	if !errors.Is(err, LoiCuocTroChuyenDaTonTai) {
		t.Errorf("mong đợi lỗi cuộc hội thoại đã tồn tại, nhận được: %v", err)
	}
}

// TestRepositoryGetByIDNotFound ktra tìm mã không tồn tại
func TestRepositoryGetByIDNotFound(t *testing.T) {
	repository := NewChatRepository()

	_, err := repository.GetByID("chat-khong-ton-tai")
	if !errors.Is(err, LoiKhongTimThayCuocTroChuyen) {
		t.Errorf("mong đợi lỗi không tìm thấy, nhận được: %v", err)
	}
}

// TestRepositoryTimGiuaHaiNguoi ktra tìm cuộc hội thoại giữa hai người
func TestRepositoryTimGiuaHaiNguoi(t *testing.T) {
	repository := NewChatRepository()
	cuocTroChuyen := TaoDuLieuTest(t, "chat-1", "user-1", "user-2")

	if err := repository.Save(cuocTroChuyen); err != nil {
		t.Fatal(err)
	}

	// Tìm theo thứ tự ngược lại
	ketQua, err := repository.TimGiuaHaiNguoi("user-2", "user-1")
	if err != nil {
		t.Fatalf("không tìm thấy cuộc hội thoại: %v", err)
	}

	if ketQua.ID != "chat-1" {
		t.Errorf("tìm sai cuộc hội thoại: %s", ketQua.ID)
	}
}

// TestRepositoryTimGiuaHaiNguoiNotFound ktra cặp người dùng chưa có hội thoại
func TestRepositoryTimGiuaHaiNguoiNotFound(t *testing.T) {
	repository := NewChatRepository()

	_, err := repository.TimGiuaHaiNguoi("user-1", "user-2")
	if !errors.Is(err, LoiKhongTimThayCuocTroChuyen) {
		t.Errorf("mong đợi lỗi không tìm thấy, nhận được: %v", err)
	}
}

// TestRepositoryGetByNguoiDung ktra danh sách hội thoại của người dùng
func TestRepositoryGetByNguoiDung(t *testing.T) {
	repository := NewChatRepository()

	cuocMot := TaoDuLieuTest(t, "chat-1", "user-1", "user-2")
	cuocHai := TaoDuLieuTest(t, "chat-2", "user-1", "user-3")
	cuocBa := TaoDuLieuTest(t, "chat-3", "user-4", "user-5")

	// thiết lập thời gian kiểm thử hợp lệ
	thoiGianGoc := time.Now().Add(-3 * time.Hour)

	cuocMot.TaoLuc = thoiGianGoc
	cuocMot.CapNhatLuc = thoiGianGoc.Add(time.Hour)

	cuocHai.TaoLuc = thoiGianGoc
	cuocHai.CapNhatLuc = thoiGianGoc.Add(2 * time.Hour)

	cuocBa.TaoLuc = thoiGianGoc
	cuocBa.CapNhatLuc = thoiGianGoc.Add(30 * time.Minute)

	for _, cuoc := range []CuocTroChuyen{cuocMot, cuocHai, cuocBa} {
		if err := repository.Save(cuoc); err != nil {
			t.Fatal(err)
		}
	}

	danhSach := repository.GetByNguoiDung("user-1")

	if len(danhSach) != 2 {
		t.Fatalf("mong đợi 2 cuộc hội thoại, nhận được %d", len(danhSach))
	}

	if danhSach[0].ID != "chat-2" {
		t.Errorf("cuộc hội thoại mới nhất phải đứng đầu")
	}
}

// TestRepositoryKhongChoSuaDuLieuGoc ktra dữ liệu trả về là bản sao
func TestRepositoryKhongChoSuaDuLieuGoc(t *testing.T) {
	repository := NewChatRepository()
	cuocTroChuyen := TaoDuLieuTest(t, "chat-1", "user-1", "user-2")

	if err := repository.Save(cuocTroChuyen); err != nil {
		t.Fatal(err)
	}

	ketQua, err := repository.GetByID("chat-1")
	if err != nil {
		t.Fatal(err)
	}

	ketQua.NguoiThamGia[0] = "user-khac"

	duLieuGoc, err := repository.GetByID("chat-1")
	if err != nil {
		t.Fatal(err)
	}

	if duLieuGoc.NguoiThamGia[0] != "user-1" {
		t.Error("dữ liệu trong repository đã bị thay đổi")
	}
}

// TestRepositoryConcurrentSave ktra lưu nhiều cuộc hội thoại đồng thời
func TestRepositoryConcurrentSave(t *testing.T) {
	repository := NewChatRepository()

	const soLuong = 100

	var waitGroup sync.WaitGroup
	kenhLoi := make(chan error, soLuong)

	for i := 0; i < soLuong; i++ {
		waitGroup.Add(1)

		go func(viTri int) {
			defer waitGroup.Done()

			cuocTroChuyen, err := TaoCuocTroChuyen(
				fmt.Sprintf("chat-%d", viTri),
				fmt.Sprintf("user-a-%d", viTri),
				fmt.Sprintf("user-b-%d", viTri),
			)

			if err != nil {
				kenhLoi <- err
				return
			}

			if err := repository.Save(cuocTroChuyen); err != nil {
				kenhLoi <- err
			}
		}(i)
	}

	waitGroup.Wait()
	close(kenhLoi)

	for err := range kenhLoi {
		t.Errorf("lỗi khi lưu đồng thời: %v", err)
	}

	if len(repository.GetByNguoiDung("user-a-50")) != 1 {
		t.Error("không lưu đúng cuộc hội thoại")
	}
}
