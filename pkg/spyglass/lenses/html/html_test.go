/*
Copyright 2020 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package html

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"golang.org/x/net/html"

	"sigs.k8s.io/prow/pkg/config"
	"sigs.k8s.io/prow/pkg/spyglass/api"
)

type FakeArtifact struct {
	path          string
	canonicalLink string
	content       []byte
}

func (fa *FakeArtifact) JobPath() string {
	return fa.path
}

func (fa *FakeArtifact) Size() (int64, error) {
	return int64(len(fa.content)), nil
}

func (fa *FakeArtifact) Metadata() (map[string]string, error) {
	return nil, nil
}

func (fa *FakeArtifact) UpdateMetadata(map[string]string) error {
	return nil
}

func (fa *FakeArtifact) CanonicalLink() string {
	return fa.canonicalLink
}

func (fa *FakeArtifact) ReadAt(b []byte, off int64) (int, error) {
	r := bytes.NewReader(fa.content)
	return r.ReadAt(b, off)
}

func (fa *FakeArtifact) ReadAll() ([]byte, error) {
	return fa.content, nil
}

func (fa *FakeArtifact) ReadTail(n int64) ([]byte, error) {
	return nil, nil
}

func (fa *FakeArtifact) UseContext(ctx context.Context) error {
	return nil
}

func (fa *FakeArtifact) ReadAtMost(n int64) ([]byte, error) {
	return nil, nil
}

func TestRenderBody(t *testing.T) {
	testCases := []struct {
		name      string
		artifacts []FakeArtifact
	}{
		{
			name: "Simple",
			artifacts: []FakeArtifact{
				{
					path:    "file.html",
					content: []byte(`<body>Hello world!</body>`),
				},
			},
		},
		{
			name: "With quotes",
			artifacts: []FakeArtifact{
				{
					path:    "file.html",
					content: []byte(`<body>"Hello world!"</body>`),
				},
			},
		},
		{
			name: "With character references",
			artifacts: []FakeArtifact{
				{
					path:    "file.html",
					content: []byte(`<body><p>Use &lt;b&gt; for bold</p><iframe srcdoc="<p title=&quot;x&quot;>hi</p>"></iframe></body>`),
				},
			},
		},
		{
			name: "With title",
			artifacts: []FakeArtifact{
				{
					path:    "file.html",
					content: []byte(`<head><title>Custom Title</title><body>Hello world!</body>`),
				},
			},
		},
		{
			name: "With description",
			artifacts: []FakeArtifact{
				{
					path:    "file.html",
					content: []byte(`<head><meta name="description" content="Loki is a log aggregation system"></head><body>Hello world!</body>`),
				},
			},
		},
		{
			name: "With description and title",
			artifacts: []FakeArtifact{
				{
					path:    "file.html",
					content: []byte(`<head><meta name="description" content="Loki is a log aggregation system"><title>Custom tools</title><body></body>`),
				},
			},
		},
		{
			name: "With multiple of same name",
			artifacts: []FakeArtifact{
				{
					path:    "dir1/file.html",
					content: []byte(`<head><title>File 1</title><body></body>`),
				},
				{
					path:    "dir2/file.html",
					content: []byte(`<head><title>File 2</title><body></body>`),
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			for i := range tc.artifacts {
				body := (Lens{}).Body([]api.Artifact{&tc.artifacts[i]}, ".", "", nil, config.Spyglass{})
				fixtureName := filepath.Join("testdata", fmt.Sprintf("%s-%d.yaml", strings.ReplaceAll(t.Name(), "/", "_"), i))
				if os.Getenv("UPDATE") != "" {
					if err := os.WriteFile(fixtureName, []byte(body), 0644); err != nil {
						t.Errorf("failed to update fixture: %v", err)
					}
				}
				expectedRaw, err := os.ReadFile(fixtureName)
				if err != nil {
					t.Fatalf("failed to read fixture: %v", err)
				}
				expected := string(expectedRaw)
				if diff := cmp.Diff(expected, body); diff != "" {
					t.Errorf("expected doesn't match actual: \n%s\nIf this is expected, re-run the tests with the UPDATE env var set to update the fixture:\n\tUPDATE=true go test ./prow/spyglass/lenses/html/... -run TestRenderBody", diff)
				}
			}
		})
	}
}

func TestRenderBodyNamesArtifacts(t *testing.T) {
	const signedLink = "https://storage.googleapis.com/bucket/file.html?X-Goog-Signature=abc&X-Goog-Expires=1"
	artifacts := []api.Artifact{
		&FakeArtifact{path: "dir1/file.html", canonicalLink: signedLink},
		&FakeArtifact{path: "dir2/file.html", canonicalLink: signedLink},
		&FakeArtifact{canonicalLink: "https://storage.googleapis.com/bucket/fallback.html"},
	}
	body := (Lens{}).Body(artifacts, ".", "", nil, config.Spyglass{})
	page, err := html.Parse(strings.NewReader(body))
	if err != nil {
		t.Fatalf("failed to parse body: %v", err)
	}

	var headings, iframeIDs []string
	for node := range page.Descendants() {
		if node.Type != html.ElementNode {
			continue
		}
		switch node.Data {
		case "h6":
			if node.FirstChild == nil || node.FirstChild.Type != html.TextNode {
				t.Fatal("missing artifact heading text")
			}
			headings = append(headings, node.FirstChild.Data)
		case "iframe":
			for _, attr := range node.Attr {
				if attr.Key == "id" {
					iframeIDs = append(iframeIDs, attr.Val)
				}
			}
		}
	}
	if diff := cmp.Diff([]string{"file.html", "file.html", "fallback.html"}, headings); diff != "" {
		t.Errorf("artifact headings differ (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"file.html-0", "file.html-1", "fallback.html-2"}, iframeIDs); diff != "" {
		t.Errorf("iframe IDs differ (-want +got):\n%s", diff)
	}
}

func TestRenderBodySandbox(t *testing.T) {
	body := (Lens{}).Body([]api.Artifact{&FakeArtifact{path: "file.html"}}, ".", "", nil, config.Spyglass{})
	page, err := html.Parse(strings.NewReader(body))
	if err != nil {
		t.Fatalf("failed to parse body: %v", err)
	}
	for node := range page.Descendants() {
		if node.Type != html.ElementNode || node.Data != "iframe" {
			continue
		}
		for _, attr := range node.Attr {
			if attr.Key == "sandbox" {
				if want := "allow-scripts allow-popups"; attr.Val != want {
					t.Errorf("iframe sandbox = %q, want %q", attr.Val, want)
				}
				return
			}
		}
		t.Fatal("missing iframe sandbox attribute")
	}
	t.Fatal("missing artifact iframe")
}

func TestRenderBodyEscapesDocumentDetails(t *testing.T) {
	artifact := &FakeArtifact{
		path: "file.html",
		content: []byte(`<head><title>&lt;b&gt; &amp; &quot;quoted&quot;</title>
<meta name="description" content="Keep &lt; &amp; &quot;quoted&quot;"></head>`),
	}
	body := (Lens{}).Body([]api.Artifact{artifact}, ".", "", nil, config.Spyglass{})
	page, err := html.Parse(strings.NewReader(body))
	if err != nil {
		t.Fatalf("failed to parse body: %v", err)
	}

	var heading *html.Node
	for node := range page.Descendants() {
		if node.Type == html.ElementNode && node.Data == "h6" {
			heading = node
			break
		}
	}
	if heading == nil {
		t.Fatal("missing artifact heading")
	}
	title := heading.FirstChild
	if title == nil || title.Type != html.TextNode {
		t.Fatal("artifact title is missing or was parsed as markup")
	}
	if got, want := title.Data, `<b> & "quoted" `; got != want {
		t.Errorf("artifact title text = %q, want %q", got, want)
	}

	description := title.NextSibling
	if description == nil || description.Type != html.ElementNode || description.Data != "abbr" {
		t.Fatal("missing description abbr element")
	}
	wantAttrs := []html.Attribute{
		{Key: "class", Val: "icon material-icons"},
		{Key: "title", Val: `Keep < & "quoted"`},
	}
	if diff := cmp.Diff(wantAttrs, description.Attr); diff != "" {
		t.Errorf("description attributes differ (-want +got):\n%s", diff)
	}
}
