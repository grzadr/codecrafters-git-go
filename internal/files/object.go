package files

import (
	"bytes"
	"fmt"
	"io/fs"
	"iter"
	"log"
	"strconv"
	"strings"
	"time"
)

type ByteBuffer struct {
	buf    []byte
	offset int
	size   int
}

func NewByteBuffer(size int) *ByteBuffer {
	return &ByteBuffer{
		buf:    make([]byte, size),
		offset: 0,
		size:   size,
	}
}

func (b ByteBuffer) Left() int {
	return b.size - b.offset
}

func (b ByteBuffer) check(step int) {
	if step > b.Left() {
		panic("no buffer capacity left")
	}
}

func (b *ByteBuffer) Write(data []byte) {
	b.check(len(data))

	b.offset += copy(b.buf[b.offset:], data)
}

func (b *ByteBuffer) Set(data byte) {
	b.check(1)
	b.buf[b.offset] = data
	b.offset += 1
}

func (b *ByteBuffer) Skip(step int) {
	b.check(step)
	b.offset += step
}

type GitObjectType int

const (
	GitObjectTypeUnknown GitObjectType = iota
	GitObjectTypeBlob
	GitObjectTypeTree
	GitObjectTypeCommit
)

func NewGitObjectType(name string) GitObjectType {
	switch name {
	case "blob":
		return GitObjectTypeBlob
	case "tree":
		return GitObjectTypeTree
	case "commit":
		return GitObjectTypeCommit
	default:
		return GitObjectTypeUnknown
	}
}

func (t GitObjectType) String() string {
	switch t {
	case GitObjectTypeBlob:
		return "blob"
	case GitObjectTypeTree:
		return "tree"
	case GitObjectTypeCommit:
		return "commit"
	default:
		return ""
	}
}

type GitObjectHeader struct {
	Type GitObjectType
	Size string
}

func NewGitObjectHeader(
	objectType string,
	objectSize string,
) (header GitObjectHeader, err error) {
	header.Type = NewGitObjectType(objectType)
	if header.Type == GitObjectTypeUnknown {
		return header, fmt.Errorf(
			"unknown object type %s",
			objectType,
		)
	}

	header.Size = objectSize

	return
}

func (h GitObjectHeader) byteSize() int {
	return len(h.Type.String()) + 1 + len(h.Size) + 1
}

func (h *GitObjectHeader) Bytes(buf *[]byte) int {
	offset := copy(*buf, []byte(h.Type.String()))
	(*buf)[offset] = ' '
	offset += 1
	offset += copy((*buf)[offset:], []byte(h.Size))

	return offset + 1
}

func (h GitObjectHeader) ObjectSize() int {
	size, _ := strconv.Atoi(h.Size)
	return size
}

type GitObject struct {
	Hash   Checksum
	Header GitObjectHeader
	Data   []byte
}

func NewGitObject(hash string) (obj GitObject, err error) {
	obj.Hash, err = NewChecksum(hash)
	if err != nil {
		return obj, fmt.Errorf("failed to check hash %s: %w", hash, err)
	}
	content, err := readObject(obj.Hash)
	if err != nil {
		return obj, fmt.Errorf("error reading object %s: %w", hash, err)
	}

	headerData, data, found := bytes.Cut(content, []byte{0x0})
	obj.Data = data

	if !found {
		return obj, fmt.Errorf(
			"error reading object %s: null byte not found",
			hash,
		)
	}

	objectTypeStr, sizeStr, found := strings.Cut(string(headerData), " ")
	if !found {
		return obj, fmt.Errorf(
			"error reading object %s: malformed header",
			hash,
		)
	}

	obj.Header, err = NewGitObjectHeader(objectTypeStr, sizeStr)
	if !found {
		return obj, fmt.Errorf(
			"error reading object %s: malformed header: %w",
			hash,
			err,
		)
	}

	return
}

func NewGitObjectFromData(
	objectType GitObjectType,
	data []byte,
) (obj GitObject) {
	obj.Header = GitObjectHeader{
		Type: objectType,
		Size: strconv.Itoa(len(data)),
	}
	obj.Data = data
	obj.Hash = NewChecksumFromData(obj.Byte())

	return
}

func (o GitObject) ObjSize() (size int) {
	return o.Header.byteSize() + len(o.Data)
}

func (o GitObject) Byte() (data []byte) {
	data = make([]byte, o.ObjSize())
	offset := o.Header.Bytes(&data)

	copy(data[offset:], o.Data)
	return
}

func (o GitObject) Save() error {
	compressed, err := compressData(o.Byte())
	if err != nil {
		return fmt.Errorf("failed to compress %s file: %w", o.Hash, err)
	}
	return writeContent(o.Hash, compressed)
}

type GitBlobObject struct {
	GitObject
}

func NewGitBlobObject(hash string) (blob GitBlobObject, err error) {
	blob.GitObject, err = NewGitObject(hash)
	if err != nil {
		return
	}
	if blob.Header.Type != GitObjectTypeBlob {
		return blob, fmt.Errorf("error reading %s: not blob object", hash)
	}

	return
}

func NewGitBlobObjectFromData(data []byte) (obj GitBlobObject) {
	obj.GitObject = NewGitObjectFromData(GitObjectTypeBlob, data)
	return
}

func NewGitBlobObjectFromPath(path string) (obj GitBlobObject, err error) {
	content, err := readFileContent(path)
	if err != nil {
		return GitBlobObject{}, err
	}

	obj = NewGitBlobObjectFromData(content)

	return
}

type GitTreeObject struct {
	GitObject
}

func NewGitTreeObject(hash string) (tree GitTreeObject, err error) {
	tree.GitObject, err = NewGitObject(hash)
	if err != nil {
		return
	}
	if tree.Header.Type != GitObjectTypeTree {
		return tree, fmt.Errorf("error reading %s: not tree object", hash)
	}

	return
}

func NewGitTreeObjectFromData(data []byte) (obj GitTreeObject) {
	obj.GitObject = NewGitObjectFromData(GitObjectTypeTree, data)
	return
}

type ObjectMode int

const (
	ObjectModeInvalid      ObjectMode = -1
	ObjectModeRegular      ObjectMode = 100644
	ObjectModeExecutable   ObjectMode = 100755
	ObjectModeSymbolicLint ObjectMode = 120000
	ObjectModeDirectory    ObjectMode = 40000
)

func (m ObjectMode) String() string {
	return (strconv.Itoa(int(m)))
}

func NewObjectMode(mode string) (ObjectMode, error) {
	m, err := strconv.Atoi(mode)
	if err != nil {
		return ObjectModeInvalid, fmt.Errorf(
			"failed to convert mode %s: %w",
			mode,
			err,
		)
	}
	switch obj := ObjectMode(m); obj {
	case ObjectModeRegular,
		ObjectModeExecutable,
		ObjectModeSymbolicLint,
		ObjectModeDirectory:
		return obj, nil
	default:
		return ObjectModeInvalid, fmt.Errorf("unknown object mode %s", mode)
	}
}

type EntryHeader struct {
	Mode ObjectMode
	Name string
}

func NewEntryHeader(mode string, name string) (header EntryHeader, err error) {
	header.Name = name
	header.Mode, err = NewObjectMode(mode)
	return
}

func (h EntryHeader) byteSize() int {
	return len(h.Mode.String()) + 1 + len(h.Name) + 1
}

func (h EntryHeader) Bytes(buf *ByteBuffer) {
	buf.Write([]byte(h.Mode.String()))
	buf.Set(' ')
	buf.Write([]byte(h.Name))
	buf.Skip(1)
}

type GitTreeEntry struct {
	Header EntryHeader
	Hash   Checksum
}

func NewTreeEntry(data []byte) (entry GitTreeEntry, err error) {
	nameData, sumData, found := bytes.Cut(data, []byte{0x0})

	if !found {
		return GitTreeEntry{}, fmt.Errorf("tree entry missing 0x0 byte")
	}

	mode, name, found := strings.Cut(string(nameData), " ")

	if !found {
		return GitTreeEntry{}, fmt.Errorf(
			"tree entry missing space separator in header",
		)
	}

	if entry.Header, err = NewEntryHeader(mode, name); err != nil {
		return
	}
	entry.Hash = Checksum(sumData)

	return
}

func (g GitTreeEntry) byteSize() int {
	return g.Header.byteSize() + g.Hash.byteSize()
}

func (g GitTreeEntry) Bytes(buf *ByteBuffer) {
	g.Header.Bytes(buf)
	buf.Write(g.Hash[:])
}

func NewTreeEntryFromDirEntry(
	dir fs.DirEntry,
	hash Checksum,
) (entry GitTreeEntry, err error) {
	if dir.IsDir() {
		entry.Header = EntryHeader{
			Name: dir.Name(),
			Mode: ObjectModeDirectory,
		}
	} else {
		entry.Header = EntryHeader{
			Name: dir.Name(),
			Mode: ObjectModeRegular,
		}
	}

	entry.Hash = hash

	return
}

type NextGitTreeEntry struct {
	Entry GitTreeEntry
	Err   error
}

const CheckSumByteSize = 20

func IterTreeObject(tree GitTreeObject) iter.Seq[NextGitTreeEntry] {
	return func(yield func(NextGitTreeEntry) bool) {
		data := tree.Data

		for len(data) > 0 {
			offset := bytes.Index(data, []byte{0x0}) + CheckSumByteSize + 1

			if offset > len(data) {
				yield(
					NextGitTreeEntry{Err: fmt.Errorf("unexpected end of data")},
				)
				return
			}

			entry, err := NewTreeEntry(data[:offset])
			if !yield(NextGitTreeEntry{Entry: entry, Err: err}) {
				return
			}
			data = data[offset:]
		}
	}
}

type GitTree struct {
	ByteSize int
	Entries  []GitTreeEntry
}

func NewGitTree() *GitTree {
	return &GitTree{Entries: make([]GitTreeEntry, 0, 128)}
}

func (t *GitTree) Append(entry GitTreeEntry) {
	t.Entries = append(t.Entries, entry)
	t.ByteSize += entry.byteSize()
}

func (t GitTree) AsObject() (obj GitTreeObject) {
	data := NewByteBuffer(t.ByteSize)

	for _, entry := range t.Entries {
		entry.Bytes(data)
	}

	return NewGitTreeObjectFromData(data.buf)
}

type CommitParents []Checksum

type User struct {
	Name        string
	Email       string
	DateSeconds int
	TimeZone    string
}

func NewUser() User {
	now := time.Now()

	return User{
		Name:        "John Doe",
		Email:       "john.doe@at.com",
		DateSeconds: int(now.Unix()),
		TimeZone:    now.Format("-0700"),
	}
}

func (u User) String() string {
	return fmt.Sprintf(
		"%s <%s> %d %s",
		u.Name,
		u.Email,
		u.DateSeconds,
		u.TimeZone,
	)
}

type GitCommit struct {
	Tree     Checksum
	Parents  CommitParents
	Author   User
	Commiter User
	Message  string
}

func NewGitCommit(
	tree Checksum,
	parents CommitParents,
	message string,
) *GitCommit {
	return &GitCommit{
		Tree:     tree,
		Parents:  parents,
		Author:   NewUser(),
		Commiter: NewUser(),
		Message:  message,
	}
}

func (c *GitCommit) asObject() GitObject {
	log.Printf("%v\n", *c)
	buf := make([]byte, 0, 4096)
	buf = fmt.Appendf(buf, "tree %s\n", c.Tree)
	for _, p := range c.Parents {
		buf = fmt.Appendf(buf, "parent %s\n", p)
	}
	buf = fmt.Appendf(buf, "author %s\n", c.Author)
	buf = fmt.Appendf(buf, "commiter %s\n", c.Commiter)
	buf = fmt.Appendf(buf, "\n%s\n", c.Message)

	log.Printf("%s\n", string(buf))

	return NewGitObjectFromData(GitObjectTypeCommit, buf)
}
