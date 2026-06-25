package protocol

import (
	"encoding/json"
	"fmt"
	"time"
)

type MsgType string

const (
	MsgTypeJoin MsgType = "JOIN"
	MsgTypeSend MsgType = "SEND"
	MsgTypeQuit MsgType = "QUIT"
)

type Message struct {
	Type      MsgType
	Username  string
	Content   string
	Timestamp time.Time
}

func (msg *Message) String() string {
	switch msg.Type {
	case MsgTypeJoin:
		return fmt.Sprintf("[%s] *** %s joined the chat", msg.Timestamp.Format(time.TimeOnly), msg.Username)
	case MsgTypeQuit:
		return fmt.Sprintf("[%s] *** %s left the chat", msg.Timestamp.Format(time.TimeOnly), msg.Username)
	default:
		return fmt.Sprintf("[%s] %s: %s", msg.Timestamp.Format(time.TimeOnly), msg.Username, msg.Content)
	}
}

func Parse(data string) (*Message, error) {
	msg := &Message{}
	if err := json.Unmarshal([]byte(data), msg); err != nil {
		return nil, err
	}
	return msg, nil
}

func (msg *Message) Encode() (string, error) {

	data, err := json.Marshal(msg)
	if err != nil {
		return "", err
	}
	return string(data) + "\n", nil
}
