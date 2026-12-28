// Sockets: a client process talks to a server over a Unix socket and over TCP.
package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	if len(os.Args) > 3 && os.Args[1] == "client" {
		client(os.Args[2], os.Args[3])
		return
	}

	dir, err := os.MkdirTemp("", "sock-*")
	check(err)
	defer os.RemoveAll(dir)

	serve("unix", filepath.Join(dir, "app.sock")) // same machine only
	serve("tcp", "127.0.0.1:0")                   // works across a network; port 0 = any free port
}

// serve listens, starts a client process and answers its one request.
func serve(network, address string) {
	// The server starts listening for connections.
	listener, err := net.Listen(network, address)
	check(err)
	defer listener.Close()
	fmt.Printf("server PID=%d listening on %s %s\n", os.Getpid(), network, listener.Addr())

	self, err := os.Executable()
	check(err)
	cmd := exec.Command(self, "client", network, listener.Addr().String())
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	check(cmd.Start())

	// Accept waits until a client connects.
	conn, err := listener.Accept()
	check(err)
	defer conn.Close()
	// Give up after 5 seconds rather than wait forever.
	check(conn.SetDeadline(time.Now().Add(5 * time.Second)))

	// Read the request up to the end of the line.
	request, err := bufio.NewReader(conn).ReadString('\n')
	check(err)
	// Reply with the request in capital letters.
	_, err = fmt.Fprint(conn, strings.ToUpper(request))
	check(err)
	check(cmd.Wait())
}

func client(network, address string) {
	// The client connects to the server.
	conn, err := net.DialTimeout(network, address, 5*time.Second)
	check(err)
	defer conn.Close()

	_, err = fmt.Fprintf(conn, "hello over %s\n", network)
	check(err)
	reply, err := bufio.NewReader(conn).ReadString('\n')
	check(err)
	fmt.Printf("client PID=%d got reply: %s", os.Getpid(), reply)
}

// check stops the program if an operation failed.
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
