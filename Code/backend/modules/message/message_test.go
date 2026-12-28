package message

import (
	"testing"
	"time"
)

// Kiểm tra tạo tin nhắn mới thành công.
func TestNewMessage(t *testing.T) {
	msg, err := NewMessage("chat001", "user001", "Xin chào!")

	if err != nil {
		t.Fatalf("Không mong đợi lỗi: %v", err)
	}

	if msg.ChatID != "chat001" {
		t.Errorf("ChatID không đúng")
	}

	if msg.SenderID != "user001" {
		t.Errorf("SenderID không đúng")
	}

	if msg.Content != "Xin chào!" {
		t.Errorf("Nội dung tin nhắn không đúng")
	}

	if msg.Status != StatusPending {
		t.Errorf("Trạng thái ban đầu không đúng")
	}

	if msg.CreatedAt.IsZero() {
		t.Errorf("Thời gian tạo tin nhắn không hợp lệ")
	}
}

// Kiểm tra không cho phép tạo tin nhắn thiếu thtin.
func TestNewMessageInvalidData(t *testing.T) {
	_, err := NewMessage("", "user001", "Xin chào!")

	if err == nil {
		t.Errorf("Phải trả về lỗi khi mã cuộc hội thoại bị trống")
	}

	_, err = NewMessage("chat001", "", "Xin chào!")

	if err == nil {
		t.Errorf("Phải trả về lỗi khi mã người gửi bị trống")
	}

	_, err = NewMessage("chat001", "user001", "   ")

	if err == nil {
		t.Errorf("Phải trả về lỗi khi nội dung bị trống")
	}
}

// Kiểm tra cập nhật trạng thái tn.
func TestUpdateStatus(t *testing.T) {
	msg, err := NewMessage("chat001", "user001", "Xin chào!")

	if err != nil {
		t.Fatalf("Không thể tạo tin nhắn: %v", err)
	}

	err = msg.UpdateStatus(StatusSent)

	if err != nil {
		t.Fatalf("Không thể cập nhật trạng thái: %v", err)
	}

	if msg.Status != StatusSent {
		t.Errorf("Trạng thái tin nhắn chưa được cập nhật")
	}
}

// Kiểm tra không cho phép cập nhật trạng thái không hợp lệ.
func TestUpdateInvalidStatus(t *testing.T) {
	msg, _ := NewMessage("chat001", "user001", "Xin chào!")

	err := msg.UpdateStatus("unknown")

	if err == nil {
		t.Errorf("Phải trả về lỗi với trạng thái không hợp lệ")
	}
}

// Kiểm tra dữ liệu tin nhắn hợp lệ.
func TestMessageIsValid(t *testing.T) {
	msg := Message{
		ID:        "msg001",
		ChatID:    "chat001",
		SenderID:  "user001",
		Content:   "Xin chào!",
		Status:    StatusPending,
		CreatedAt: time.Now(),
	}

	if err := msg.IsValid(); err != nil {
		t.Errorf("Tin nhắn hợp lệ nhưng nhận được lỗi: %v", err)
	}
}
