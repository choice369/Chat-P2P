package message

import (
	"testing"

	"github.com/choice369/Chat-P2P/backend/modules/chat"
)

// taoDuLieuServiceTest tạo dữ liệu kiểm thử service
func taoDuLieuServiceTest(t *testing.T) (*Service, *MessageRepository) {
	t.Helper()

	messageRepo := NewMessageRepository()
	chatRepo := chat.NewChatRepository()

	cuocTroChuyen, err := chat.TaoCuocTroChuyen(
		"chat-1",
		"user-1",
		"user-2",
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := chatRepo.Save(cuocTroChuyen); err != nil {
		t.Fatal(err)
	}

	service := NewService(messageRepo, chatRepo)

	return service, messageRepo
}

func TestGuiTinNhan(t *testing.T) {
	service, repo := taoDuLieuServiceTest(t)

	tinNhan, err := service.GuiTinNhan(
		"msg-1",
		"chat-1",
		"user-1",
		"Xin chào",
	)

	if err != nil {
		t.Fatal(err)
	}

	if tinNhan.ID != "msg-1" {
		t.Errorf("ID không đúng: %s", tinNhan.ID)
	}

	if tinNhan.Status != StatusPending {
		t.Errorf("Trạng thái không đúng: %s", tinNhan.Status)
	}

	_, err = repo.GetByID("msg-1")
	if err != nil {
		t.Errorf("Tin nhắn chưa được lưu: %v", err)
	}
}

func TestGuiTinNhanKhongPhaiThanhVien(t *testing.T) {
	service, _ := taoDuLieuServiceTest(t)

	_, err := service.GuiTinNhan(
		"msg-1",
		"chat-1",
		"user-3",
		"Xin chào",
	)

	if err == nil {
		t.Error("phải báo lỗi khi người gửi không thuộc cuộc trò chuyện")
	}
}

func TestGuiTinNhanCuocTroChuyenKhongTonTai(t *testing.T) {
	service, _ := taoDuLieuServiceTest(t)

	_, err := service.GuiTinNhan(
		"msg-1",
		"chat-2",
		"user-1",
		"Xin chào",
	)

	if err == nil {
		t.Error("phải báo lỗi khi cuộc trò chuyện không tồn tại")
	}
}

func TestGuiTinNhanNoiDungTrong(t *testing.T) {
	service, _ := taoDuLieuServiceTest(t)

	_, err := service.GuiTinNhan(
		"msg-1",
		"chat-1",
		"user-1",
		"   ",
	)

	if err == nil {
		t.Error("phải báo lỗi khi nội dung tin nhắn trống")
	}
}

func TestGuiTinNhanTrungID(t *testing.T) {
	service, _ := taoDuLieuServiceTest(t)

	_, err := service.GuiTinNhan(
		"msg-1",
		"chat-1",
		"user-1",
		"Tin nhắn thứ nhất",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.GuiTinNhan(
		"msg-1",
		"chat-1",
		"user-2",
		"Tin nhắn thứ hai",
	)

	if err != ErrDuplicateID {
		t.Errorf("mong đợi lỗi ID trùng, nhận được: %v", err)
	}
}

func TestLayLichSuTinNhan(t *testing.T) {
	service, _ := taoDuLieuServiceTest(t)

	_, err := service.GuiTinNhan("msg-1", "chat-1", "user-1", "Xin chào")
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.GuiTinNhan("msg-2", "chat-1", "user-2", "Chào bạn")
	if err != nil {
		t.Fatal(err)
	}

	danhSach, err := service.LayLichSuTinNhan("chat-1", "user-1")
	if err != nil {
		t.Fatal(err)
	}

	if len(danhSach) != 2 {
		t.Errorf("số tin nhắn không đúng, nhận được: %d", len(danhSach))
	}
}

func TestLayLichSuTinNhanKhongPhaiThanhVien(t *testing.T) {
	service, _ := taoDuLieuServiceTest(t)

	_, err := service.LayLichSuTinNhan("chat-1", "user-3")

	if err == nil {
		t.Error("phải báo lỗi khi người dùng không thuộc cuộc trò chuyện")
	}
}

func TestCapNhatTrangThai(t *testing.T) {
	service, repo := taoDuLieuServiceTest(t)

	_, err := service.GuiTinNhan(
		"msg-1",
		"chat-1",
		"user-1",
		"Xin chào",
	)
	if err != nil {
		t.Fatal(err)
	}

	err = service.CapNhatTrangThai("msg-1", StatusSent)
	if err != nil {
		t.Fatal(err)
	}

	tinNhan, err := repo.GetByID("msg-1")
	if err != nil {
		t.Fatal(err)
	}

	if tinNhan.Status != StatusSent {
		t.Errorf("trạng thái không được cập nhật: %s", tinNhan.Status)
	}
}

func TestCapNhatTrangThaiTinNhanKhongTonTai(t *testing.T) {
	service, _ := taoDuLieuServiceTest(t)

	err := service.CapNhatTrangThai("msg-99", StatusSent)

	if err != ErrMessageNotFound {
		t.Errorf("mong đợi lỗi không tìm thấy tin nhắn, nhận được: %v", err)
	}
}

func TestCapNhatTrangThaiKhongHopLe(t *testing.T) {
	service, _ := taoDuLieuServiceTest(t)

	_, err := service.GuiTinNhan(
		"msg-1",
		"chat-1",
		"user-1",
		"Xin chào",
	)
	if err != nil {
		t.Fatal(err)
	}

	err = service.CapNhatTrangThai("msg-1", "unknown")

	if err == nil {
		t.Error("phải báo lỗi khi trạng thái không hợp lệ")
	}
}
