package main

import (
	"encoding/json"
	"fmt"
	"net"
	"sync"
)

const (
	register = "register"
	search   = "search"
)

type Request struct {
	Type string `json:"type"` // "register" or "search"
	Peer Peer   `json:"peer,omitempty"`
	File string `json:"file,omitempty"`
}

type Response struct {
	Peers []SearchPeer `json:"peers"`
}

// Peer represents a connected peer
type SearchPeer struct {
	ID      string `json:"id"`
	Address string `json:"address"`
}

// FileInfo represents a file shared by a peer
type FileInfo struct {
	FileName string `json:"file_name"`
	FileSize int64  `json:"file_size"`
}

// Peer represents a connected peer
type Peer struct {
	ID      string     `json:"id"`
	Address string     `json:"address"`
	Files   []FileInfo `json:"files"`
}

type IndexServer struct {
	mu    sync.RWMutex
	peers map[string]*Peer
	files map[string][]Peer
}

func NewIndexServer() *IndexServer {
	return &IndexServer{
		peers: make(map[string]*Peer),
		files: make(map[string][]Peer),
	}
}

type IndexServerInterface interface {
	Registry(peer *Peer)
	Search(fileName string) []Peer
}

func main() {
	server := NewIndexServer()

	fmt.Println("||========================================================================================||")
	fmt.Println("||                           PEER-TO-PEER FILE SHARING SYSTEM                             ||")
	fmt.Println("||                       ========================================                         ||")
	fmt.Println("||========================================================================================||")
	fmt.Println("\n <CENTRAL INDEX SERVER IS UP AND RUNNING....>")
	fmt.Println(" ============================================")

	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go handleConnection(conn, server)
	}
}

func (s *IndexServer) Registry(peer Peer) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// store the peer
	s.peers[peer.ID] = &peer

	fmt.Printf("\nPeer Registered:\n")
	fmt.Printf("ID      : %s\n", peer.ID)
	fmt.Printf("Address : %s\n", peer.Address)

	for _, file := range peer.Files {
		list := s.files[file.FileName]

		// avoid duplicates
		exists := false
		for _, p := range list {
			if p.ID == peer.ID {
				exists = true
				break
			}
		}

		if !exists {
			s.files[file.FileName] = append(list, peer)
		}

	}
	fmt.Printf("Total Peers: %d\n", len(s.peers))
}

func (s *IndexServer) Search(fileName string) []Peer {
	s.mu.RLock()
	defer s.mu.RUnlock()

	peers := s.files[fileName]
	result := make([]Peer, len(peers))
	copy(result, peers)

	return result
}

func handleConnection(conn net.Conn, server *IndexServer) {
	defer conn.Close()

	decoder := json.NewDecoder(conn)
	encoder := json.NewEncoder(conn)

	var req Request
	if err := decoder.Decode(&req); err != nil {
		fmt.Println("Decode error:", err)
		return
	}

	switch req.Type {
	case register:
		server.Registry(req.Peer)
		if err := encoder.Encode(Response{Peers: nil}); err != nil {
			fmt.Printf("encode error: %v\n", err)
		}

	case search:
		peers := server.Search(req.File)
		var result []SearchPeer
		for _, p := range peers {
			result = append(result, SearchPeer{
				ID:      p.ID,
				Address: p.Address,
			})
		}

		if err := encoder.Encode(Response{Peers: result}); err != nil {
			fmt.Printf("encode response error: %v\n", err)
			return
		}
	}
}
