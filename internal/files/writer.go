package files

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path"
	"slices"
	"strings"
)

func compressData(data []byte) (encoded []byte, err error) {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)

	if _, err = w.Write(data); err != nil {
		return nil, fmt.Errorf("failed to write to zlib writer: %w", err)
	}

	if err = w.Close(); err != nil {
		return nil, fmt.Errorf("failed to close zlib writer: %w", err)
	}

	return b.Bytes(), nil
}

func writeContent(hash string, data []byte) error {
	dir := path.Join(ObjectsPath, hash[:2])
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("error creating directory %s: %w", dir, err)
	}

	fullPath := path.Join(ObjectsPath, hash[:2], hash[2:])
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		return fmt.Errorf("failed to write %s content: %w", hash, err)
	}
	return nil
}

func WriteObject(filePath string) (sum string, err error) {
	if len(filePath) == 0 {
		return "", fmt.Errorf("filePath cannot be an empty string")
	}
	content, err := readFileContent(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read %s content: %w", filePath, err)
	}

	header := []byte(fmt.Sprintf("blob %d\x00", len(content)))

	content = slices.Concat(header, content)

	compressed, err := compressData(content)
	if err != nil {
		return "", fmt.Errorf("failed to compress %s file: %w", filePath, err)
	}
	sum = calculateSHA1(content)

	if err = writeContent(sum, compressed); err != nil {
		return "", fmt.Errorf("failed to write %s content: %w", sum, err)
	}
	// fmt.Println(checksum)
	return sum, nil
}

func WriteTreeObject(root string) (hash string, err error) {
	log.Println(root)
	fsys := os.DirFS(root)

	tree_index := make(map[string]GitTree, 16)
	tree_index[root] = NewGitTree()

	paths, err := os.ReadDir(root);

	if err != nil {
		return "", fmt.Errorf("failed to read root %s: %w", paths, err)
	}

	for _, d := range paths {

		if d.IsDir() {
			
		}
	}

	err := fs.WalkDir(
		fsys,
		".",
		func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if strings.HasPrefix(p, ".git") || p == "." {
				return nil
			}

			log.Println(p, d)

			if d.IsDir() {
				log.Println("Creating new tree for ", p)
				tree_index[p] = NewGitTree()
				return nil
			}

			sum, err := WriteObject(path.Join(root, p))
			if err != nil {
				return err
			}

			entry, err := NewTreeEntryFromDirEntry(d, sum)
			if err != nil {
				return fmt.Errorf("failed to create entry for %s: %w", p, err)
			}
			log.Println(entry)

			// tree_index[]
			tree := tree_index[path.Dir(p)]
			tree_index[path.Dir(p)] = append(tree, entry)
			log.Println(path.Dir(p))

			return nil
		},
	)
	if err != nil {
		return "", fmt.Errorf("error traversing %s: %w", root, err)
	}
	log.Println(tree_index)
	return "", nil
}
