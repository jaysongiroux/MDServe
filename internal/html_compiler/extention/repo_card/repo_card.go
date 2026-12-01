// Package repocard provides a Goldmark extension for GitHub repository cards
// Renders repository links as self-contained HTML cards.
//
// Notation:
// :::repo
// jaysongiroux/mdserve
// :::
package repocard

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/jaysongiroux/mdserve/internal/logger"
	"github.com/yuin/goldmark"
	gast "github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var KindRepoCard = gast.NewNodeKind("RepoCard")

type RepoCardNode struct {
	gast.BaseBlock
	Owner string
	Repo  string
}

func (n *RepoCardNode) Kind() gast.NodeKind {
	return KindRepoCard
}

func (n *RepoCardNode) Dump(source []byte, level int) {
	gast.DumpHelper(n, source, level, map[string]string{
		"Owner": n.Owner,
		"Repo":  n.Repo,
	}, nil)
}

type repoCardParser struct{}

func NewRepoCardParser() parser.BlockParser {
	return &repoCardParser{}
}

func (p *repoCardParser) Trigger() []byte {
	return []byte{':'}
}

func (p *repoCardParser) Open(
	parent gast.Node,
	reader text.Reader,
	pc parser.Context,
) (gast.Node, parser.State) {
	line, segment := reader.PeekLine()
	lineStr := strings.TrimSpace(string(line))

	if lineStr != ":::repo" {
		return nil, parser.NoChildren
	}

	// Advance past :::repo line
	reader.Advance(segment.Len())

	var owner, repo string

	// Read lines until we find closing :::
	for {
		line, segment := reader.PeekLine()
		if line == nil {
			break
		}

		lineStr := strings.TrimSpace(string(line))
		reader.Advance(segment.Len())

		if lineStr == ":::" {
			break
		}

		if lineStr == "" {
			continue
		}

		// Parse owner/repo if not already set
		if owner == "" && repo == "" {
			parts := strings.Split(lineStr, "/")
			if len(parts) == 2 {
				owner = strings.TrimSpace(parts[0])
				repo = strings.TrimSpace(parts[1])
			}
		}
	}

	return &RepoCardNode{Owner: owner, Repo: repo}, parser.Close
}

func (p *repoCardParser) Continue(
	node gast.Node,
	reader text.Reader,
	pc parser.Context,
) parser.State {
	return parser.Close
}

func (p *repoCardParser) Close(node gast.Node, reader text.Reader, pc parser.Context) {}

func (p *repoCardParser) CanInterruptParagraph() bool {
	return true
}

func (p *repoCardParser) CanAcceptIndentedLine() bool {
	return false
}

type RepoCardHTMLRenderer struct {
	html.Config
}

func NewRepoCardHTMLRenderer(opts ...html.Option) renderer.NodeRenderer {
	r := &RepoCardHTMLRenderer{
		Config: html.NewConfig(),
	}
	for _, opt := range opts {
		opt.SetHTMLOption(&r.Config)
	}
	return r
}

func (r *RepoCardHTMLRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindRepoCard, r.renderRepoCard)
}

var repoNamePattern = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)

func (r *RepoCardHTMLRenderer) renderRepoCard(
	w util.BufWriter,
	source []byte,
	node gast.Node,
	entering bool,
) (gast.WalkStatus, error) {
	if !entering {
		return gast.WalkContinue, nil
	}

	repoCard := node.(*RepoCardNode)

	if repoCard.Owner == "" || repoCard.Repo == "" {
		logger.Fatal("Invalid repo card: missing owner or repo name")
	}

	if !repoNamePattern.MatchString(repoCard.Owner) || !repoNamePattern.MatchString(repoCard.Repo) {
		logger.Fatal("Invalid repo card format: %s/%s", repoCard.Owner, repoCard.Repo)
	}

	repoPath := repoCard.Owner + "/" + repoCard.Repo

	// Keep the styles with the card so sites that supply their own CSS render it too.
	_, err := fmt.Fprintf(w, `<div class="repo-card" style="margin: 20px 0; max-width: 500px;">
<a href="https://github.com/%s" target="_blank" rel="noopener noreferrer"
   style="display: block; padding: 12px 16px; border: 1px solid #d0d7de; border-radius: 6px;
          background: #fff; color: #0969da; box-shadow: 0 2px 4px rgba(0, 0, 0, 0.08);
          overflow-wrap: anywhere; text-decoration: none;">
<span style="display: block; color: #57606a; font-size: 0.875em;">GitHub</span>
<span style="font-weight: 600; text-decoration: underline;">%s</span>
</a>
</div>
`, repoPath, repoPath)
	return gast.WalkContinue, err
}

type repoCardExtension struct{}

var RepoCard = &repoCardExtension{}

func (e *repoCardExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithBlockParsers(
			util.Prioritized(NewRepoCardParser(), 500),
		),
	)
	m.Renderer().AddOptions(
		renderer.WithNodeRenderers(
			util.Prioritized(NewRepoCardHTMLRenderer(), 500),
		),
	)
}
