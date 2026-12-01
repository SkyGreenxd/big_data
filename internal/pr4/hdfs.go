package pr4

import (
	"fmt"
	"io"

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

func readNorms() (authority, hub float64, err error) {
	fs, err := newHDFSClient()
	if err != nil {
		return 0, 0, err
	}
	file, err := fs.OpenReader("/pr4/norm/part-00000")
	if err != nil {
		return 0, 0, err
	}
	defer file.Close()

	var key string
	if _, err := fmt.Fscan(file, &key, &authority, &hub); err != nil {
		return 0, 0, fmt.Errorf("read HITS norms: %w", err)
	}

	return authority, hub, nil
}
