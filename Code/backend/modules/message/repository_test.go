package message

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

// Tạo tin nhắn mẫu phục vụ kiểm thử.
func createTestMessage(id, chatID, content string) Message {
	return Message{
		ID:        id,
		ChatID:    chatID,
		SenderID:  "user001",
		Content:   content,
		Status:    StatusPending,
		CreatedAt: time.Now(),
	}
}

// Kiểm tra lưu và tìm tin nhắn theo ID.
func TestRepositorySaveAndGetByID(t *testing.T) {
	repo := NewMessageRepository()
	msg := createTestMessage("msg001", "chat001", "Xin chào!")

	if err := repo.Save(msg); err != nil {
		t.Fatalf("Không thể lưu tin nhắn: %v", err)
	}

	got, err := repo.GetByID("msg001")
	if err != nil {
		t.Fatalf("Không thể tìm tin nhắn: %v", err)
	}

	if got.Content != msg.Content {
		t.Errorf("Nội dung không khớp: got %q, want %q", got.Content, msg.Content)
	}
}

// Kiểm tra không cho phép lưu tin nhắn trùng ID.
func TestRepositorySaveDuplicateID(t *testing.T) {
	repo := NewMessageRepository()
	msg := createTestMessage("msg001", "chat001", "Xin chào!")

	if err := repo.Save(msg); err != nil {
		t.Fatalf("Không thể lưu tin nhắn đầu tiên: %v", err)
	}

	err := repo.Save(msg)
	if !errors.Is(err, ErrDuplicateID) {
		t.Errorf("Mong đợi ErrDuplicateID, nhận được: %v", err)
	}
}

// Kiểm tra không cho phép lưu tin nhắn thiếu ID.
func TestRepositorySaveWithoutID(t *testing.T) {
	repo := NewMessageRepository()
	msg := createTestMessage("", "chat001", "Xin chào!")

	err := repo.Save(msg)
	if err == nil {
		t.Error("Phải trả về lỗi khi ID bị trống")
	}
}

// Kiểm tra tìm tin nhắn không tồn tại.
func TestRepositoryGetNotFound(t *testing.T) {
	repo := NewMessageRepository()

	_, err := repo.GetByID("unknown")
	if !errors.Is(err, ErrMessageNotFound) {
		t.Errorf("Mong đợi ErrMessageNotFound, nhận được: %v", err)
	}
}

// Kiểm tra lấy lịch sử tin nhắn theo ChatID.
func TestRepositoryGetByChatID(t *testing.T) {
	repo := NewMessageRepository()
	baseTime := time.Now()

	messages := []Message{
		createTestMessage("msg003", "chat001", "Tin nhắn thứ ba"),
		createTestMessage("msg001", "chat001", "Tin nhắn thứ nhất"),
		createTestMessage("msg002", "chat002", "Cuộc hội thoại khác"),
		createTestMessage("msg004", "chat001", "Tin nhắn thứ hai"),
	}

	// Thiết lập thời gian để kiểm tra thứ tự lịch sử.
	messages[0].CreatedAt = baseTime.Add(2 * time.Minute)
	messages[1].CreatedAt = baseTime
	messages[2].CreatedAt = baseTime.Add(time.Minute)
	messages[3].CreatedAt = baseTime.Add(time.Minute)

	for _, msg := range messages {
		if err := repo.Save(msg); err != nil {
			t.Fatalf("Không thể lưu tin nhắn: %v", err)
		}
	}

	got := repo.GetByChatID("chat001")

	if len(got) != 3 {
		t.Fatalf("Số lượng tin nhắn không đúng: got %d, want 3", len(got))
	}

	expectedIDs := []string{"msg001", "msg004", "msg003"}

	for i, msg := range got {
		if msg.ID != expectedIDs[i] {
			t.Errorf("Vị trí %d: got %s, want %s", i, msg.ID, expectedIDs[i])
		}
	}
}

// Kiểm tra xóa tin nhắn.
func TestRepositoryDelete(t *testing.T) {
	repo := NewMessageRepository()
	msg := createTestMessage("msg001", "chat001", "Xin chào!")

	if err := repo.Save(msg); err != nil {
		t.Fatalf("Không thể lưu tin nhắn: %v", err)
	}

	if err := repo.Delete("msg001"); err != nil {
		t.Fatalf("Không thể xóa tin nhắn: %v", err)
	}

	_, err := repo.GetByID("msg001")
	if !errors.Is(err, ErrMessageNotFound) {
		t.Errorf("Tin nhắn vẫn tồn tại sau khi xóa")
	}
}

// Kiểm tra xóa tin nhắn không tồn tại.
func TestRepositoryDeleteNotFound(t *testing.T) {
	repo := NewMessageRepository()

	err := repo.Delete("unknown")
	if !errors.Is(err, ErrMessageNotFound) {
		t.Errorf("Mong đợi ErrMessageNotFound, nhận được: %v", err)
	}
}

// Kiểm tra repository khi nhiều goroutine cùng lưu tin nhắn.
func TestRepositoryConcurrentSave(t *testing.T) {
	repo := NewMessageRepository()

	const totalMessages = 100

	var wg sync.WaitGroup

	for i := 0; i < totalMessages; i++ {
		wg.Add(1)

		go func(index int) {
			defer wg.Done()

			id := fmt.Sprintf("msg%03d", index)
			msg := createTestMessage(id, "chat001", "Tin nhắn kiểm thử")

			if err := repo.Save(msg); err != nil {
				t.Errorf("Không thể lưu tin nhắn %s: %v", id, err)
			}
		}(i)
	}

	wg.Wait()

	got := repo.GetByChatID("chat001")

	if len(got) != totalMessages {
		t.Errorf("Số tin nhắn không đúng: got %d, want %d", len(got), totalMessages)
	}
}
