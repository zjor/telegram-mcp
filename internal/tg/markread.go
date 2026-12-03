package tg

import (
	"context"
	"fmt"

	tgapi "github.com/gotd/td/tg"
)

// MarkRead marks all messages of a chat as read.
func (s *Service) MarkRead(ctx context.Context, p MarkReadParams) (*MarkReadResult, error) {
	peer, err := s.resolvePeer(ctx, p.ChatType, p.ChatID)
	if err != nil {
		return nil, err
	}
	// MaxID 0 means all messages. Supergroups and channels have their own method.
	if ch, ok := peer.(*tgapi.InputPeerChannel); ok {
		// The bool is false when nothing was unread; that is not an error.
		if _, err := s.api.ChannelsReadHistory(ctx, &tgapi.ChannelsReadHistoryRequest{
			Channel: &tgapi.InputChannel{ChannelID: ch.ChannelID, AccessHash: ch.AccessHash},
		}); err != nil {
			return nil, fmt.Errorf("channels.readHistory: %w", err)
		}
	} else if _, err := s.api.MessagesReadHistory(ctx, &tgapi.MessagesReadHistoryRequest{Peer: peer}); err != nil {
		return nil, fmt.Errorf("messages.readHistory: %w", err)
	}
	return &MarkReadResult{OK: true}, nil
}
