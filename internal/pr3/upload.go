package pr3

import (
	"fmt"
	"os"

	"github.com/SkyGreenxd/bigdata/pkg/webhdfs"
)

const hdfsInputDir = "/pr3/input"

func newHDFSClient() (*webhdfs.Client, error) {
	return webhdfs.New("127.0.0.1", 50070, "root")
}

func Upload() error {
	fs, err := newHDFSClient()
	if err != nil {
		return err
	}

	for _, table := range []string{"customers", "products", "purchases"} {
		dir := hdfsInputDir + "/" + table
		if err := fs.Mkdir(dir); err != nil {
			return fmt.Errorf("create %s: %w", dir, err)
		}

		file, err := os.Open("data/" + table + "/data.tsv")
		if err != nil {
			return err
		}
		uploadErr := fs.Create(dir+"/data.tsv", file)
		_ = file.Close()
		if uploadErr != nil {
			return fmt.Errorf("upload %s/data.tsv: %w", dir, uploadErr)
		}
	}

	return nil
}
