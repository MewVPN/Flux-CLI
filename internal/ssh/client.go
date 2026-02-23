package ssh

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/crypto/ssh"
)

type Client struct {
	conn *ssh.Client
}

func NewClient(host, password string) (*Client, error) {
	if password != "" {
		return connectWithPassword(host, password)
	}

	keyPath := getKeyPath()

	if _, err := os.Stat(keyPath); err != nil {
		return nil, fmt.Errorf("no SSH key found and no password provided")
	}

	return connectWithKey(host, keyPath)
}

func connectWithPassword(host, password string) (*Client, error) {

	config := &ssh.ClientConfig{
		User: "root",
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	conn, err := ssh.Dial("tcp", host+":22", config)
	if err != nil {
		return nil, err
	}

	return &Client{conn: conn}, nil
}

func connectWithKey(host, keyPath string) (*Client, error) {

	key, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, err
	}

	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, err
	}

	config := &ssh.ClientConfig{
		User: "root",
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(signer),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	conn, err := ssh.Dial("tcp", host+":22", config)
	if err != nil {
		return nil, err
	}

	return &Client{conn: conn}, nil
}

func (c *Client) Close() {
	c.conn.Close()
}

func getKeyPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".flux", "id_ed25519")
}
