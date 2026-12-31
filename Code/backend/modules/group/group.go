package group

import (
	"errors"
	"strings"
	"time"
)

// VaiTro xác định quyền của tv trong nhóm
type VaiTro string

const (
	VaiTroTruongNhom VaiTro = "leader"
	VaiTroThanhVien  VaiTro = "member"
)

var (
	LoiNhomKhongHopLe        = errors.New("thông tin nhóm không hợp lệ")
	LoiThanhVienDaTonTai     = errors.New("thành viên đã tồn tại trong nhóm")
	LoiKhongPhaiTruongNhom   = errors.New("chỉ trưởng nhóm mới có quyền thực hiện")
	LoiKhongTimThayThanhVien = errors.New("không tìm thấy thành viên")
	LoiKhongTheTuXoaMinh     = errors.New("trưởng nhóm phải chuyển quyền trước khi rời nhóm")
	LoiKhongTheChuyenQuyen   = errors.New("không thể chuyển quyền cho thành viên không tồn tại")
)

// ThanhVien lưu thtin của một người trong nhóm
type ThanhVien struct {
	NguoiDungID string
	VaiTro      VaiTro
	ThamGiaLuc  time.Time
}

// Nhom lưu thtin chung và ds tv của nhóm
type Nhom struct {
	ID           string
	Ten          string
	TruongNhomID string
	ThanhVien    []ThanhVien
	TaoLuc       time.Time
	CapNhatLuc   time.Time
}

// TaoNhom tạo nhóm mới và tự động thêm người tạo làm trưởng nhóm
func TaoNhom(id, ten, truongNhomID string) (Nhom, error) {
	id = strings.TrimSpace(id)
	ten = strings.TrimSpace(ten)
	truongNhomID = strings.TrimSpace(truongNhomID)

	if id == "" || ten == "" || truongNhomID == "" {
		return Nhom{}, LoiNhomKhongHopLe
	}

	thoiGianHienTai := time.Now()

	nhom := Nhom{
		ID:           id,
		Ten:          ten,
		TruongNhomID: truongNhomID,
		ThanhVien: []ThanhVien{
			{
				NguoiDungID: truongNhomID,
				VaiTro:      VaiTroTruongNhom,
				ThamGiaLuc:  thoiGianHienTai,
			},
		},
		TaoLuc:     thoiGianHienTai,
		CapNhatLuc: thoiGianHienTai,
	}

	return nhom, nil
}

// KiemTraHopLe ktra thông tin nhóm và vai trò của các thành viên
func (n Nhom) KiemTraHopLe() bool {
	if strings.TrimSpace(n.ID) == "" ||
		strings.TrimSpace(n.Ten) == "" ||
		strings.TrimSpace(n.TruongNhomID) == "" ||
		len(n.ThanhVien) == 0 ||
		n.TaoLuc.IsZero() ||
		n.CapNhatLuc.IsZero() ||
		n.CapNhatLuc.Before(n.TaoLuc) {
		return false
	}

	soTruongNhom := 0
	daGap := make(map[string]bool)

	for _, thanhVien := range n.ThanhVien {
		if strings.TrimSpace(thanhVien.NguoiDungID) == "" ||
			thanhVien.ThamGiaLuc.IsZero() ||
			daGap[thanhVien.NguoiDungID] {
			return false
		}

		daGap[thanhVien.NguoiDungID] = true

		if thanhVien.VaiTro == VaiTroTruongNhom {
			soTruongNhom++

			if thanhVien.NguoiDungID != n.TruongNhomID {
				return false
			}
		} else if thanhVien.VaiTro != VaiTroThanhVien {
			return false
		}
	}

	return soTruongNhom == 1 && daGap[n.TruongNhomID]
}

// CoThanhVien ktra người dùng có thuộc nhóm hay không
func (n *Nhom) CoThanhVien(nguoiDungID string) bool {
	nguoiDungID = strings.TrimSpace(nguoiDungID)

	for _, thanhVien := range n.ThanhVien {
		if thanhVien.NguoiDungID == nguoiDungID {
			return true
		}
	}

	return false
}

// LayVaiTro lấy vai trò của người dùng trong nhóm
func (n *Nhom) LayVaiTro(nguoiDungID string) (VaiTro, bool) {
	nguoiDungID = strings.TrimSpace(nguoiDungID)

	for _, thanhVien := range n.ThanhVien {
		if thanhVien.NguoiDungID == nguoiDungID {
			return thanhVien.VaiTro, true
		}
	}

	return "", false
}

// ThemThanhVien cho phép trưởng nhóm thêm người dùng mới
func (n *Nhom) ThemThanhVien(nguoiThucHien, nguoiMoi string) error {
	nguoiThucHien = strings.TrimSpace(nguoiThucHien)
	nguoiMoi = strings.TrimSpace(nguoiMoi)

	if nguoiThucHien != n.TruongNhomID {
		return LoiKhongPhaiTruongNhom
	}

	if nguoiMoi == "" {
		return LoiNhomKhongHopLe
	}

	if n.CoThanhVien(nguoiMoi) {
		return LoiThanhVienDaTonTai
	}

	n.ThanhVien = append(n.ThanhVien, ThanhVien{
		NguoiDungID: nguoiMoi,
		VaiTro:      VaiTroThanhVien,
		ThamGiaLuc:  time.Now(),
	})

	n.CapNhatLuc = time.Now()

	return nil
}

// XoaThanhVien cho phép trưởng nhóm xóa một thành viên khỏi nhóm
func (n *Nhom) XoaThanhVien(nguoiThucHien, nguoiCanXoa string) error {
	nguoiThucHien = strings.TrimSpace(nguoiThucHien)
	nguoiCanXoa = strings.TrimSpace(nguoiCanXoa)

	if nguoiThucHien != n.TruongNhomID {
		return LoiKhongPhaiTruongNhom
	}

	if nguoiCanXoa == n.TruongNhomID {
		return LoiKhongTheTuXoaMinh
	}

	for i, thanhVien := range n.ThanhVien {
		if thanhVien.NguoiDungID == nguoiCanXoa {
			n.ThanhVien = append(n.ThanhVien[:i], n.ThanhVien[i+1:]...)
			n.CapNhatLuc = time.Now()
			return nil
		}
	}

	return LoiKhongTimThayThanhVien
}

// RoiNhom cho phép thành viên tự rời khỏi nhóm
func (n *Nhom) RoiNhom(nguoiDungID string) error {
	nguoiDungID = strings.TrimSpace(nguoiDungID)

	if nguoiDungID == n.TruongNhomID {
		return LoiKhongTheTuXoaMinh
	}

	for i, thanhVien := range n.ThanhVien {
		if thanhVien.NguoiDungID == nguoiDungID {
			n.ThanhVien = append(n.ThanhVien[:i], n.ThanhVien[i+1:]...)
			n.CapNhatLuc = time.Now()
			return nil
		}
	}

	return LoiKhongTimThayThanhVien
}

// ChuyenQuyen chuyển quyền trưởng nhóm cho một thành viên khác
func (n *Nhom) ChuyenQuyen(nguoiThucHien, truongNhomMoi string) error {
	nguoiThucHien = strings.TrimSpace(nguoiThucHien)
	truongNhomMoi = strings.TrimSpace(truongNhomMoi)

	if nguoiThucHien != n.TruongNhomID {
		return LoiKhongPhaiTruongNhom
	}

	if !n.CoThanhVien(truongNhomMoi) {
		return LoiKhongTheChuyenQuyen
	}

	for i := range n.ThanhVien {
		if n.ThanhVien[i].NguoiDungID == n.TruongNhomID {
			n.ThanhVien[i].VaiTro = VaiTroThanhVien
		}

		if n.ThanhVien[i].NguoiDungID == truongNhomMoi {
			n.ThanhVien[i].VaiTro = VaiTroTruongNhom
		}
	}

	n.TruongNhomID = truongNhomMoi
	n.CapNhatLuc = time.Now()

	return nil
}
