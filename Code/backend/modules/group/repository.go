package group

import (
	"errors"
	"sort"
	"strings"
	"sync"
)

var (
	LoiKhongTimThayNhom = errors.New("không tìm thấy nhóm")
	LoiTrungMaNhom      = errors.New("mã nhóm đã tồn tại")
)

// GroupRepository quản lý dữ liệu nhóm trong bộ nhớ
type GroupRepository struct {
	mu   sync.RWMutex
	nhom map[string]Nhom
}

// NewGroupRepository tạo repository mới
func NewGroupRepository() *GroupRepository {
	return &GroupRepository{
		nhom: make(map[string]Nhom),
	}
}

// SaoChepNhom tạo bản sao để tránh thay đổi dữ liệu gốc ngoài repository
func SaoChepNhom(n Nhom) Nhom {
	banSao := n
	banSao.ThanhVien = append([]ThanhVien(nil), n.ThanhVien...)
	return banSao
}

// Save lưu nhóm mới vào repository
func (r *GroupRepository) Save(n Nhom) error {
	n = SaoChepNhom(n)

	n.ID = strings.TrimSpace(n.ID)
	n.Ten = strings.TrimSpace(n.Ten)
	n.TruongNhomID = strings.TrimSpace(n.TruongNhomID)

	for i := range n.ThanhVien {
		n.ThanhVien[i].NguoiDungID = strings.TrimSpace(n.ThanhVien[i].NguoiDungID)
	}

	if !n.KiemTraHopLe() {
		return LoiNhomKhongHopLe
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, tonTai := r.nhom[n.ID]; tonTai {
		return LoiTrungMaNhom
	}

	r.nhom[n.ID] = SaoChepNhom(n)

	return nil
}

// GetByID tìm nhóm theo mã nhóm
func (r *GroupRepository) GetByID(id string) (Nhom, error) {
	id = strings.TrimSpace(id)

	r.mu.RLock()
	defer r.mu.RUnlock()

	nhom, tonTai := r.nhom[id]
	if !tonTai {
		return Nhom{}, LoiKhongTimThayNhom
	}

	return SaoChepNhom(nhom), nil
}

// GetByNguoiDung lấy ds nhóm mà người dùng tham gia
func (r *GroupRepository) GetByNguoiDung(nguoiDungID string) []Nhom {
	nguoiDungID = strings.TrimSpace(nguoiDungID)

	r.mu.RLock()
	defer r.mu.RUnlock()

	danhSach := make([]Nhom, 0)

	for _, nhom := range r.nhom {
		if nhom.CoThanhVien(nguoiDungID) {
			danhSach = append(danhSach, SaoChepNhom(nhom))
		}
	}

	// sắp xếp nhóm được cập nhật gần nhất lên trước
	sort.Slice(danhSach, func(i, j int) bool {
		if danhSach[i].CapNhatLuc.Equal(danhSach[j].CapNhatLuc) {
			return danhSach[i].ID < danhSach[j].ID
		}

		return danhSach[i].CapNhatLuc.After(danhSach[j].CapNhatLuc)
	})

	return danhSach
}

// Delete xóa nhóm khỏi repository
func (r *GroupRepository) Delete(id string) error {
	id = strings.TrimSpace(id)

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, tonTai := r.nhom[id]; !tonTai {
		return LoiKhongTimThayNhom
	}

	delete(r.nhom, id)

	return nil
}
