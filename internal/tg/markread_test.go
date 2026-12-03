package tg

import (
	"context"
	"testing"

	"github.com/gotd/td/bin"
	tgapi "github.com/gotd/td/tg"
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
