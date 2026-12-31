package group

import (
	"sync"
	"testing"
	"time"
)

// taoRepositoryTest tạo repository mẫu để sử dụng trong các bài kiểm thử
func taoRepositoryTest() *GroupRepository {
	return NewGroupRepository()
}

// taoDuLieuNhomTest tạo nhóm mẫu để lưu vào repository
func taoDuLieuNhomTest(t *testing.T, id, ten, truongNhomID string) Nhom {
	t.Helper()

	nhom, err := TaoNhom(id, ten, truongNhomID)
	if err != nil {
		t.Fatalf("không thể tạo nhóm kiểm thử: %v", err)
	}

	return nhom
}

// TestNewGroupRepository ktra khởi tạo repository
func TestNewGroupRepository(t *testing.T) {
	repo := taoRepositoryTest()

	if repo == nil {
		t.Fatal("repository không được nil")
	}

	if repo.nhom == nil {
		t.Fatal("danh sách nhóm chưa được khởi tạo")
	}
}

// TestGroupRepositorySave ktra lưu nhóm
func TestGroupRepositorySave(t *testing.T) {
	repo := taoRepositoryTest()
	nhom := taoDuLieuNhomTest(t, "nhom-1", "Nhóm học tập", "user-1")

	err := repo.Save(nhom)

	if err != nil {
		t.Fatalf("không mong đợi lỗi khi lưu nhóm: %v", err)
	}

	nhomDaLuu, err := repo.GetByID("nhom-1")

	if err != nil {
		t.Fatalf("không tìm thấy nhóm vừa lưu: %v", err)
	}

	if nhomDaLuu.Ten != "Nhóm học tập" {
		t.Error("tên nhóm sau khi lưu không chính xác")
	}
}

// TestGroupRepositorySaveTrungID ktra không cho lưu nhóm trùng mã
func TestGroupRepositorySaveTrungID(t *testing.T) {
	repo := taoRepositoryTest()
	nhom := taoDuLieuNhomTest(t, "nhom-1", "Nhóm học tập", "user-1")

	if err := repo.Save(nhom); err != nil {
		t.Fatalf("không mong đợi lỗi khi lưu nhóm đầu tiên: %v", err)
	}

	err := repo.Save(nhom)

	if err != LoiTrungMaNhom {
		t.Error("phải trả về lỗi khi lưu nhóm trùng mã")
	}
}

// TestGroupRepositorySaveKhongHopLe ktra không lưu nhóm không hợp lệ
func TestGroupRepositorySaveKhongHopLe(t *testing.T) {
	repo := taoRepositoryTest()

	nhom := Nhom{
		ID:  "nhom-1",
		Ten: "Nhóm học tập",
	}

	err := repo.Save(nhom)

	if err != LoiNhomKhongHopLe {
		t.Error("phải trả về lỗi khi lưu nhóm không hợp lệ")
	}
}

// TestGroupRepositoryGetByID ktra tìm nhóm theo mã
func TestGroupRepositoryGetByID(t *testing.T) {
	repo := taoRepositoryTest()
	nhom := taoDuLieuNhomTest(t, "nhom-1", "Nhóm học tập", "user-1")

	_ = repo.Save(nhom)

	nhomTimDuoc, err := repo.GetByID("nhom-1")

	if err != nil {
		t.Fatalf("không mong đợi lỗi khi tìm nhóm: %v", err)
	}

	if nhomTimDuoc.ID != "nhom-1" {
		t.Error("mã nhóm tìm được không chính xác")
	}
}

// TestGroupRepositoryGetByIDKhongTonTai ktra tìm nhóm không tồn tại
func TestGroupRepositoryGetByIDKhongTonTai(t *testing.T) {
	repo := taoRepositoryTest()

	_, err := repo.GetByID("nhom-khong-ton-tai")

	if err != LoiKhongTimThayNhom {
		t.Error("phải trả về lỗi khi nhóm không tồn tại")
	}
}

// TestGroupRepositoryGetByNguoiDung ktra lấy danh sách nhóm của người dùng
func TestGroupRepositoryGetByNguoiDung(t *testing.T) {
	repo := taoRepositoryTest()

	nhomMot := taoDuLieuNhomTest(t, "nhom-1", "Nhóm một", "user-1")
	nhomHai := taoDuLieuNhomTest(t, "nhom-2", "Nhóm hai", "user-1")
	nhomBa := taoDuLieuNhomTest(t, "nhom-3", "Nhóm ba", "user-2")

	// thiết lập tgian kiểm thử hợp lệ
	thoiGianGoc := time.Now().Add(-3 * time.Hour)

	nhomMot.TaoLuc = thoiGianGoc
	nhomMot.CapNhatLuc = thoiGianGoc.Add(time.Hour)

	nhomHai.TaoLuc = thoiGianGoc
	nhomHai.CapNhatLuc = thoiGianGoc.Add(2 * time.Hour)

	nhomBa.TaoLuc = thoiGianGoc
	nhomBa.CapNhatLuc = thoiGianGoc.Add(30 * time.Minute)

	_ = repo.Save(nhomMot)
	_ = repo.Save(nhomHai)
	_ = repo.Save(nhomBa)

	danhSach := repo.GetByNguoiDung("user-1")

	if len(danhSach) != 2 {
		t.Fatalf("mong đợi 2 nhóm, nhận được %d", len(danhSach))
	}

	if danhSach[0].ID != "nhom-2" {
		t.Error("nhóm được cập nhật gần nhất phải đứng đầu")
	}

	if danhSach[1].ID != "nhom-1" {
		t.Error("thứ tự danh sách nhóm không chính xác")
	}
}

// TestGroupRepositoryGetByNguoiDungKhongCoNhom ktra người dùng chưa tham gia nhóm
func TestGroupRepositoryGetByNguoiDungKhongCoNhom(t *testing.T) {
	repo := taoRepositoryTest()

	danhSach := repo.GetByNguoiDung("user-1")

	if len(danhSach) != 0 {
		t.Error("danh sách phải rỗng khi người dùng chưa tham gia nhóm")
	}
}

// TestGroupRepositoryDelete ktra xóa nhóm
func TestGroupRepositoryDelete(t *testing.T) {
	repo := taoRepositoryTest()
	nhom := taoDuLieuNhomTest(t, "nhom-1", "Nhóm học tập", "user-1")

	_ = repo.Save(nhom)

	err := repo.Delete("nhom-1")

	if err != nil {
		t.Fatalf("không mong đợi lỗi khi xóa nhóm: %v", err)
	}

	_, err = repo.GetByID("nhom-1")

	if err != LoiKhongTimThayNhom {
		t.Error("nhóm vẫn tồn tại sau khi xóa")
	}
}

// TestGroupRepositoryDeleteKhongTonTai ktra xóa nhóm không tồn tại
func TestGroupRepositoryDeleteKhongTonTai(t *testing.T) {
	repo := taoRepositoryTest()

	err := repo.Delete("nhom-khong-ton-tai")

	if err != LoiKhongTimThayNhom {
		t.Error("phải trả về lỗi khi xóa nhóm không tồn tại")
	}
}

// TestSaoChepNhom ktra bản sao không làm thay đổi dữ liệu gốc
func TestSaoChepNhom(t *testing.T) {
	repo := taoRepositoryTest()
	nhom := taoDuLieuNhomTest(t, "nhom-1", "Nhóm học tập", "user-1")

	_ = repo.Save(nhom)

	nhomLayRa, err := repo.GetByID("nhom-1")
	if err != nil {
		t.Fatalf("không mong đợi lỗi: %v", err)
	}

	nhomLayRa.Ten = "Tên đã thay đổi bên ngoài"
	nhomLayRa.ThanhVien[0].NguoiDungID = "user-khac"

	nhomGoc, err := repo.GetByID("nhom-1")
	if err != nil {
		t.Fatalf("không mong đợi lỗi: %v", err)
	}

	if nhomGoc.Ten != "Nhóm học tập" {
		t.Error("tên nhóm gốc đã bị thay đổi")
	}

	if nhomGoc.ThanhVien[0].NguoiDungID != "user-1" {
		t.Error("danh sách thành viên gốc đã bị thay đổi")
	}
}

// TestGroupRepositoryConcurrentSave ktra lưu nhiều nhóm đồng thời
func TestGroupRepositoryConcurrentSave(t *testing.T) {
	repo := taoRepositoryTest()

	var waitGroup sync.WaitGroup

	for i := 0; i < 100; i++ {
		waitGroup.Add(1)

		go func(i int) {
			defer waitGroup.Done()

			id := "nhom-" + time.Now().Add(time.Duration(i)).Format("150405.000000000")

			nhom, err := TaoNhom(id, "Nhóm kiểm thử", "user-1")
			if err != nil {
				t.Errorf("không thể tạo nhóm: %v", err)
				return
			}

			if err := repo.Save(nhom); err != nil {
				t.Errorf("không thể lưu nhóm: %v", err)
			}
		}(i)
	}

	waitGroup.Wait()

	repo.mu.RLock()
	soNhom := len(repo.nhom)
	repo.mu.RUnlock()

	if soNhom != 100 {
		t.Errorf("mong đợi 100 nhóm, nhận được %d", soNhom)
	}
}
