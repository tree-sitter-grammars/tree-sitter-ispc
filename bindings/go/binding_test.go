package tree_sitter_ispc_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_ispc "github.com/tree-sitter-grammars/tree-sitter-ispc/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_ispc.Language())
	if language == nil {
		t.Errorf("Error loading ISPC grammar")
	}
}
