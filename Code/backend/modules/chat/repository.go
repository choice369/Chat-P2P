package chat

import (
	"errors"
	"sort"
	"strings"
	"sync"
)

//Các lỗi dùng chung trong Chat Repository
var (
	LoiKhongTimThayCuocTroChuyen = errors.New("không tìm thấy cuộc hội thoại")
	LoiTrungMaCuocTroChuyen      = errors.New("mã cuộc hội thoại đã tồn tại")
	LoiCuocTroChuyenDaTonTai     = errors.New("cuộc hội thoại giữa hai người đã tồn tại")
)

// ChatRepository quản lý các hội thoại trong bộ nhớ
type ChatRepository struct {
	mu               sync.RWMutex
	cacCuocTroChuyen map[string]CuocTroChuyen
}

//NewChatRepository khởi tạo repository mới
func NewChatRepository() *ChatRepository {
	return &ChatRepository{
		cacCuocTroChuyen: make(map[string]CuocTroChuyen),
	}
}

//SaoChepCuocTroChuyen tạo bản sao để tránh thay đổi dữ liệu đã lưu
func SaoChepCuocTroChuyen(c CuocTroChuyen) CuocTroChuyen {
	c.NguoiThamGia = append([]string(nil), c.NguoiThamGia...)
	return c
}

//Save lưu một cuộc hội thoại mới
func (r *ChatRepository) Save(c CuocTroChuyen) error {
	//Chuẩn hóa dữ liệu trước khi kiểm tra
	c.ID = strings.TrimSpace(c.ID)

	for i := range c.NguoiThamGia {
		c.NguoiThamGia[i] = strings.TrimSpace(c.NguoiThamGia[i])
	}

	if err := c.KiemTraHopLe(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Ktra mã cuộc hội thoại đã tồn tại.
	if _, exists := r.cacCuocTroChuyen[c.ID]; exists {
		return LoiTrungMaCuocTroChuyen
	}

	//Không cho phép tạo hai cuộc hội thoại giữa cùng một cặp người dùng
	for _, cuocTroChuyen := range r.cacCuocTroChuyen {
		if cungCapNguoiThamGia(cuocTroChuyen, c) {
			return LoiCuocTroChuyenDaTonTai
		}
	}

	r.cacCuocTroChuyen[c.ID] = SaoChepCuocTroChuyen(c)

	return nil
}

//GetByID tìm cuộc hội thoại theo mã
func (r *ChatRepository) GetByID(id string) (CuocTroChuyen, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	cuocTroChuyen, exists := r.cacCuocTroChuyen[strings.TrimSpace(id)]
	if !exists {
		return CuocTroChuyen{}, LoiKhongTimThayCuocTroChuyen
	}

	return SaoChepCuocTroChuyen(cuocTroChuyen), nil
}

//TimGiuaHaiNguoi tìm cuộc hội thoại giữa hai người dùng
func (r *ChatRepository) TimGiuaHaiNguoi(nguoiA, nguoiB string) (CuocTroChuyen, error) {
	nguoiA = strings.TrimSpace(nguoiA)
	nguoiB = strings.TrimSpace(nguoiB)

	if nguoiA == "" || nguoiB == "" || nguoiA == nguoiB {
		return CuocTroChuyen{}, LoiKhongTimThayCuocTroChuyen
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, cuocTroChuyen := range r.cacCuocTroChuyen {
		if cungCapNguoiThamGia(cuocTroChuyen, CuocTroChuyen{
			NguoiThamGia: []string{nguoiA, nguoiB},
		}) {
			return SaoChepCuocTroChuyen(cuocTroChuyen), nil
		}
	}

	return CuocTroChuyen{}, LoiKhongTimThayCuocTroChuyen
}

//GetByNguoiDung lấy ds hội thoại của một người dùng
func (r *ChatRepository) GetByNguoiDung(nguoiDungID string) []CuocTroChuyen {
	nguoiDungID = strings.TrimSpace(nguoiDungID)

	r.mu.RLock()
	defer r.mu.RUnlock()

	danhSach := make([]CuocTroChuyen, 0)

	if nguoiDungID == "" {
		return danhSach
	}

	for _, cuocTroChuyen := range r.cacCuocTroChuyen {
		if cuocTroChuyen.CoNguoiThamGia(nguoiDungID) {
			danhSach = append(danhSach, SaoChepCuocTroChuyen(cuocTroChuyen))
		}
	}

	//Cuộc hội thoại được cập nhật gần nhất hiển thị trước
	sort.Slice(danhSach, func(i, j int) bool {
		if danhSach[i].CapNhatLuc.Equal(danhSach[j].CapNhatLuc) {
			return danhSach[i].ID < danhSach[j].ID
		}

		return danhSach[i].CapNhatLuc.After(danhSach[j].CapNhatLuc)
	})

	return danhSach
}

//cungCapNguoiThamGia kiểm tra hai cuộc hội thoại có cùng một cặp người dùng
func cungCapNguoiThamGia(a, b CuocTroChuyen) bool {
	if len(a.NguoiThamGia) != 2 || len(b.NguoiThamGia) != 2 {
		return false
	}

	return (a.NguoiThamGia[0] == b.NguoiThamGia[0] &&
		a.NguoiThamGia[1] == b.NguoiThamGia[1]) ||
		(a.NguoiThamGia[0] == b.NguoiThamGia[1] &&
			a.NguoiThamGia[1] == b.NguoiThamGia[0])
}
