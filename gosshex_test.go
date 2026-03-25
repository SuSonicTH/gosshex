package gosshex

import (
	"fmt"
	"testing"
)

func TestConnect(t *testing.T) {
	client, err := NewClient("192.168.0.2", "mike", UseKey, DoConnect)
	if err != nil {
		t.Errorf("Could not init: %s", err)
	}
	defer client.Close()

	stdout, stderr, err := client.Execute("ls -la")
	if err != nil {
		t.Errorf("Could not execute: %s", err)
	}
	fmt.Printf("out:>\n%s<\n", stdout)
	fmt.Printf("err:>\n%s<\n", stderr)
}

func TestConnectStd(t *testing.T) {
	client, err := NewClient("192.168.0.2", "mike", UseKey, DoConnect)
	if err != nil {
		t.Errorf("Could not init: %s", err)
	}
	defer client.Close()

	err = client.ExecuteStd("ls -la")
	if err != nil {
		t.Errorf("Could not execute: %s", err)
	}
}
