package group

import (
	"testing"
	"time"
)

// taoNhomTest tạo nhóm mẫu để sử dụng trong các bài kiểm thử
func taoNhomTest(t *testing.T) Nhom {
	t.Helper()

	nhom, err := TaoNhom("nhom-1", "Nhóm học tập", "user-1")
	if err != nil {
		t.Fatalf("không thể tạo nhóm kiểm thử: %v", err)
	}

	return nhom
}

// TestTaoNhom ktra việc tạo nhóm mới
func TestTaoNhom(t *testing.T) {
	nhom, err := TaoNhom("nhom-1", "Nhóm học tập", "user-1")

	if err != nil {
		t.Fatalf("không mong đợi lỗi khi tạo nhóm: %v", err)
	}

	if !nhom.KiemTraHopLe() {
		t.Fatal("nhóm vừa tạo phải hợp lệ")
	}

	if nhom.TruongNhomID != "user-1" {
		t.Error("người tạo phải là trưởng nhóm")
	}

	if len(nhom.ThanhVien) != 1 {
		t.Error("nhóm mới phải có một thành viên")
	}
}

// TestTaoNhomThieuThongTin ktra dữ liệu đầu vào không hợp lệ
func TestTaoNhomThieuThongTin(t *testing.T) {
	cacTruongHop := []struct {
		ten        string
		id         string
		tenNhom    string
		truongNhom string
	}{
		{"thiếu ID", "", "Nhóm học tập", "user-1"},
		{"thiếu tên", "nhom-1", "", "user-1"},
		{"thiếu trưởng nhóm", "nhom-1", "Nhóm học tập", ""},
	}

	for _, truongHop := range cacTruongHop {
		t.Run(truongHop.ten, func(t *testing.T) {
			_, err := TaoNhom(truongHop.id, truongHop.tenNhom, truongHop.truongNhom)

			if err == nil {
				t.Error("phải trả về lỗi khi thiếu thông tin")
			}
		})
	}
}

// TestKiemTraHopLe ktra tính hợp lệ của nhóm
func TestKiemTraHopLe(t *testing.T) {
	nhom := taoNhomTest(t)

	if !nhom.KiemTraHopLe() {
		t.Error("nhóm hợp lệ nhưng kết quả kiểm tra không đúng")
	}

	nhom.TruongNhomID = "user-khac"

	if nhom.KiemTraHopLe() {
		t.Error("nhóm không hợp lệ khi trưởng nhóm không nằm trong danh sách thành viên")
	}
}

// TestCoThanhVien ktra thành viên có thuộc nhóm hay không
func TestCoThanhVien(t *testing.T) {
	nhom := taoNhomTest(t)

	if !nhom.CoThanhVien("user-1") {
		t.Error("phải tìm thấy trưởng nhóm")
	}

	if nhom.CoThanhVien("user-2") {
		t.Error("không được tìm thấy người chưa tham gia nhóm")
	}
}

// TestLayVaiTro ktra lấy vai trò thành viên
func TestLayVaiTro(t *testing.T) {
	nhom := taoNhomTest(t)

	vaiTro, tonTai := nhom.LayVaiTro("user-1")

	if !tonTai || vaiTro != VaiTroTruongNhom {
		t.Error("vai trò trưởng nhóm không chính xác")
	}

	_, tonTai = nhom.LayVaiTro("user-2")

	if tonTai {
		t.Error("không được tìm thấy vai trò của người ngoài nhóm")
	}
}

// TestThemThanhVien ktra thêm thành viên vào nhóm
func TestThemThanhVien(t *testing.T) {
	nhom := taoNhomTest(t)

	err := nhom.ThemThanhVien("user-1", "user-2")

	if err != nil {
		t.Fatalf("không mong đợi lỗi khi thêm thành viên: %v", err)
	}

	if !nhom.CoThanhVien("user-2") {
		t.Error("thành viên mới chưa được thêm vào nhóm")
	}

	vaiTro, _ := nhom.LayVaiTro("user-2")

	if vaiTro != VaiTroThanhVien {
		t.Error("thành viên mới phải có vai trò thành viên")
	}
}

// TestThemThanhVienTrung ktra không cho thêm thành viên trùng
func TestThemThanhVienTrung(t *testing.T) {
	nhom := taoNhomTest(t)

	err := nhom.ThemThanhVien("user-1", "user-1")

	if err != LoiThanhVienDaTonTai {
		t.Error("phải trả về lỗi khi thêm thành viên đã tồn tại")
	}
}

// TestThemThanhVienKhongCoQuyen ktra quyền thêm thành viên
func TestThemThanhVienKhongCoQuyen(t *testing.T) {
	nhom := taoNhomTest(t)

	err := nhom.ThemThanhVien("user-2", "user-3")

	if err != LoiKhongPhaiTruongNhom {
		t.Error("thành viên thường không được thêm người vào nhóm")
	}
}

// TestXoaThanhVien ktra trưởng nhóm xóa thành viên
func TestXoaThanhVien(t *testing.T) {
	nhom := taoNhomTest(t)
	_ = nhom.ThemThanhVien("user-1", "user-2")

	err := nhom.XoaThanhVien("user-1", "user-2")

	if err != nil {
		t.Fatalf("không mong đợi lỗi khi xóa thành viên: %v", err)
	}

	if nhom.CoThanhVien("user-2") {
		t.Error("thành viên vẫn còn trong nhóm sau khi bị xóa")
	}
}

// TestXoaTruongNhom ktra không cho trưởng nhóm tự xóa mình
func TestXoaTruongNhom(t *testing.T) {
	nhom := taoNhomTest(t)

	err := nhom.XoaThanhVien("user-1", "user-1")

	if err != LoiKhongTheTuXoaMinh {
		t.Error("trưởng nhóm không được tự xóa mình")
	}
}

// TestRoiNhom ktra thành viên tự rời nhóm
func TestRoiNhom(t *testing.T) {
	nhom := taoNhomTest(t)
	_ = nhom.ThemThanhVien("user-1", "user-2")

	err := nhom.RoiNhom("user-2")

	if err != nil {
		t.Fatalf("không mong đợi lỗi khi rời nhóm: %v", err)
	}

	if nhom.CoThanhVien("user-2") {
		t.Error("thành viên vẫn còn trong nhóm")
	}
}

// TestRoiNhomTruongNhom ktra trưởng nhóm phải chuyển quyền trước khi rời
func TestRoiNhomTruongNhom(t *testing.T) {
	nhom := taoNhomTest(t)

	err := nhom.RoiNhom("user-1")

	if err != LoiKhongTheTuXoaMinh {
		t.Error("trưởng nhóm không được rời nhóm khi chưa chuyển quyền")
	}
}

// TestChuyenQuyen ktra chuyển quyền trưởng nhóm
func TestChuyenQuyen(t *testing.T) {
	nhom := taoNhomTest(t)
	_ = nhom.ThemThanhVien("user-1", "user-2")

	err := nhom.ChuyenQuyen("user-1", "user-2")

	if err != nil {
		t.Fatalf("không mong đợi lỗi khi chuyển quyền: %v", err)
	}

	if nhom.TruongNhomID != "user-2" {
		t.Error("trưởng nhóm mới không chính xác")
	}

	vaiTroCu, _ := nhom.LayVaiTro("user-1")
	vaiTroMoi, _ := nhom.LayVaiTro("user-2")

	if vaiTroCu != VaiTroThanhVien || vaiTroMoi != VaiTroTruongNhom {
		t.Error("vai trò thành viên sau khi chuyển quyền không chính xác")
	}
}

// TestChuyenQuyenNguoiKhongTonTai ktra chuyển quyền cho người ngoài nhóm
func TestChuyenQuyenNguoiKhongTonTai(t *testing.T) {
	nhom := taoNhomTest(t)

	err := nhom.ChuyenQuyen("user-1", "user-2")

	if err != LoiKhongTheChuyenQuyen {
		t.Error("không được chuyển quyền cho người không thuộc nhóm")
	}
}

// TestCapNhatThoiGian ktra tgian cập nhật sau khi thay đổi nhóm
func TestCapNhatThoiGian(t *testing.T) {
	nhom := taoNhomTest(t)
	thoiGianCu := nhom.CapNhatLuc

	time.Sleep(time.Millisecond)

	err := nhom.ThemThanhVien("user-1", "user-2")

	if err != nil {
		t.Fatalf("không mong đợi lỗi: %v", err)
	}

	if !nhom.CapNhatLuc.After(thoiGianCu) {
		t.Error("thời gian cập nhật phải mới hơn thời gian trước đó")
	}
}
