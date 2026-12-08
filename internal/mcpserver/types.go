package mcpserver

import "time"

type Message struct {
	ID        string    `json:"id"`
	ChatJID   string    `json:"chat_jid"`
	SenderJID string    `json:"sender_jid"`
	Timestamp time.Time `json:"timestamp"`
	Text      string    `json:"text"`
	IsFromMe  bool      `json:"is_from_me"`
}

type GetMessageInput struct {
	JID   string `json:"jid,omitempty" jsonschema:"optional chat JID (user@s.whatsapp.net or group@g.us). If empty, returns message from all chats"`
	Limit int    `json:"limit,omitempty" jsonschema:"max number of messages to return (default 100)"`
}

type GetMessageOutput struct {
	Messages []Message            `json:"message,omitempty"`
	Chats    map[string][]Message `json:"chats,omitempty"`
	Count    int                  `json:"count"`
}

type SendMessageInput struct {
	JID     string `json:"jid" jsonschema:"chat JID (user@s.whatsapp.net or group@g.us)"`
	Message string `json:"message" jsonschema:"the text message to send"`
}

type SendMessageOutput struct {
	MessageId string `json:"message_id"`
	Timestamp int64  `json:"timestamp"`
}

type SendFileInput struct {
	JID           string `json:"jid" jsonschema:"the JID of the recipient (user@s.whatsapp.net or group@g.us)"`
	Filename      string `json:"filename" jsonschema:"filename to show the recipient, e.g: report.pdf"`
	ContentBase64 string `json:"content_base64" jsonschema:"base64-encoded file bytes (standard base64, not a data URL)"`
	MIMEType      string `json:"mime_type,omitempty" jsonschema:"optional MIME type (image/png, application/pdf, etc). Auto-detected from the filename if empty"`
	Caption       string `json:"caption,omitempty" jsonschema:"optional caption shown with the file"`
}

type GetLoginStatusInput struct{}

type GetLoginStatusOutput struct {
	LoggedIn bool   `json:"logged_in"`
	QRCode   string `json:"qr_code,omitempty" jsonschema:"raw QR code payload when not logged in; empty when logged in"`
	Message  string `json:"message"`
}
