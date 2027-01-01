package message

import (
	"errors"
	"strings"

	"github.com/choice369/Chat-P2P/backend/modules/chat"
)

// Service xử lý các chức năng tn
type Service struct {
	messageRepo *MessageRepository
	chatRepo    *chat.ChatRepository
}

// NewService tạo service mới
func NewService(messageRepo *MessageRepository, chatRepo *chat.ChatRepository) *Service {
	return &Service{
		messageRepo: messageRepo,
		chatRepo:    chatRepo,
	}
}

// GuiTinNhan gửi tn vào cuộc trò chuyện
func (s *Service) GuiTinNhan(id, chatID, senderID, content string) (Message, error) {
	id = strings.TrimSpace(id)

	if id == "" {
		return Message{}, errors.New("mã tin nhắn không được để trống")
	}

	cuocTroChuyen, err := s.chatRepo.GetByID(chatID)
	if err != nil {
		return Message{}, err
	}

	if !cuocTroChuyen.CoNguoiThamGia(senderID) {
		return Message{}, errors.New("người gửi không thuộc cuộc trò chuyện")
	}

	tinNhan, err := NewMessage(chatID, senderID, content)
	if err != nil {
		return Message{}, err
	}

	tinNhan.ID = id

	if err := s.messageRepo.Save(tinNhan); err != nil {
		return Message{}, err
	}

	return tinNhan, nil
}

// LayLichSuTinNhan lấy lịch sử tn của cuộc trò chuyện
func (s *Service) LayLichSuTinNhan(chatID, nguoiDungID string) ([]Message, error) {
	cuocTroChuyen, err := s.chatRepo.GetByID(chatID)
	if err != nil {
		return nil, err
	}

	if !cuocTroChuyen.CoNguoiThamGia(nguoiDungID) {
		return nil, errors.New("người dùng không thuộc cuộc trò chuyện")
	}

	return s.messageRepo.GetByChatID(chatID), nil
}

// CapNhatTrangThai cập nhật trạng thái tn
func (s *Service) CapNhatTrangThai(id string, trangThai MessageStatus) error {
	return s.messageRepo.UpdateStatus(id, trangThai)
}
