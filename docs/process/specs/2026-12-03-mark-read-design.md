# `mark_read` tool — Design

Date: 2026-12-03
Status: approved

## Intent

The owner wants to clear the unread counter of chosen chats and channels
without opening Telegram.

## Goals

- Mark all messages of one chat as read.
- Work for private chats, groups, supergroups and channels.

## Non-goals

- Marking several chats in one call.
- Marking only up to a given message.
- Clearing unread mentions, reactions or the manual "unread" mark.

## Behaviour

Input: `chat_id` (required), `chat_type` (required).
Output: `{ "ok": true }`.

- Private chats and groups use `messages.readHistory` with `max_id` 0.
- Supergroups and channels use `channels.readHistory` with `max_id` 0.
- The tool is not read-only. It cannot be undone. In private chats and
  groups the other side sees that the messages were read.
