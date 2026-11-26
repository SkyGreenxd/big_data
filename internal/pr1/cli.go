package pr1

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/SkyGreenxd/bigdata/pkg/webhdfs"
)

const (
	historyLimit = 100
	commandLimit = 4096
)

type shell struct {
	client   *webhdfs.Client
	hdfsDir  string
	localDir string
	in       io.Reader
	out      io.Writer
	errOut   io.Writer
}

type commandSpec struct {
	usage       string
	names       int
	allowParent bool
}

var commands = []commandSpec{
	{"help", 0, false},
	{"mkdir <dir>", 1, false},
	{"lmkdir <dir>", 1, false},
	{"put <local-file>", 1, false},
	{"get <hdfs-file>", 1, false},
	{"append <local-file> <hdfs-file>", 2, false},
	{"lappend <source-file> <target-file>", 2, false},
	{"cat <hdfs-file>", 1, false},
	{"lcat <local-file>", 1, false},
	{"delete <hdfs-file>", 1, false},
	{"ldelete <local-file>", 1, false},
	{"ls", 0, false},
	{"cd <dir|..>", 1, true},
	{"lls", 0, false},
	{"lcd <dir|..>", 1, true},
	{"exit", 0, false},
	{"quit", 0, false},
}

func Run(args []string, in io.Reader, out, errOut io.Writer) int {
	if len(args) != 3 {
		_, _ = fmt.Fprintln(errOut, "Usage: pr1 <server> <port> <user>")

		return 2
	}

	port, err := strconv.Atoi(args[1])
	if err != nil {
		_, _ = fmt.Fprintln(errOut, "error: port must be an integer")

		return 2
	}

	client, err := webhdfs.New(args[0], port, args[2])
	if err != nil {
		_, _ = fmt.Fprintln(errOut, "error:", err)

		return 2
	}

	localDir, err := os.Getwd()
	if err != nil {
		_, _ = fmt.Fprintln(errOut, "error:", err)

		return 1
	}

	s := shell{client: client, hdfsDir: "/", localDir: localDir, in: in, out: out, errOut: errOut}
	if err := s.run(); err != nil {
		_, _ = fmt.Fprintln(errOut, "error:", err)

		return 1
	}

	return 0
}

func (s *shell) run() error {
	if _, err := fmt.Fprintln(s.out, "WebHDFS client. Type 'help' for commands, 'exit' to quit."); err != nil {
		return err
	}

	var history []string

	readLine := newLineReader(s.in, s.out)
	defer readLine.close()

	for {
		printcli := fmt.Sprintf("hdfs:%s local:%s> ", s.hdfsDir, s.localDir)

		line, err := readLine.read(printcli, history)
		if errors.Is(err, io.EOF) {
			_, err := fmt.Fprintln(s.out)

			return err
		}

		if err != nil {
			return err
		}

		if len(line) > commandLimit {
			_, _ = fmt.Fprintf(s.errOut, "error: command exceeds %d bytes\n", commandLimit)

			continue
		}

		if strings.TrimSpace(line) != "" {
			history = append(history, line)
			if len(history) > historyLimit {
				history = history[1:]
			}
		}

		args, err := parseCommand(line)
		if err != nil {
			_, _ = fmt.Fprintln(s.errOut, "error:", err)

			continue
		}

		if len(args) == 0 {
			continue
		}

		if args[0] == "exit" || args[0] == "quit" {
			return nil
		}

		if err := s.execute(args); err != nil {
			_, _ = fmt.Fprintln(s.errOut, "error:", err)
		}
	}
}

func (s *shell) execute(args []string) error {
	if err := validateCommand(args); err != nil {
		return err
	}

	switch args[0] {
	case "help":
		for _, command := range commands {
			if _, err := fmt.Fprintln(s.out, command.usage); err != nil {
				return err
			}
		}

		return nil
	case "mkdir":
		return s.client.Mkdir(path.Join(s.hdfsDir, args[1]))
	case "lmkdir":
		return os.Mkdir(filepath.Join(s.localDir, args[1]), 0o755)
	case "put":
		file, err := os.Open(filepath.Join(s.localDir, args[1]))
		if err != nil {
			return err
		}

		uploadErr := s.client.Create(path.Join(s.hdfsDir, args[1]), file)

		return errors.Join(uploadErr, file.Close())
	case "get":
		return s.download(args[1])
	case "append":
		file, err := os.Open(filepath.Join(s.localDir, args[1]))
		if err != nil {
			return err
		}

		appendErr := s.client.Append(path.Join(s.hdfsDir, args[2]), file)

		return errors.Join(appendErr, file.Close())
	case "lappend":
		return s.appendLocal(args[1], args[2])
	case "cat":
		return s.client.Open(path.Join(s.hdfsDir, args[1]), s.out)
	case "lcat":
		file, err := os.Open(filepath.Join(s.localDir, args[1]))
		if err != nil {
			return err
		}

		_, copyErr := io.Copy(s.out, file)

		return errors.Join(copyErr, file.Close())
	case "delete":
		return s.client.Delete(path.Join(s.hdfsDir, args[1]))
	case "ldelete":
		target := filepath.Join(s.localDir, args[1])

		info, err := os.Lstat(target)
		if err != nil {
			return err
		}

		if !info.Mode().IsRegular() {
			return fmt.Errorf("%q is not a regular file", args[1])
		}

		return os.Remove(target)
	case "ls":
		items, err := s.client.List(s.hdfsDir)
		if err != nil {
			return err
		}

		return printHDFSList(s.out, items)
	case "lls":
		return printLocalList(s.out, s.localDir)
	case "cd":
		return s.changeHDFSDir(args[1])
	case "lcd":
		return s.changeLocalDir(args[1])
	default:
		return fmt.Errorf("unknown command %q; type 'help'", args[0])
	}
}

func (s *shell) appendLocal(sourceName, targetName string) error {
	source, err := os.Open(filepath.Join(s.localDir, sourceName))
	if err != nil {
		return err
	}
	defer func() { _ = source.Close() }()

	sourceInfo, err := source.Stat()
	if err != nil {
		return err
	}

	if !sourceInfo.Mode().IsRegular() {
		return fmt.Errorf("%q is not a regular file", sourceName)
	}

	targetPath := filepath.Join(s.localDir, targetName)

	targetInfo, err := os.Stat(targetPath)
	if err != nil {
		return err
	}

	if !targetInfo.Mode().IsRegular() {
		return fmt.Errorf("%q is not a regular file", targetName)
	}

	if os.SameFile(sourceInfo, targetInfo) {
		return errors.New("source and target must be different files")
	}

	target, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return err
	}

	_, copyErr := io.Copy(target, source)

	return errors.Join(copyErr, target.Close())
}

func (s *shell) download(name string) (err error) {
	target := filepath.Join(s.localDir, name)

	file, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, file.Close())
		if err != nil {
			_ = os.Remove(target)
		}
	}()

	return s.client.Open(path.Join(s.hdfsDir, name), file)
}

func (s *shell) changeHDFSDir(name string) error {
	target := path.Join(s.hdfsDir, name)

	status, err := s.client.Status(target)
	if err != nil {
		return err
	}

	if status.Type != "DIRECTORY" {
		return fmt.Errorf("%q is not a directory", name)
	}

	s.hdfsDir = target

	return nil
}

func (s *shell) changeLocalDir(name string) error {
	target := filepath.Join(s.localDir, name)

	info, err := os.Stat(target)
	if err != nil {
		return err
	}

	if !info.IsDir() {
		return fmt.Errorf("%q is not a directory", name)
	}

	s.localDir = target

	return nil
}

func validateCommand(args []string) error {
	for _, command := range commands {
		if strings.Fields(command.usage)[0] != args[0] {
			continue
		}

		if len(args) != command.names+1 {
			return usage(command.usage)
		}

		for _, name := range args[1:] {
			if err := validName(name, command.allowParent); err != nil {
				return err
			}
		}

		return nil
	}

	return fmt.Errorf("unknown command %q; type 'help'", args[0])
}

func validName(name string, allowParent bool) error {
	if allowParent && name == ".." {
		return nil
	}

	if name == "" || name == "." || name == ".." || strings.Contains(name, "/") {
		return errors.New("name must be a single file or directory name without '/'")
	}

	return nil
}

func parseCommand(line string) ([]string, error) {
	var (
		args    []string
		current strings.Builder
		quote   rune
	)

	escaped := false
	tokenStarted := false
	flush := func() {
		if tokenStarted {
			args = append(args, current.String())
			current.Reset()

			tokenStarted = false
		}
	}

	for _, r := range line {
		if escaped {
			current.WriteRune(r)

			tokenStarted = true
			escaped = false

			continue
		}

		if r == '\\' && quote != '\'' {
			escaped = true
			tokenStarted = true

			continue
		}

		if quote != 0 {
			if r == quote {
				quote = 0
			} else {
				current.WriteRune(r)
			}

			continue
		}

		if r == '\'' || r == '"' {
			quote = r
			tokenStarted = true
		} else if unicode.IsSpace(r) {
			flush()
		} else {
			current.WriteRune(r)

			tokenStarted = true
		}
	}

	if escaped {
		return nil, errors.New("unfinished escape at end of command")
	}

	if quote != 0 {
		return nil, errors.New("unterminated quote")
	}

	flush()

	return args, nil
}

func usage(value string) error { return fmt.Errorf("usage: %s", value) }

func printHDFSList(out io.Writer, items []webhdfs.FileStatus) error {
	sort.Slice(items, func(i, j int) bool {
		return items[i].PathSuffix < items[j].PathSuffix
	})

	if _, err := fmt.Fprintln(out, "Directories:"); err != nil {
		return err
	}

	for _, item := range items {
		if item.Type == "DIRECTORY" {
			if _, err := fmt.Fprintf(out, "  %s/\n", item.PathSuffix); err != nil {
				return err
			}
		}
	}

	if _, err := fmt.Fprintln(out, "Files:"); err != nil {
		return err
	}

	for _, item := range items {
		if item.Type != "DIRECTORY" {
			if _, err := fmt.Fprintf(out, "  %s\t%d bytes\n", item.PathSuffix, item.Length); err != nil {
				return err
			}
		}
	}

	return nil
}

func printLocalList(out io.Writer, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	if _, err := fmt.Fprintln(out, "Directories:"); err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			if _, err := fmt.Fprintf(out, "  %s/\n", entry.Name()); err != nil {
				return err
			}
		}
	}

	if _, err := fmt.Fprintln(out, "Files:"); err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintf(out, "  %s\t%d bytes\n", entry.Name(), info.Size()); err != nil {
			return err
		}
	}

	return nil
}
