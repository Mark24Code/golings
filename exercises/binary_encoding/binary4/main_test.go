// binary4
// 使用 io.ReaderAt 在某个偏移处读取固定大小的页。

// I AM NOT DONE
package main_test

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

// 分页文件是一个由固定大小页组成的数组，按编号寻址，就像磁盘上每个 B 树
// 的布局方式一样：
//
//	0        100                pageSize            2*pageSize
//	├─────────┼─────────────────────┼───────────────────┤
//	│ 100 字节 │  第 1 页内容        │  第 2 页          │  …
//	│  头部    │                     │                   │
//
// 页从 1 开始编号，所以第 n 页从 (n-1)*pageSize 开始。第 1 页是例外：
// 它与一个 100 字节的文件头共享同一页，所以它的内容从偏移 100 开始。
const fileHeaderSize = 100

// ErrNoSuchPage 在页号不在文件中时返回。
var ErrNoSuchPage = errors.New("no such page")

// ReadPage 从分页文件中返回第 n 页的内容。
//
// io.ReaderAt 在绝对偏移处读取而不需要 seek，所以可以从多个 goroutine 安全
// 调用，也不需要自己的游标——这正是每种随机访问格式都选用它而不是
// Seek+Read 的原因。
//
// io.ReadFull 会把短读取变成错误：ReaderAt 合法地可能返回少于请求的字节数，
// 而一个拿到半页的页解码器会报告胡言乱语，而不是错误。
func ReadPage(ra io.ReaderAt, pageSize, n int) ([]byte, error) {
	// FIXME：算出第 n 页从哪里开始、有多长——记住页从 1 开始编号，并且
	// 第 1 页与 100 字节的文件头共享同一页——然后在该偏移处精确读取那么多
	// 字节。读取越过文件末尾是 ErrNoSuchPage，而不是要透传的 io 错误。
	_ = io.NewSectionReader
	_ = errors.Is
	return nil, ErrNoSuchPage
}

// file 构建一个 pageSize 为 256 的三页文件：一个 100 字节的头部，然后是
// 第 1 页的内容，接着第 2 页和第 3 页各自用它们的页号填充。
func file(pageSize int) []byte {
	buf := make([]byte, 0, pageSize*3)
	buf = append(buf, bytes.Repeat([]byte{0xaa}, fileHeaderSize)...)
	buf = append(buf, bytes.Repeat([]byte{1}, pageSize-fileHeaderSize)...)
	buf = append(buf, bytes.Repeat([]byte{2}, pageSize)...)
	buf = append(buf, bytes.Repeat([]byte{3}, pageSize)...)
	return buf
}

func TestReadPageSkipsTheFileHeader(t *testing.T) {
	const pageSize = 256
	got, err := ReadPage(bytes.NewReader(file(pageSize)), pageSize, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != pageSize-fileHeaderSize {
		t.Fatalf("page 1 is %d bytes, want %d", len(got), pageSize-fileHeaderSize)
	}
	if got[0] != 1 {
		t.Errorf("page 1 starts with %#02x — the 100-byte file header was not skipped", got[0])
	}
}

func TestReadPageIsOneBased(t *testing.T) {
	const pageSize = 256
	data := file(pageSize)

	for _, n := range []int{2, 3} {
		got, err := ReadPage(bytes.NewReader(data), pageSize, n)
		if err != nil {
			t.Fatalf("page %d: %v", n, err)
		}
		if len(got) != pageSize {
			t.Fatalf("page %d is %d bytes, want %d", n, len(got), pageSize)
		}
		if got[0] != byte(n) {
			t.Errorf("page %d starts with %d — off by one page?", n, got[0])
		}
	}
}

func TestReadPageOutOfRange(t *testing.T) {
	const pageSize = 256
	data := file(pageSize)

	for _, n := range []int{0, 4, 99} {
		if _, err := ReadPage(bytes.NewReader(data), pageSize, n); !errors.Is(err, ErrNoSuchPage) {
			t.Errorf("page %d: err = %v, want ErrNoSuchPage", n, err)
		}
	}
}
