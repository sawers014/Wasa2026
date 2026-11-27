package api

import "time"

// The types in this file are the JSON representations of the API, as defined in
// doc/api.yaml.

type errorResponse struct {
	Error string `json:"error"`
}

type loginRequest struct {
	Name string `json:"name"`
}

type loginResponse struct {
	Identifier string `json:"identifier"`
}

type userResponse struct {
	Identifier string `json:"identifier"`
	Name       string `json:"name"`
	PhotoURL   string `json:"photoUrl,omitempty"`
}

type setUserNameRequest struct {
	Name string `json:"name"`
}

type setPhotoRequest struct {
	FileID string `json:"fileId"`
}

type fileUploadRequest struct {
	FileName    string `json:"fileName"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
}

type fileUploadResponse struct {
	FileID    string `json:"fileId"`
	UploadURL string `json:"uploadUrl"`
}

type fileDownloadResponse struct {
	DownloadURL string `json:"downloadUrl"`
}

type fileResponse struct {
	FileID      string `json:"fileId"`
	FileName    string `json:"fileName"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	DownloadURL string `json:"downloadUrl,omitempty"`
}

type createConversationRequest struct {
	OtherUserIdentifier string `json:"otherUserIdentifier"`
}

type conversationSummaryResponse struct {
	ID                 string `json:"id"`
	Type               string `json:"type"`
	Name               string `json:"name"`
	PhotoURL           string `json:"photoUrl,omitempty"`
	LastMessageAt      string `json:"lastMessageAt,omitempty"`
	LastMessagePreview string `json:"lastMessagePreview"`
	LastMessageType    string `json:"lastMessageType,omitempty"`
}

type conversationResponse struct {
	ID       string            `json:"id"`
	Type     string            `json:"type"`
	Name     string            `json:"name"`
	PhotoURL string            `json:"photoUrl,omitempty"`
	Members  []userResponse    `json:"members"`
	Messages []messageResponse `json:"messages"`
}

type messageResponse struct {
	ID                     string             `json:"id"`
	ConversationID         string             `json:"conversationId"`
	Sender                 userResponse       `json:"sender"`
	Timestamp              time.Time          `json:"timestamp"`
	Type                   string             `json:"type"`
	Content                string             `json:"content"`
	File                   *fileResponse      `json:"file,omitempty"`
	ReplyToMessageID       string             `json:"replyToMessageId,omitempty"`
	ForwardedFromMessageID string             `json:"forwardedFromMessageId,omitempty"`
	Status                 string             `json:"status"`
	Reactions              []reactionResponse `json:"reactions"`
}

type reactionResponse struct {
	ID        string       `json:"id"`
	MessageID string       `json:"messageId"`
	User      userResponse `json:"user"`
	Emoji     string       `json:"emoji"`
}

type sendMessageRequest struct {
	Type             string `json:"type"`
	Content          string `json:"content"`
	FileID           string `json:"fileId"`
	ReplyToMessageID string `json:"replyToMessageId"`
}

type forwardMessageRequest struct {
	TargetConversationID string `json:"targetConversationId"`
}

type commentMessageRequest struct {
	Emoji string `json:"emoji"`
}

type createGroupRequest struct {
	Name              string   `json:"name"`
	MemberIdentifiers []string `json:"memberIdentifiers"`
}

type groupResponse struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	PhotoURL string         `json:"photoUrl,omitempty"`
	Members  []userResponse `json:"members"`
}

type addToGroupRequest struct {
	Identifier string `json:"identifier"`
}

type setGroupNameRequest struct {
	Name string `json:"name"`
}
