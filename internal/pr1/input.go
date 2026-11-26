package pr1

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

type lineReader struct {
	in      *bufio.Reader
	out     io.Writer
	file    *os.File
	stty    string
	modeRaw bool
}

func newLineReader(in io.Reader, out io.Writer) *lineReader {
	r := &lineReader{in: bufio.NewReader(in), out: out}

	file, ok := in.(*os.File)
	if !ok || out != os.Stdout {
		return r
	}

	cmd := exec.Command("stty", "-g")
	cmd.Stdin = file

	state, err := cmd.Output()
	if err != nil {
		return r
	}

	cmd = exec.Command(
		"stty",
		"-echo",
		"-icanon",
		"-isig",
		"min", "1",
		"time", "0",
	)

	cmd.Stdin = file
	if err := cmd.Run(); err != nil {
		return r
	}

	r.file = file
	r.stty = strings.TrimSpace(string(state))
	r.modeRaw = true

	return r
}

func (r *lineReader) close() {
	if !r.modeRaw {
		return
	}

	cmd := exec.Command("stty", r.stty)
	cmd.Stdin = r.file
	_ = cmd.Run()
}

func (r *lineReader) read(prompt string, history []string) (string, error) {
	if _, err := fmt.Fprint(r.out, prompt); err != nil {
		return "", err
	}

	if !r.modeRaw {
		line, err := r.in.ReadString('\n')
		if errors.Is(err, io.EOF) && line != "" {
			return strings.TrimSuffix(line, "\r"), nil
		}

		return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"), err
	}

	return r.readKeys(prompt, history)
}

func (r *lineReader) readKeys(prompt string, history []string) (string, error) {
	var line, draft string

	position := len(history)
	redraw := func() error {
		_, err := fmt.Fprintf(r.out, "\r\x1b[2K%s%s", prompt, line)

		return err
	}

	for {
		key, _, err := r.in.ReadRune()
		if err != nil {
			return "", err
		}

		switch key {
		case '\r', '\n':
			_, err := fmt.Fprintln(r.out)

			return line, err
		case 3:
			return "", io.EOF
		case 127, '\b':
			if line != "" {
				runes := []rune(line)
				line = string(runes[:len(runes)-1])

				if err := redraw(); err != nil {
					return "", err
				}
			}
		case 27:
			next, _, err := r.in.ReadRune()
			if err != nil {
				return "", err
			}

			if next != '[' {
				continue
			}

			arrow, _, err := r.in.ReadRune()
			if err != nil {
				return "", err
			}

			switch arrow {
			case 'A':
				if position > 0 {
					if position == len(history) {
						draft = line
					}

					position--
					line = history[position]

					if err := redraw(); err != nil {
						return "", err
					}
				}
			case 'B':
				if position < len(history) {
					position++
					if position == len(history) {
						line = draft
					} else {
						line = history[position]
					}

					if err := redraw(); err != nil {
						return "", err
					}
				}
			}
		default:
			if key >= ' ' && len(line)+len(string(key)) <= commandLimit {
				line += string(key)
				if _, err := fmt.Fprint(r.out, string(key)); err != nil {
					return "", err
				}
			}
		}
	}
}
