package projctx

import (
	"fmt"
	"strings"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

const indexHeader = `# Project context

Facts about this repository that change what an agent does, written by ` + "`auto context`" + `.
Each line points at the fact's file, which holds its evidence and its check; read it when your
change touches what the line names. Change facts with ` + "`auto context approve|reject`" + `, not here.

`

// WriteIndex rewrites the index from the fact files, one line per fact;
// with no facts the index is removed. An index that does not start with
// the generated header is a person's file: it is neither replaced nor
// removed, and writing a fact while it is there is refused.
func (s Store) WriteIndex() error {
	if err := s.indexWritable(); err != nil {
		return err
	}
	facts, err := s.Approved()
	if err != nil {
		return err
	}
	if len(facts) == 0 {
		return harnessfb.RemoveFile(s.Root, IndexFile)
	}
	return harnessfb.WriteFile(s.Root, IndexFile, []byte(indexHeader+indexLines(facts, "")))
}

// indexWritable refuses an index a person wrote.
func (s Store) indexWritable() error {
	if data, err := harnessfb.ReadFile(s.Root, IndexFile); err == nil && !strings.HasPrefix(string(data), indexHeader) {
		return fmt.Errorf("%s는 auto context가 쓴 색인이 아니어서 바꾸지 않습니다; 옮긴 뒤 다시 실행하세요", IndexFile)
	}
	return nil
}

// indexLines renders one line per fact; prefix is prepended to the link.
func indexLines(facts []Fact, prefix string) string {
	var b strings.Builder
	for _, f := range facts {
		fmt.Fprintf(&b, "- [%s](%s%s.md): %s\n", f.ID, prefix, f.ID, oneLine(f.Claim))
	}
	return b.String()
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
