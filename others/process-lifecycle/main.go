// Command process-lifecycle is a controlled process tree and LSP regression fixture.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/winezer0/processkit/processrunner"
)

var (
	mode       = flag.String("mode", defaultMode(), "fixture mode")
	directory  = flag.String("directory", os.Getenv("PROCESS_LIFECYCLE_DIRECTORY"), "identity and heartbeat directory")
	behavior   = flag.String("behavior", "normal", "LSP response behavior")
	outputPath = flag.String("output", "", "SCIP output file")
	indexInput = flag.String("index-input", "", "SCIP fixture input file")
)

// defaultMode permits argument-free command liveness checks to reuse the fixture.
func defaultMode() string {
	if value := os.Getenv("PROCESS_LIFECYCLE_MODE"); value != "" {
		return value
	}
	return "lsp"
}

// main selects one deterministic fixture behavior.
func main() {
	if !strings.HasPrefix(*mode, "picker") {
		flag.Parse()
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run executes the requested process role.
func run() error {
	if *directory != "" {
		if err := os.WriteFile(filepath.Join(*directory, *mode+".pid"), []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
			return err
		}
	}
	switch *mode {
	case "picker":
		fmt.Print(os.Getenv("PROCESS_LIFECYCLE_PICKER_RESULT"))
		return nil
	case "picker-fail":
		return fmt.Errorf("fixture picker failure")
	case "wait", "picker-wait":
		for {
			time.Sleep(time.Second)
		}
	case "scip":
		return os.WriteFile(*outputPath, []byte("fixture index"), 0600)
	case "scip-empty":
		return os.WriteFile(*outputPath, []byte(`{"documents":[{"relative_path":"empty.go"}]}`), 0600)
	case "scip-input":
		if *indexInput == "" {
			return fmt.Errorf("SCIP fixture input is required")
		}
		data, err := os.ReadFile(*indexInput)
		if err != nil {
			return err
		}
		return os.WriteFile(*outputPath, data, 0600)
	case "echo":
		_, err := io.Copy(os.Stdout, os.Stdin)
		return err
	case "output":
		fmt.Print("fixture healthy")
		return nil
	case "failed":
		fmt.Print("fixture failed")
		os.Exit(7)
	case "owner":
		handle, err := processrunner.Start(context.Background(), processrunner.Invocation{Binary: os.Args[0], Args: childArgs("launcher")}, processrunner.RunOptions{})
		if err != nil {
			return err
		}
		_, err = handle.Wait(context.Background())
		return err
	case "launcher", "launcher-exit":
		child := exec.Command(os.Args[0], childArgs("heartbeat")...)
		child.Stdout, child.Stderr = os.Stdout, os.Stderr
		if err := child.Start(); err != nil {
			return err
		}
		if *mode == "launcher-exit" {
			for index := 0; index < 500; index++ {
				if _, err := os.Stat(filepath.Join(*directory, "heartbeat.pid")); err == nil {
					return nil
				}
				time.Sleep(10 * time.Millisecond)
			}
			return fmt.Errorf("heartbeat child did not start")
		}
		return child.Wait()
	case "heartbeat":
		for {
			if err := os.WriteFile(filepath.Join(*directory, "heartbeat"), []byte(time.Now().String()), 0600); err != nil {
				return err
			}
			time.Sleep(20 * time.Millisecond)
		}
	case "lsp":
		return serveLSP(os.Stdin, os.Stdout)
	case "tcp-lsp":
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
		defer listener.Close()
		if err := os.WriteFile(filepath.Join(*directory, "address"), []byte(listener.Addr().String()), 0600); err != nil {
			return err
		}
		for {
			connection, err := listener.Accept()
			if err != nil {
				return err
			}
			_ = serveLSP(connection, connection)
			_ = connection.Close()
		}
	case "lsp-launcher":
		child := exec.Command(os.Args[0], append(childArgs("lsp"), "-behavior", *behavior)...)
		child.Stdin, child.Stdout, child.Stderr = os.Stdin, os.Stdout, os.Stderr
		return child.Run()
	}
	return fmt.Errorf("unknown fixture mode: %s", *mode)
}

// childArgs preserves the process identity directory across child launches.
func childArgs(role string) []string { return []string{"-mode", role, "-directory", *directory} }

// serveLSP implements only lifecycle messages needed by regression tests.
func serveLSP(input io.Reader, output io.Writer) error {
	reader := bufio.NewReader(input)
	for {
		message, err := readMessage(reader)
		if err != nil {
			if *behavior == "ignore-shutdown" {
				for {
					time.Sleep(time.Second)
				}
			}
			return err
		}
		method, _ := message["method"].(string)
		switch method {
		case "initialize":
			if *behavior == "ignore-initialize" {
				continue
			}
			if *behavior == "fail-initialize" {
				err = writeMessage(output, map[string]any{"jsonrpc": "2.0", "id": message["id"], "error": map[string]any{"code": -32000, "message": "fixture initialize failure"}})
			} else {
				err = writeMessage(output, map[string]any{"jsonrpc": "2.0", "id": message["id"], "result": map[string]any{"capabilities": map[string]any{}}})
			}
		case "shutdown":
			if *behavior == "ignore-shutdown" {
				continue
			}
			if *behavior == "delayed-shutdown" {
				time.Sleep(1500 * time.Millisecond)
			}
			err = writeMessage(output, map[string]any{"jsonrpc": "2.0", "id": message["id"], "result": nil})
		case "exit":
			if *behavior != "ignore-shutdown" {
				return nil
			}
		}
		if err != nil {
			return err
		}
	}
}

// readMessage parses a single Content-Length frame.
func readMessage(reader *bufio.Reader) (map[string]any, error) {
	length := 0
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}
		if line == "\r\n" {
			break
		}
		if value, ok := strings.CutPrefix(line, "Content-Length:"); ok {
			length, err = strconv.Atoi(strings.TrimSpace(value))
			if err != nil {
				return nil, err
			}
		}
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(reader, body); err != nil {
		return nil, err
	}
	var message map[string]any
	err := json.Unmarshal(body, &message)
	return message, err
}

// writeMessage writes a complete LSP frame to stdout.
func writeMessage(output io.Writer, value any) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(output, "Content-Length: %d\r\n\r\n%s", len(body), body)
	return err
}
