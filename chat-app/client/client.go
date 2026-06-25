package client

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/ZialeHub/learn-golang/chat-app/protocol"
)

type Client struct {
	conn     net.Conn
	username string
	done     chan struct{}
}

func (client *Client) close() {
	_ = client.conn.Close()
}

func (client *Client) start() error {
	fmt.Printf("Welcome %s!", client.username)
	fmt.Println("Type a command and press Enter")
	fmt.Println("`SEND:content` or `QUIT`")

	go client.receiveMessage()

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		input := scanner.Text()

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		msgType, content, err := parseInput(input)
		if err != nil {
			fmt.Printf("%v\n", err)
			continue
		}
		if msgType == protocol.MsgTypeQuit {
			break
		}

		msg := &protocol.Message{
			Type:     msgType,
			Username: client.username,
			Content:  content,
		}

		encodedMsg, err := msg.Encode()
		if err != nil {
			fmt.Printf("%v\n", err)
			continue
		}

		_, err = client.conn.Write([]byte(encodedMsg))
		if err != nil {
			fmt.Printf("%v\n", err)
			close(client.done)
			break
		}
	}

	quitMsg := &protocol.Message{
		Type:     protocol.MsgTypeQuit,
		Username: client.username,
	}

	encodedMsg, err := quitMsg.Encode()
	if err != nil {
		fmt.Printf("%v\n", err)
		_ = client.conn.Close()
		return err
	}
	_, _ = client.conn.Write([]byte(encodedMsg))

	_ = client.conn.Close()
	return nil
}

func parseInput(input string) (protocol.MsgType, string, error) {
	var msgType protocol.MsgType
	var content string

	if strings.HasPrefix(input, "SEND:") {
		msgType = protocol.MsgTypeSend
		c, _ := strings.CutPrefix(input, "SEND:")
		content = c
	} else if strings.Compare("QUIT", input) == 0 {
		msgType = protocol.MsgTypeQuit
	} else {
		return "", "", fmt.Errorf("unknown message type")
	}

	return msgType, content, nil
}

func (client *Client) receiveMessage() {
	reader := bufio.NewReader(client.conn)

	for {
		select {
		case <-client.done:
			return
		default:
		}

		line, err := reader.ReadString('\n')
		if err != nil {
			select {
			case <-client.done:
				return
			default:
				fmt.Printf("Connection closed: %v\n", err)
				close(client.done)
				return
			}
		}

		msg, err := protocol.Parse(line)
		if err != nil {
			fmt.Printf("Error parsing message: %v\n", err)
			continue
		}
		fmt.Printf("\r%s\n", msg.String())
	}
}

func Run(port uint64) error {
	// Clients connect to the server via TCP
	// Client listen to stdin
	// Send to server commands `MSG: Hello world!`, `...`
	// Receive other Client messages by broadcast
	// Disconect handle

	conn, err := net.Dial("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return fmt.Errorf("error connect client: %v", err)
	}

	var username string
	fmt.Print("Enter a username: ")
	_, err = fmt.Scanln(&username)
	if err != nil {
		return fmt.Errorf("error reading username: %v", err)
	}
	username = strings.TrimSpace(username)
	if username == "" {
		return fmt.Errorf("error empty username")
	}

	client := &Client{
		conn:     conn,
		username: username,
		done:     make(chan struct{}),
	}

	joinMsg := &protocol.Message{
		Type:     protocol.MsgTypeJoin,
		Username: client.username,
	}

	encodedMsg, err := joinMsg.Encode()
	if err != nil {
		return fmt.Errorf("error encodeing JOIN message: %v", err)
	}
	if _, err = conn.Write([]byte(encodedMsg)); err != nil {
		return fmt.Errorf("error sending JOIN message: %v", err)
	}

	defer client.close()

	return client.start()
}
