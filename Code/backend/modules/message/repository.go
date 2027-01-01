package message

import (
	"errors"
	"sort"
	"sync"
)

// lỗi chung trong Message Repository.
var (
	ErrMessageNotFound = errors.New("không tìm thấy tin nhắn")
	ErrDuplicateID     = errors.New("mã tin nhắn đã tồn tại")
)

// MessageRepository quản lý tn trong bộ nhớ.
type MessageRepository struct {
	mu       sync.RWMutex
	messages map[string]Message
}

// NewMessageRepository khởi tạo repository mới.
func NewMessageRepository() *MessageRepository {
	return &MessageRepository{
		messages: make(map[string]Message),
	}
}

// lưu tn mới vào repository.
func (r *MessageRepository) Save(msg Message) error {
	// Kiểm tra dữ liệu tin nhắn trước khi lưu.
	if err := msg.IsValid(); err != nil {
		return err
	}

	// ID là thông tin bắt buộc để quản lý tn.
	if msg.ID == "" {
		return errors.New("mã tin nhắn không được để trống")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Không cho phép lưu hai tin nhắn có cùng ID.
	if _, exists := r.messages[msg.ID]; exists {
		return ErrDuplicateID
	}

	r.messages[msg.ID] = msg
	return nil
}

// GetByID tìm tn theo ID.
func (r *MessageRepository) GetByID(id string) (Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	msg, exists := r.messages[id]
	if !exists {
		return Message{}, ErrMessageNotFound
	}

	return msg, nil
}

// GetByChatID lấy lịch sử tn.
func (r *MessageRepository) GetByChatID(chatID string) []Message {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []Message

	for _, msg := range r.messages {
		if msg.ChatID == chatID {
			result = append(result, msg)
		}
	}

	// Sắp xếp tn theo thời gian tăng dần.
	sort.Slice(result, func(i, j int) bool {
		if result[i].CreatedAt.Equal(result[j].CreatedAt) {
			return result[i].ID < result[j].ID
		}

		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})

	return result
}

// Delete xóa một tn theo ID.
func (r *MessageRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.messages[id]; !exists {
		return ErrMessageNotFound
	}

	delete(r.messages, id)
	return nil
}

// UpdateStatus cập nhật trạng thái tn đã lưu
func (r *MessageRepository) UpdateStatus(id string, status MessageStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	msg, exists := r.messages[id]
	if !exists {
		return ErrMessageNotFound
	}
	if err := msg.UpdateStatus(status); err != nil {
		return err
	}
	r.messages[id] = msg
	return nil
}
