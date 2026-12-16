package tg

import (
	"context"
	"strings"
	"testing"

	"github.com/gotd/td/bin"
	tgapi "github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
)

func TestMarkRead_PrivateUsesMessagesReadHistory(t *testing.T) {
	s, mock, _ := newTestService(t)
	s.peers.Put(ChatPrivate, 7, 9)
	mock.ExpectFunc(func(b bin.Encoder) {
		req, ok := b.(*tgapi.MessagesReadHistoryRequest)
		if !ok {
			t.Fatalf("request type %T, want *MessagesReadHistoryRequest", b)
		}
		peer, ok := req.Peer.(*tgapi.InputPeerUser)
		if !ok || peer.UserID != 7 || peer.AccessHash != 9 || req.MaxID != 0 {
			t.Errorf("request = %#v, want user 7/9, MaxID 0", req)
		}
	}).ThenResult(&tgapi.MessagesAffectedMessages{})

	res, err := s.MarkRead(context.Background(), MarkReadParams{ChatID: 7, ChatType: ChatPrivate})
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK {
		t.Fatal("OK = false")
	}
}

func TestMarkRead_ChannelUsesChannelsReadHistory(t *testing.T) {
	s, mock, _ := newTestService(t)
	s.peers.Put(ChatChannel, 5, 11)
	mock.ExpectFunc(func(b bin.Encoder) {
		req, ok := b.(*tgapi.ChannelsReadHistoryRequest)
		if !ok {
			t.Fatalf("request type %T, want *ChannelsReadHistoryRequest", b)
		}
		ch, ok := req.Channel.(*tgapi.InputChannel)
		if !ok || ch.ChannelID != 5 || ch.AccessHash != 11 || req.MaxID != 0 {
			t.Errorf("request = %#v, want channel 5/11, MaxID 0", req)
		}
	}).ThenResult(&tgapi.BoolFalse{})

	res, err := s.MarkRead(context.Background(), MarkReadParams{ChatID: 5, ChatType: ChatChannel})
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK {
		t.Fatal("OK = false")
	}
}

func TestMarkRead_GroupUsesMessagesReadHistory(t *testing.T) {
	s, mock, _ := newTestService(t)
	s.peers.Put(ChatGroup, 3, 0)
	mock.ExpectFunc(func(b bin.Encoder) {
		req, ok := b.(*tgapi.MessagesReadHistoryRequest)
		if !ok {
			t.Fatalf("request type %T, want *MessagesReadHistoryRequest", b)
		}
		peer, ok := req.Peer.(*tgapi.InputPeerChat)
		if !ok || peer.ChatID != 3 || req.MaxID != 0 {
			t.Errorf("request = %#v, want chat 3, MaxID 0", req)
		}
	}).ThenResult(&tgapi.MessagesAffectedMessages{})

	res, err := s.MarkRead(context.Background(), MarkReadParams{ChatID: 3, ChatType: ChatGroup})
	if err != nil || !res.OK {
		t.Fatalf("res = %+v, err = %v; want OK", res, err)
	}
}

func TestMarkRead_SupergroupUsesChannelsReadHistory(t *testing.T) {
	s, mock, _ := newTestService(t)
	s.peers.Put(ChatSupergroup, 5, 11)
	mock.ExpectFunc(func(b bin.Encoder) {
		req, ok := b.(*tgapi.ChannelsReadHistoryRequest)
		if !ok {
			t.Fatalf("request type %T, want *ChannelsReadHistoryRequest", b)
		}
		ch, ok := req.Channel.(*tgapi.InputChannel)
		if !ok || ch.ChannelID != 5 || ch.AccessHash != 11 || req.MaxID != 0 {
			t.Errorf("request = %#v, want channel 5/11, MaxID 0", req)
		}
	}).ThenResult(&tgapi.BoolTrue{})

	res, err := s.MarkRead(context.Background(), MarkReadParams{ChatID: 5, ChatType: ChatSupergroup})
	if err != nil || !res.OK {
		t.Fatalf("res = %+v, err = %v; want OK", res, err)
	}
}

// channels.readHistory returns false when nothing was unread.
func TestMarkRead_NothingUnreadIsOK(t *testing.T) {
	s, mock, _ := newTestService(t)
	s.peers.Put(ChatSupergroup, 5, 11)
	mock.Expect().ThenResult(&tgapi.BoolFalse{})

	res, err := s.MarkRead(context.Background(), MarkReadParams{ChatID: 5, ChatType: ChatSupergroup})
	if err != nil || !res.OK {
		t.Fatalf("res = %+v, err = %v; want OK", res, err)
	}
}

func TestMarkRead_MessagesErrorIsWrapped(t *testing.T) {
	s, mock, _ := newTestService(t)
	s.peers.Put(ChatPrivate, 7, 9)
	mock.Expect().ThenRPCErr(&tgerr.Error{Code: 400, Type: "PEER_ID_INVALID"})

	_, err := s.MarkRead(context.Background(), MarkReadParams{ChatID: 7, ChatType: ChatPrivate})
	if err == nil || !strings.Contains(err.Error(), "messages.readHistory") || !strings.Contains(err.Error(), "PEER_ID_INVALID") {
		t.Fatalf("err = %v, want wrapped PEER_ID_INVALID from messages.readHistory", err)
	}
}

func TestMarkRead_ChannelsErrorIsWrapped(t *testing.T) {
	s, mock, _ := newTestService(t)
	s.peers.Put(ChatChannel, 5, 11)
	mock.Expect().ThenRPCErr(&tgerr.Error{Code: 400, Type: "CHANNEL_PRIVATE"})

	_, err := s.MarkRead(context.Background(), MarkReadParams{ChatID: 5, ChatType: ChatChannel})
	if err == nil || !strings.Contains(err.Error(), "channels.readHistory") || !strings.Contains(err.Error(), "CHANNEL_PRIVATE") {
		t.Fatalf("err = %v, want wrapped CHANNEL_PRIVATE from channels.readHistory", err)
	}
}
