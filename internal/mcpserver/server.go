// Package mcpserver exposes the Telegram backend as MCP tools.
package mcpserver

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/zjor/telegram-mcp/internal/tg"
)

// Version is the server version reported in the MCP handshake.
const Version = "0.1.0"

// Telegram is the backend the tools call.
type Telegram interface {
	ListChats(ctx context.Context, p tg.ListChatsParams) (*tg.ListChatsResult, error)
	ReadChat(ctx context.Context, p tg.ReadChatParams) (*tg.ReadChatResult, error)
	SendMessage(ctx context.Context, p tg.SendMessageParams) (*tg.SendMessageResult, error)
	GetUser(ctx context.Context, p tg.GetUserParams) (*tg.UserInfo, error)
	ListParticipants(ctx context.Context, p tg.ListParticipantsParams) (*tg.ListParticipantsResult, error)
	DownloadMedia(ctx context.Context, p tg.DownloadMediaParams) (*tg.DownloadMediaResult, error)
	SendFile(ctx context.Context, p tg.SendFileParams) (*tg.SendFileResult, error)
	MarkRead(ctx context.Context, p tg.MarkReadParams) (*tg.MarkReadResult, error)
	SendReaction(ctx context.Context, p tg.SendReactionParams) (*tg.SendReactionResult, error)
}

type SendReactionInput struct {
	ChatID    int64    `json:"chat_id"             jsonschema:"id from list_chats"`
	ChatType  string   `json:"chat_type"           jsonschema:"private, group, supergroup or channel"`
	MessageID int      `json:"message_id"          jsonschema:"message id from read_chat"`
	Reactions []string `json:"reactions,omitempty" jsonschema:"emoji such as 👍, or custom:<id> for a custom emoji (Premium); empty removes your reaction; more than one needs Premium"`
}

type SendFileInput struct {
	ChatID   int64  `json:"chat_id"   jsonschema:"id from list_chats"`
	ChatType string `json:"chat_type" jsonschema:"private, group, supergroup or channel"`
	Path     string `json:"path"      jsonschema:"absolute path of a local file inside an allowed folder"`
	Kind     string `json:"kind"      jsonschema:"photo, document, audio, voice, video or video_note"`
	Caption  string `json:"caption,omitempty"  jsonschema:"optional caption in Markdown, same syntax as send_message"`
	ReplyTo  int    `json:"reply_to,omitempty" jsonschema:"optional id of a message from read_chat to reply to"`
}

type MarkReadInput struct {
	ChatID   int64  `json:"chat_id"   jsonschema:"id from list_chats"`
	ChatType string `json:"chat_type" jsonschema:"private, group, supergroup or channel"`
}

type DownloadMediaInput struct {
	ChatID    int64  `json:"chat_id"    jsonschema:"id from list_chats"`
	ChatType  string `json:"chat_type"  jsonschema:"private, group, supergroup or channel"`
	MessageID int    `json:"message_id" jsonschema:"message id from read_chat"`
}

type ListChatsInput struct {
	Folder string `json:"folder,omitempty" jsonschema:"main or archive; default main"`
	Limit  int    `json:"limit,omitempty"  jsonschema:"page size 1-100; default 50"`
	Cursor string `json:"cursor,omitempty" jsonschema:"opaque cursor from a previous call"`
}

type ReadChatInput struct {
	ChatID    int64  `json:"chat_id"             jsonschema:"id from list_chats"`
	ChatType  string `json:"chat_type"           jsonschema:"private, group, supergroup or channel"`
	Limit     int    `json:"limit,omitempty"     jsonschema:"page size 1-100; default 50"`
	BeforeID  int    `json:"before_id,omitempty" jsonschema:"only messages with id lower than this"`
	SinceDate int64  `json:"since_date,omitempty" jsonschema:"unix seconds; return nothing older"`
}

type SendMessageInput struct {
	ChatID       int64  `json:"chat_id"            jsonschema:"id from list_chats"`
	ChatType     string `json:"chat_type"          jsonschema:"private, group, supergroup or channel"`
	Text         string `json:"text"               jsonschema:"message text in Markdown"`
	ReplyTo      int    `json:"reply_to,omitempty" jsonschema:"id of the message to reply to"`
	ScheduleDate int64  `json:"schedule_date,omitempty" jsonschema:"optional unix seconds, in the future and at most 365 days ahead; Telegram sends the message then"`
}

type ListParticipantsInput struct {
	ChatID   int64  `json:"chat_id"            jsonschema:"id from list_chats"`
	ChatType string `json:"chat_type"          jsonschema:"group or supergroup"`
	Query    string `json:"query,omitempty"    jsonschema:"match by name or username"`
	Filter   string `json:"filter,omitempty"   jsonschema:"all, admins or bots; default all"`
	Limit    int    `json:"limit,omitempty"    jsonschema:"page size 1-100; default 50"`
	Cursor   string `json:"cursor,omitempty"   jsonschema:"opaque cursor from a previous call"`
}

type GetUserInput struct {
	UserID   int64  `json:"user_id,omitempty"  jsonschema:"chat_id of a private chat from list_chats"`
	Username string `json:"username,omitempty" jsonschema:"Telegram username, with or without @"`
}

const (
	sendReactionDescription     = "Set or remove your reaction on one message. Sends no message. Pass chat_id and chat_type from list_chats and message_id from read_chat. reactions is a list of emoji, or custom:<id> for a custom emoji; an empty list removes your reaction. Paid (Stars) reactions are not supported. In channels reactions are anonymous; in groups other members see your name. Telegram errors such as REACTION_INVALID or FLOOD_WAIT are returned as they are."
	markReadDescription         = "Mark all messages of one chat as read. Use it only when the user asks; read_chat does not mark anything as read. In private chats and groups the other side sees a read receipt, which cannot be taken back. Pass chat_id and chat_type from list_chats."
	sendFileDescription         = "Send a local file to a chat as yourself. kind is photo, document, audio, voice, video or video_note. Pass chat_id and chat_type from list_chats. The path must be inside a folder allowed by TELEGRAM_MCP_SEND_DIRS. voice needs an OGG/Opus file. video needs an MP4 (H.264). video_note needs a square MP4 (H.264) of at most 60 s. The server does not convert files."
	downloadMediaDescription    = "Download the attachment of one message (voice, audio, video, photo, document, sticker) to a local file and return its path. Pass chat_id and chat_type from list_chats and message_id from read_chat. The file content is not returned."
	getUserDescription          = "Get all profile details Telegram shows for one user: name, username, phone, bio, birthday, status, relation to you, account flags, business info. Pass user_id (chat_id of a private chat from list_chats) or username. Fields Telegram hides are omitted."
	sendMessageDescription      = "Send a text message to one chat as the logged-in user. Text is Markdown: **bold**, *italic*, ~~strikethrough~~, ||spoiler||, `code`, ```fenced code```, [link](url), > quote. Unmatched markers are sent as plain text. Pass reply_to to reply to a message id from read_chat. Pass schedule_date (unix seconds) to schedule the message; the result then has scheduled=true, and its id is a scheduled-message id that read_chat does not show and reply_to cannot use."
	listChatsDescription        = "List the user's Telegram chats (private chats, groups, supergroups, channels), newest activity first. Use the returned cursor to fetch the next page. Pass folder=archive to list archived chats."
	listParticipantsDescription = "List members of a group or supergroup. Pass chat_id and chat_type from list_chats. If the group hides its member list, returns recent message senders instead and sets source=recent_senders; that list is partial. Senders may repeat across pages; deduplicate by id. Use the returned cursor for the next page. Use get_user for full profiles."
	readChatDescription         = "Read message history of one chat, newest first. Message text is Markdown (no escaping); rich posts render with headings, lists and links. Pass before_id=next_before_id from the previous call to page backwards; stop when next_before_id is null. A message that replies to another message in the same chat has reply_to set to that message's id. A message may have reactions: a list of {reaction, count, mine}; reaction is an emoji, custom:<id> for a custom emoji, or paid. recent_reactions lists who reacted, when Telegram sends it (small groups and private chats)."
)

// New builds an MCP server with the list_chats, read_chat, send_message,
// get_user, list_participants, download_media, send_file, send_reaction
// and mark_read tools.
func New(t Telegram) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "telegram-mcp", Version: Version}, nil)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_chats",
		Description: listChatsDescription,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, listChatsHandler(t))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "read_chat",
		Description: readChatDescription,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, readChatHandler(t))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "send_message",
		Description: sendMessageDescription,
	}, sendMessageHandler(t))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_user",
		Description: getUserDescription,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, getUserHandler(t))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_participants",
		Description: listParticipantsDescription,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, listParticipantsHandler(t))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "download_media",
		Description: downloadMediaDescription,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, downloadMediaHandler(t))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "send_file",
		Description: sendFileDescription,
	}, sendFileHandler(t))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "send_reaction",
		Description: sendReactionDescription,
	}, sendReactionHandler(t))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "mark_read",
		Description: markReadDescription,
	}, markReadHandler(t))

	return s
}

func markReadHandler(t Telegram) mcp.ToolHandlerFor[MarkReadInput, *tg.MarkReadResult] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in MarkReadInput) (*mcp.CallToolResult, *tg.MarkReadResult, error) {
		if in.ChatID == 0 {
			return nil, nil, errors.New("chat_id is required")
		}
		chatType, err := parseChatType(in.ChatType)
		if err != nil {
			return nil, nil, err
		}
		res, err := t.MarkRead(ctx, tg.MarkReadParams{ChatID: in.ChatID, ChatType: chatType})
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	}
}

func sendFileHandler(t Telegram) mcp.ToolHandlerFor[SendFileInput, *tg.SendFileResult] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in SendFileInput) (*mcp.CallToolResult, *tg.SendFileResult, error) {
		if in.ChatID == 0 {
			return nil, nil, errors.New("chat_id is required")
		}
		chatType, err := parseChatType(in.ChatType)
		if err != nil {
			return nil, nil, err
		}
		if in.Path == "" {
			return nil, nil, errors.New("path is required")
		}
		if !filepath.IsAbs(in.Path) {
			return nil, nil, errors.New("path must be an absolute path")
		}
		kind, err := tg.ParseFileKind(in.Kind)
		if err != nil {
			return nil, nil, err
		}
		caption := strings.TrimSpace(in.Caption)
		if caption != "" && kind == tg.KindVideoNote {
			return nil, nil, errors.New("video_note cannot have a caption")
		}
		if in.ReplyTo < 0 {
			return nil, nil, errors.New("reply_to must not be negative")
		}
		res, err := t.SendFile(ctx, tg.SendFileParams{
			ChatID:   in.ChatID,
			ChatType: chatType,
			Path:     in.Path,
			Kind:     kind,
			Caption:  caption,
			ReplyTo:  in.ReplyTo,
		})
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	}
}

func downloadMediaHandler(t Telegram) mcp.ToolHandlerFor[DownloadMediaInput, *tg.DownloadMediaResult] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in DownloadMediaInput) (*mcp.CallToolResult, *tg.DownloadMediaResult, error) {
		if in.ChatID == 0 {
			return nil, nil, errors.New("chat_id is required")
		}
		chatType, err := parseChatType(in.ChatType)
		if err != nil {
			return nil, nil, err
		}
		if in.MessageID <= 0 {
			return nil, nil, errors.New("message_id must be positive")
		}
		res, err := t.DownloadMedia(ctx, tg.DownloadMediaParams{ChatID: in.ChatID, ChatType: chatType, MessageID: in.MessageID})
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	}
}

func sendMessageHandler(t Telegram) mcp.ToolHandlerFor[SendMessageInput, *tg.SendMessageResult] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in SendMessageInput) (*mcp.CallToolResult, *tg.SendMessageResult, error) {
		if in.ChatID == 0 {
			return nil, nil, errors.New("chat_id is required")
		}
		chatType, err := parseChatType(in.ChatType)
		if err != nil {
			return nil, nil, err
		}
		if strings.TrimSpace(in.Text) == "" {
			return nil, nil, errors.New("text is required")
		}
		if err := checkScheduleDate(in.ScheduleDate, now()); err != nil {
			return nil, nil, err
		}
		res, err := t.SendMessage(ctx, tg.SendMessageParams{
			ChatID:       in.ChatID,
			ChatType:     chatType,
			Text:         in.Text,
			ReplyTo:      in.ReplyTo,
			ScheduleDate: in.ScheduleDate,
		})
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	}
}

// maxSchedule is how far ahead Telegram accepts a scheduled message.
const maxSchedule = 365 * 24 * time.Hour

// now is the clock for schedule_date checks; tests replace it.
var now = time.Now

// checkScheduleDate accepts 0 (send now) or a time after t and at most
// maxSchedule ahead of it.
func checkScheduleDate(sd int64, t time.Time) error {
	switch {
	case sd == 0:
		return nil
	case sd < 0:
		return errors.New("schedule_date must not be negative")
	case sd <= t.Unix():
		return errors.New("schedule_date must be in the future")
	case sd > t.Add(maxSchedule).Unix():
		return errors.New("schedule_date must be at most 365 days ahead")
	}
	return nil
}

func getUserHandler(t Telegram) mcp.ToolHandlerFor[GetUserInput, *tg.UserInfo] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in GetUserInput) (*mcp.CallToolResult, *tg.UserInfo, error) {
		if (in.UserID != 0) == (in.Username != "") {
			return nil, nil, errors.New("pass exactly one of user_id or username")
		}
		if in.UserID < 0 {
			return nil, nil, errors.New("user_id must be positive")
		}
		username := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(in.Username), "@"))
		if in.Username != "" && username == "" {
			return nil, nil, errors.New("username is empty")
		}
		res, err := t.GetUser(ctx, tg.GetUserParams{UserID: in.UserID, Username: username})
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	}
}

func listParticipantsHandler(t Telegram) mcp.ToolHandlerFor[ListParticipantsInput, *tg.ListParticipantsResult] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in ListParticipantsInput) (*mcp.CallToolResult, *tg.ListParticipantsResult, error) {
		if in.ChatID == 0 {
			return nil, nil, errors.New("chat_id is required")
		}
		chatType, err := parseChatType(in.ChatType)
		if err != nil {
			return nil, nil, err
		}
		if chatType != tg.ChatGroup && chatType != tg.ChatSupergroup {
			return nil, nil, errors.New("list_participants supports group and supergroup only")
		}
		filter, err := parseParticipantFilter(in.Filter)
		if err != nil {
			return nil, nil, err
		}
		limit, err := parseLimit(in.Limit)
		if err != nil {
			return nil, nil, err
		}
		res, err := t.ListParticipants(ctx, tg.ListParticipantsParams{
			ChatID:   in.ChatID,
			ChatType: chatType,
			Query:    strings.TrimSpace(in.Query),
			Filter:   filter,
			Limit:    limit,
			Cursor:   in.Cursor,
		})
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	}
}

func parseParticipantFilter(s string) (tg.ParticipantFilter, error) {
	switch f := tg.ParticipantFilter(s); f {
	case "":
		return tg.FilterAll, nil
	case tg.FilterAll, tg.FilterAdmins, tg.FilterBots:
		return f, nil
	}
	return "", errors.New("filter must be all, admins or bots")
}

func listChatsHandler(t Telegram) mcp.ToolHandlerFor[ListChatsInput, *tg.ListChatsResult] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in ListChatsInput) (*mcp.CallToolResult, *tg.ListChatsResult, error) {
		folder, err := parseFolder(in.Folder)
		if err != nil {
			return nil, nil, err
		}
		limit, err := parseLimit(in.Limit)
		if err != nil {
			return nil, nil, err
		}
		res, err := t.ListChats(ctx, tg.ListChatsParams{Folder: folder, Limit: limit, Cursor: in.Cursor})
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	}
}

func readChatHandler(t Telegram) mcp.ToolHandlerFor[ReadChatInput, *tg.ReadChatResult] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in ReadChatInput) (*mcp.CallToolResult, *tg.ReadChatResult, error) {
		if in.ChatID == 0 {
			return nil, nil, errors.New("chat_id is required")
		}
		chatType, err := parseChatType(in.ChatType)
		if err != nil {
			return nil, nil, err
		}
		limit, err := parseLimit(in.Limit)
		if err != nil {
			return nil, nil, err
		}
		res, err := t.ReadChat(ctx, tg.ReadChatParams{
			ChatID:    in.ChatID,
			ChatType:  chatType,
			Limit:     limit,
			BeforeID:  in.BeforeID,
			SinceDate: in.SinceDate,
		})
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	}
}

func parseFolder(s string) (tg.Folder, error) {
	switch tg.Folder(s) {
	case "", tg.FolderMain:
		return tg.FolderMain, nil
	case tg.FolderArchive:
		return tg.FolderArchive, nil
	}
	return "", errors.New("folder must be main or archive")
}

func parseLimit(n int) (int, error) {
	if n == 0 {
		return tg.DefaultLimit, nil
	}
	if n < 0 || n > tg.MaxLimit {
		return 0, errors.New("limit must be between 1 and 100")
	}
	return n, nil
}

func parseChatType(s string) (tg.ChatType, error) {
	switch ct := tg.ChatType(s); ct {
	case tg.ChatPrivate, tg.ChatGroup, tg.ChatSupergroup, tg.ChatChannel:
		return ct, nil
	}
	return "", errors.New("chat_type must be one of private, group, supergroup, channel")
}

func sendReactionHandler(t Telegram) mcp.ToolHandlerFor[SendReactionInput, *tg.SendReactionResult] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in SendReactionInput) (*mcp.CallToolResult, *tg.SendReactionResult, error) {
		if in.ChatID == 0 {
			return nil, nil, errors.New("chat_id is required")
		}
		chatType, err := parseChatType(in.ChatType)
		if err != nil {
			return nil, nil, err
		}
		if in.MessageID == 0 {
			return nil, nil, errors.New("message_id is required")
		}
		for _, r := range in.Reactions {
			if strings.TrimSpace(r) == "" {
				return nil, nil, errors.New("empty reaction")
			}
		}
		res, err := t.SendReaction(ctx, tg.SendReactionParams{
			ChatID:    in.ChatID,
			ChatType:  chatType,
			MessageID: in.MessageID,
			Reactions: in.Reactions,
		})
		if err != nil {
			return nil, nil, err
		}
		return nil, res, nil
	}
}
