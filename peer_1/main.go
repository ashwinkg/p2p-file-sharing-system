package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
)

const (
	indexServerAddr = "localhost:8080"
	register        = "register"
	search          = "search"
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

type PeerInterface interface {
	Register() error
	Search(fileName string) error
	Download(peerAddress, fileName string) error
	Serve()
}

func NewPeer(id, address string) *Peer {
	return &Peer{
		ID:      id,
		Address: address,
	}
}

func (p *Peer) Serve() {
	ln, err := net.Listen("tcp", p.Address)
	if err != nil {
		panic(err)
	}

	fmt.Println("Peer file server listening on", p.Address)

	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go p.handlePeerConnection(conn)
	}

}

func (p *Peer) handlePeerConnection(conn net.Conn) {
	defer conn.Close()

	var fileName string
	if _, err := fmt.Fscanln(conn, &fileName); err != nil {
		fmt.Println("Failed to read filename:", err)
		return
	}

	path := filepath.Join("./shared", fileName)

	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	io.Copy(conn, file)
}

func (p *Peer) Register() error {
	files, err := os.ReadDir("./shared")
	if err != nil {
		fmt.Println("Unable to read the files:", err)
	}

	p.Files = nil

	for _, file := range files {
		info, err := file.Info()
		if err != nil {
			fmt.Println("Skipping file:", err)
			continue
		}
		p.Files = append(p.Files, FileInfo{
			FileName: file.Name(),
			FileSize: info.Size(),
		})
	}

	conn, err := net.Dial("tcp", indexServerAddr)
	if err != nil {
		fmt.Println("Error while connecting to index server:", err)
		return err
	}
	defer conn.Close()

	req := &Request{
		Type: register,
		Peer: *p,
	}

	return json.NewEncoder(conn).Encode(req)
}

func (p *Peer) Download(peerAddress, fileName string) error {
	conn, err := net.Dial("tcp", peerAddress)
	if err != nil {
		fmt.Println("Error while connecting to peer server:", err)
		return err
	}
	defer conn.Close()

	// send requested filename
	if _, err := fmt.Fprintln(conn, fileName); err != nil {
		return err
	}

	// create downloads folder
	os.MkdirAll("./downloads", 0755)
	path := filepath.Join("./downloads", fileName)
	outFile, err := os.Create(path)
	if err != nil {
		return err
	}
	defer outFile.Close()
	// receive file bytes
	if _, err := io.Copy(outFile, conn); err != nil {
		return err
	}
	fmt.Println("Downloaded:", fileName)
	fmt.Println("Saved to:", path)

	return nil
}

func (p *Peer) Search(fileName string) error {
	conn, err := net.Dial("tcp", indexServerAddr)
	if err != nil {
		fmt.Println("Error while connecting to index server:", err)
		return err
	}
	defer conn.Close()

	req := &Request{
		Type: search,
		File: fileName,
	}
	// send request
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return err
	}

	// receive response
	var resp Response
	if err := json.NewDecoder(conn).Decode(&resp); err != nil {
		return err
	}

	// print result
	if len(resp.Peers) == 0 {
		fmt.Println("No peers found for file:", fileName)
		return nil
	}

	fmt.Println("Peers having file:", fileName)
	for _, peer := range resp.Peers {
		fmt.Printf("- %s (%s)\n", peer.ID, peer.Address)
	}

	return nil
}

func main() {
	peer := NewPeer("peer1", ":9001")
	go peer.Serve()
	for {
		fmt.Println("||========================================================================================||")
		fmt.Println("||                           PEER-TO-PEER FILE SHARING SYSTEM                             ||")
		fmt.Println("||                       ========================================                         ||")
		fmt.Println("||                                       MENU:                                            ||")
		fmt.Println("||========================================================================================||")

		fmt.Println("============================================================================================")
		fmt.Println("Enter The Option :")
		fmt.Println("\n==================")
		fmt.Println("1. Registering the File")
		fmt.Println("2. Searching On CentralIndxServer")
		fmt.Println("3. Downloading From Peer Server")
		fmt.Println("4. Exit")

		var choice int
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			fmt.Println("Registering files...")
			if err := peer.Register(); err != nil {
				fmt.Println("Register failed:", err)
			} else {
				fmt.Println("Successfully registered")
			}

		case 2:
			var file string
			fmt.Print("Enter filename: ")
			fmt.Scanln(&file)
			peer.Search(file)

		case 3:
			var addr, file string
			fmt.Print("Enter peer address: ")
			fmt.Scanln(&addr)

			fmt.Print("Enter filename: ")
			fmt.Scanln(&file)

			peer.Download(addr, file)

		case 4:
			return

		}
	}
}
