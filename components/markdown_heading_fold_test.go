package components

import (
	"strings"
	"testing"
)

func TestMarkdownHeadingPrefixIsNonCopyableAndReportsHeadings(t *testing.T) {
	src := "# Overview\n\nBody paragraph.\n\n## Install\n\nDetails.\n"
	view, doc := layoutMarkdown(t, src, 360, MarkdownStyle{
		Size: 13,
		HeadingBlock: func(index int) MarkdownHeadingStyle {
			switch index {
			case 0:
				return MarkdownHeadingStyle{Prefix: "1", LeftInset: 20}
			case 2:
				return MarkdownHeadingStyle{Prefix: "1.1", LeftInset: 20, FoldedBadge: "…"}
			default:
				return MarkdownHeadingStyle{}
			}
		},
	})
	if got := len(doc.Blocks); got != 4 {
		t.Fatalf("blocks = %d, want 4", got)
	}
	headings := view.Headings()
	if len(headings) != 2 {
		t.Fatalf("headings = %d, want 2", len(headings))
	}
	if headings[0].Block != 0 || headings[0].Level != 1 {
		t.Fatalf("first heading = %+v, want block 0 level 1", headings[0])
	}
	if headings[1].Block != 2 || headings[1].Level != 2 {
		t.Fatalf("second heading = %+v, want block 2 level 2", headings[1])
	}
	plain := string(view.plain)
	if strings.Contains(plain, "1.1") || strings.Contains(plain, "…") {
		t.Fatalf("non-copyable heading decoration leaked into plain text: %q", plain)
	}
	if !strings.Contains(plain, "Overview") || !strings.Contains(plain, "Install") {
		t.Fatalf("plain text missing heading titles: %q", plain)
	}
}

func TestMarkdownBlockHiddenPreservesIndicesAnchorsAndCodeBlocks(t *testing.T) {
	src := "# First\n\nHidden body.\n\n```go\nfmt.Println(1)\n```\n\n# Second\n\nVisible [link](https://example.com).\n\n```go\nfmt.Println(2)\n```\n"
	full, doc := layoutMarkdown(t, src, 400, MarkdownStyle{
		Size:      13,
		CodeBlock: func(int) MarkdownCodeStyle { return MarkdownCodeStyle{HeaderHeight: 28} },
	})
	if len(doc.Blocks) != 6 {
		t.Fatalf("blocks = %d, want 6", len(doc.Blocks))
	}
	folded, _ := layoutMarkdown(t, src, 400, MarkdownStyle{
		Size:      13,
		CodeBlock: func(int) MarkdownCodeStyle { return MarkdownCodeStyle{HeaderHeight: 28} },
		BlockHidden: func(index int) bool {
			return index == 1 || index == 2
		},
	})
	if folded.Height() >= full.Height() {
		t.Fatalf("folded height %v should be smaller than full height %v", folded.Height(), full.Height())
	}
	if _, ok := folded.BlockAnchorTop(1); ok {
		t.Fatalf("hidden block 1 unexpectedly reported an anchor top")
	}
	if _, ok := folded.BlockAnchorTop(3); !ok {
		t.Fatalf("visible block 3 missing anchor top")
	}
	codes := folded.Codes()
	if len(codes) != 1 {
		t.Fatalf("visible codes = %d, want 1", len(codes))
	}
	if codes[0].Block != 5 {
		t.Fatalf("visible code block index = %d, want original doc index 5", codes[0].Block)
	}
	if folded.LinkCount() != 1 || folded.Link(0) != "https://example.com" {
		t.Fatalf("visible link = %d %q, want 1 https://example.com", folded.LinkCount(), folded.Link(0))
	}
	if y, ok := folded.YAtSource(src, doc.Blocks[3].Start); !ok || y <= 0 {
		t.Fatalf("YAtSource for visible heading after folded section = (%v, %v)", y, ok)
	}
}
