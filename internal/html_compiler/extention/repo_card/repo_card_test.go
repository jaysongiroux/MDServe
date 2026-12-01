package repocard

import (
	"bytes"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/yuin/goldmark"
)

func TestRepoCardExtension(t *testing.T) {
	tests := []struct {
		name     string
		markdown string
		repos    []string
		pageText []string
	}{
		{
			name: "Valid repo card",
			markdown: `:::repo
jaysongiroux/mdserve
:::`,
			repos: []string{"jaysongiroux/mdserve"},
		},
		{
			name: "Repo card with spaces",
			markdown: `:::repo
  facebook/react  
:::`,
			repos: []string{"facebook/react"},
		},
		{
			name:     "Repo path with hyphens, underscores, and numbers",
			markdown: ":::repo\nmy-user_123/my_repo-456\n:::",
			repos:    []string{"my-user_123/my_repo-456"},
		},
		{
			name: "Repo card with other content",
			markdown: `Some text before

:::repo
vercel/next.js
:::

Some text after`,
			repos:    []string{"vercel/next.js"},
			pageText: []string{"Some text before", "Some text after"},
		},
		{
			name: "Multiple repo cards",
			markdown: `:::repo
facebook/react
:::

:::repo
vuejs/vue
:::`,
			repos: []string{"facebook/react", "vuejs/vue"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			md := goldmark.New(goldmark.WithExtensions(RepoCard))

			var buf bytes.Buffer
			if err := md.Convert([]byte(tt.markdown), &buf); err != nil {
				t.Fatalf("Failed to convert markdown: %v", err)
			}

			doc, err := goquery.NewDocumentFromReader(&buf)
			if err != nil {
				t.Fatalf("Failed to parse rendered HTML: %v", err)
			}
			cards := doc.Find(".repo-card")
			links := cards.ChildrenFiltered("a")
			if cards.Length() != len(tt.repos) || links.Length() != len(tt.repos) {
				t.Fatalf("Got %d cards with %d links, want %d cards with one link each",
					cards.Length(), links.Length(), len(tt.repos))
			}
			if cards.Find("img").Length() != 0 {
				t.Error("Repository cards should render without images")
			}
			for i, repo := range tt.repos {
				link := links.Eq(i)
				if href, _ := link.Attr("href"); href != "https://github.com/"+repo {
					t.Errorf("Repository %q link points to %q", repo, href)
				}
				if !strings.Contains(link.Text(), repo) {
					t.Errorf("Repository %q is missing from the link text %q", repo, link.Text())
				}
			}
			if strings.Contains(doc.Text(), ":::repo") {
				t.Error("Markdown directive leaked into the page")
			}
			for _, expected := range tt.pageText {
				if !strings.Contains(doc.Find("p").Text(), expected) {
					t.Errorf("Expected page to contain %q", expected)
				}
			}
		})
	}
}
