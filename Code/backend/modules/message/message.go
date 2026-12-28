package message

import (
	"errors"
	"strings"
	"time"
)

// MessageStatus trạng thái htại của tin nhắn.
type MessageStatus string

const (
	StatusPending   MessageStatus = "pending"   // Đang chờ gửi
	StatusSent      MessageStatus = "sent"      // Đã gửi
	StatusDelivered MessageStatus = "delivered" // Đã đến thiết bị người nhận
	StatusRead      MessageStatus = "read"      // Người nhận đã đọc
	StatusFailed    MessageStatus = "failed"    // Gửi thất bại
)

// Message lưu trữ ttin của một tn.
type Message struct {
	ID        string        `json:"id"`         // Mã tin nhắn
	ChatID    string        `json:"chat_id"`    // Mã cuộc hội thoại
	SenderID  string        `json:"sender_id"`  // Mã người gửi
	Content   string        `json:"content"`    // Nội dung tin nhắn
	Status    MessageStatus `json:"status"`     // Trạng thái tin nhắn
	CreatedAt time.Time     `json:"created_at"` // Thời gian tạo tin nhắn
}

// NewMessage tạo một tn mới.
func NewMessage(chatID, senderID, content string) (Message, error) {
	// Kiểm tra thtin đầu vào.
	if strings.TrimSpace(chatID) == "" {
		return Message{}, errors.New("mã cuộc hội thoại không được để trống")
	}

	if strings.TrimSpace(senderID) == "" {
		return Message{}, errors.New("mã người gửi không được để trống")
	}

	if strings.TrimSpace(content) == "" {
		return Message{}, errors.New("nội dung tin nhắn không được để trống")
	}

	// Khởi tạo tin nhắn mới.
	return Message{
		ChatID:    chatID,
		SenderID:  senderID,
		Content:   content,
		Status:    StatusPending,
		CreatedAt: time.Now(),
	}, nil
}

// UpdateStatus cập nhật trạng thái tn.
func (m *Message) UpdateStatus(status MessageStatus) error {
	switch status {
	case StatusPending, StatusSent, StatusDelivered, StatusRead, StatusFailed:
		m.Status = status
		return nil
	default:
		return errors.New("trạng thái tin nhắn không hợp lệ")
	}
}

// IsValid kiểm tra thông tin của tn.
func (m Message) IsValid() error {
	if strings.TrimSpace(m.ChatID) == "" {
		return errors.New("mã cuộc hội thoại không hợp lệ")
	}

	if strings.TrimSpace(m.SenderID) == "" {
		return errors.New("mã người gửi không hợp lệ")
	}

	if strings.TrimSpace(m.Content) == "" {
		return errors.New("nội dung tin nhắn không hợp lệ")
	}

	switch m.Status {
	case StatusPending, StatusSent, StatusDelivered, StatusRead, StatusFailed:
		return nil
	default:
		return errors.New("trạng thái tin nhắn không hợp lệ")
	}
}
