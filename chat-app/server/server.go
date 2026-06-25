package server

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/ZialeHub/learn-golang/chat-app/protocol"
)

type Server struct {
	listener   net.Listener
	clients    map[*ClientConn]bool
	clientsMu  sync.RWMutex
	broadcast  chan *protocol.Message
	register   chan *ClientConn
	unregister chan *ClientConn
	shutdown   chan struct{}
	done       chan struct{}
}

type ClientConn struct {
	conn     net.Conn
	username string
	outgoing chan *protocol.Message
	done     chan struct{}
}

func (server *Server) shutdownServer() {
	close(server.shutdown)
	<-server.done
	_ = server.listener.Close()

	fmt.Println("Shutdown completed, goodbye!")
}

func (server *Server) isClientConnected(client *ClientConn) bool {
	alreadyLogged := false
	server.clientsMu.RLock()
	if c, ok := server.clients[client]; ok && !c {
		alreadyLogged = true
	}
	for c := range server.clients {
		if client.username == c.username {
			alreadyLogged = true
			break
		}
	}
	server.clientsMu.RUnlock()
	return alreadyLogged
}

func (server *Server) startServer() error {

	go server.handleChannels()

	go func() {
		for {
			conn, err := server.listener.Accept()
			if err != nil {
				select {
				case <-server.shutdown:
					return
				default:
					fmt.Println("Error accepting new conn:", err)
					continue
				}
			}

			client := &ClientConn{
				conn:     conn,
				outgoing: make(chan *protocol.Message, 16),
				done:     make(chan struct{}),
			}

			go server.handleClient(client)
		}
	}()

	return nil
}

func (server *Server) handleChannels() {
	for {
		select {
		case client := <-server.register:
			server.clientsMu.Lock()
			server.clients[client] = true
			server.clientsMu.Unlock()

			joinMsg := &protocol.Message{
				Type:      protocol.MsgTypeJoin,
				Username:  client.username,
				Timestamp: time.Now(),
			}
			server.broadcast <- joinMsg
			fmt.Printf("Client %s joined\n", client.username)

		case client := <-server.unregister:
			server.clientsMu.Lock()
			delete(server.clients, client)
			server.clientsMu.Unlock()

			quitMsg := &protocol.Message{
				Type:      protocol.MsgTypeQuit,
				Username:  client.username,
				Timestamp: time.Now(),
			}
			server.broadcast <- quitMsg
			close(client.outgoing)
			fmt.Printf("Client %s left\n", client.username)

		case message := <-server.broadcast:
			server.clientsMu.RLock()
			for client := range server.clients {
				if client.username == message.Username {
					continue
				}
				select {
				case client.outgoing <- message:
				default:
					fmt.Printf("client %s too busy, drop message\n", client.username)
				}
			}
			server.clientsMu.RUnlock()
		case <-server.shutdown:
			server.clientsMu.Lock()
			for client := range server.clients {
				close(client.done)
			}
			server.clientsMu.Unlock()
			close(server.done)
			return
		}
	}
}

func (server *Server) handleClient(client *ClientConn) {
	defer func() {
		server.unregister <- client
		_ = client.conn.Close()
	}()

	reader := bufio.NewReader(client.conn)
	line, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("Error reading initial message: %v\n", err)
		return
	}

	msg, err := protocol.Parse(line)
	if err != nil {
		fmt.Printf("Error parsing message `%s`: %v\n", line[:len(line)-1], err)
		_ = client.conn.Close()
		return
	}

	client.username = msg.Username

	if server.isClientConnected(client) {
		fmt.Println("Client already connected (OR `username` used)")
		_ = client.conn.Close()
	}

	server.register <- client

	go func() {
		for {
			select {
			case message := <-client.outgoing:
				if message == nil {
					return
				}
				encodedMsg, err := message.Encode()
				if err != nil {
					fmt.Printf("Error parsing message `%s`: %v\n", message, err)
					continue
				}
				_, err = client.conn.Write([]byte(encodedMsg))
				if err != nil {
					fmt.Printf("Error writing to `%s`: %v\n", client.username, err)
					return
				}
			case <-client.done:
				return
			}
		}
	}()

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Client %s disconnected\n", client.username)
			return
		}

		msg, err := protocol.Parse(line)
		if err != nil {
			fmt.Printf("Error parsing message `%s`: %v\n", line[:len(line)-1], err)
			_ = client.conn.Close()
			return
		}

		msg.Username = client.username
		msg.Timestamp = time.Now()

		switch msg.Type {
		case protocol.MsgTypeSend:
			fmt.Printf("[%s]: %s\n", client.username, msg.Content)
			server.broadcast <- msg
		case protocol.MsgTypeQuit:
			fmt.Printf("Client %s requested to quit\n", client.username)
			return
		default:
			fmt.Printf("Unknown message type: %s\n", msg.Type)
		}
	}
}

func Run(port uint64) error {
	// Server will listen specific port for TCP
	// Server spawn a Goroutine for each clients
	// Parse client commands, broadcast to other clients
	// Shutdown handle

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return fmt.Errorf("error listening: %v", err)
	}

	server := &Server{
		listener:   listener,
		clients:    make(map[*ClientConn]bool),
		broadcast:  make(chan *protocol.Message, 128),
		register:   make(chan *ClientConn),
		unregister: make(chan *ClientConn),
		shutdown:   make(chan struct{}),
		done:       make(chan struct{}),
	}

	if err := server.startServer(); err != nil {
		fmt.Println("Failed to start server:", err)
		return err
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	fmt.Println("Server shutdown...")
	server.shutdownServer()
	return nil
}
