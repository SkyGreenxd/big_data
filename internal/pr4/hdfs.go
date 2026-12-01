package pr4

import (
	"fmt"
	"io"
	"strings"

	"github.com/SkyGreenxd/bigdata/pkg/stream"
	"github.com/SkyGreenxd/bigdata/pkg/webhdfs"
)

func newHDFSClient() (*webhdfs.Client, error) {
	return webhdfs.New("namenode", 9870, "root")
}

func Upload(graph io.Reader) error {
	fs, err := newHDFSClient()
	if err != nil {
		return err
	}
	if err := fs.Mkdir("/pr4"); err != nil {
		return err
	}

	return fs.Create("/pr4/current", graph)
}

func readAuthorityNorm() (float64, error) {
	fs, err := newHDFSClient()
	if err != nil {
		return 0, err
	}
	file, err := fs.OpenReader("/pr4/authority-norm/part-00000")
	if err != nil {
		return 0, err
	}
	defer file.Close()

	var key string
	var norm float64
	if _, err := fmt.Fscan(file, &key, &norm); err != nil {
		return 0, fmt.Errorf("read authority norm: %w", err)
	}

	return norm, nil
}

func writeNormalizedHubs(norm float64, emit func(...string)) error {
	fs, err := newHDFSClient()
	if err != nil {
		return err
	}

	const dir = "/pr4/hub"
	files, err := fs.List(dir)
	if err != nil {
		return err
	}

	for _, status := range files {
		if status.Type != "FILE" || !strings.HasPrefix(status.PathSuffix, "part-") {
			continue
		}
		file, err := fs.OpenReader(dir + "/" + status.PathSuffix)
		if err != nil {
			return err
		}
		readErr := stream.Rows(file, func(fields []string) {
			fields[2] = value(normalizeScore(num(fields[2]), norm))
			emit(fields...)
		})
		_ = file.Close()
		if readErr != nil {
			return readErr
		}
	}

	return nil
}
