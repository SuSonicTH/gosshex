package gosshex

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strconv"

	"golang.org/x/crypto/ssh"
)

type Options struct {
	server    string
	user      string
	port      int
	useKey    bool
	keyPath   string
	password  *string
	doConnect bool
}

type Client struct {
	options   Options
	sshConfig ssh.ClientConfig
	sshClient *ssh.Client
}

type Option func(*Options) error

func UseKey(options *Options) error {
	options.useKey = true
	return nil
}

func UsePassword(password string) Option {
	return func(options *Options) error {
		options.useKey = true
		return nil
	}
}

func UsePort(port int) Option {
	return func(options *Options) error {
		options.port = port
		return nil
	}
}

func DoConnect(options *Options) error {
	options.doConnect = true
	return nil
}

func (client *Client) Connect() error {
	sshClient, err := ssh.Dial("tcp", client.options.server+":"+strconv.Itoa(client.options.port), &client.sshConfig)
	if err != nil {
		return err
	}
	client.sshClient = sshClient
	return nil
}

func (client *Client) Close() {
	if client.sshClient != nil {
		client.sshClient.Close()
	}
}

func (client *Client) Execute(command string) (stdout string, stderr string, err error) {
	session, err := client.sshClient.NewSession()
	if err != nil {
		return "", "", err
	}
	defer session.Close()

	var stdoutBuffer, stderrBuffer bytes.Buffer
	sshOut, _ := session.StdoutPipe()
	sshErr, _ := session.StderrPipe()
	go ioCopy(&stdoutBuffer, sshOut, "could not copy stdout to buffer")
	go ioCopy(&stderrBuffer, sshErr, "could not copy stderr to buffer")
	if err := session.Start(command); err != nil {
		return "", "", fmt.Errorf("could not start SSH session: %w", err)
	}

	if err := session.Wait(); err != nil {
		return "", "", fmt.Errorf("error while waiting: %w", err)
	}
	return stdoutBuffer.String(), stderrBuffer.String(), nil
}

func (client *Client) ExecuteStd(command string) (err error) {
	session, err := client.sshClient.NewSession()
	if err != nil {
		return err
	}
	defer session.Close()

	sshIn, _ := session.StdinPipe()
	sshOut, _ := session.StdoutPipe()
	sshErr, _ := session.StderrPipe()
	go ioCopy(sshIn, os.Stdin, "could not copy stdin")
	go ioCopy(os.Stdout, sshOut, "could not copy stdout")
	go ioCopy(os.Stderr, sshErr, "could not copy stderr")
	if err := session.Start(command); err != nil {
		return fmt.Errorf("could not start SSH session: %w", err)
	}

	if err := session.Wait(); err != nil {
		return fmt.Errorf("error while waiting: %w", err)
	}
	return nil
}

func ioCopy(dest io.Writer, src io.Reader, errMessage string) {
	if _, err := io.Copy(dest, src); err != nil {
		panic(fmt.Sprintf("%s: %s", errMessage, err))
	}
}

func NewClient(server string, user string, options ...Option) (*Client, error) {
	client := &Client{
		options: Options{
			server:  server,
			user:    user,
			port:    22,
			keyPath: os.Getenv("HOME") + "/.ssh/id_rsa",
		},
	}
	for _, op := range options {
		err := op(&client.options)
		if err != nil {
			return nil, err
		}
	}

	client.sshConfig.User = user
	client.sshConfig.HostKeyCallback = ssh.InsecureIgnoreHostKey()

	if client.options.useKey {
		if signer, err := readKey(client.options.keyPath); err == nil {
			client.sshConfig.Auth = []ssh.AuthMethod{
				ssh.PublicKeys(*signer),
			}
		} else {
			return nil, err
		}
	} else if client.options.password != nil {
		client.sshConfig.Auth = []ssh.AuthMethod{
			ssh.Password(*client.options.password),
		}
	}

	if client.options.doConnect {
		err := client.Connect()
		if err != nil {
			return client, err
		}
	}
	return client, nil
}

func readKey(keyPath string) (*ssh.Signer, error) {
	key, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("Could not read private key %s: %w", keyPath, err)
	}
	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("Could not parse private key %s: %w", keyPath, err)
	}
	return &signer, nil
}
