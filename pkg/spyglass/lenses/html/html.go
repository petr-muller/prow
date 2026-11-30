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
	"encoding/json"
	"fmt"
	htmltemplate "html/template"
	"path/filepath"
	"strings"

	"golang.org/x/net/html"

	"github.com/sirupsen/logrus"

	"sigs.k8s.io/prow/pkg/config"
	"sigs.k8s.io/prow/pkg/spyglass/api"
	"sigs.k8s.io/prow/pkg/spyglass/lenses"
)

func init() {
	lenses.RegisterLens(Lens{})
}

type Lens struct{}

type document struct {
	Filename    string
	ID          string
	Title       string
	Description string
	Content     string
}

// SrcdocParts lets the template emit carriage returns as character references
// so parsing the outer attribute preserves them.
func (doc document) SrcdocParts() []string {
	return strings.Split(doc.Content, "\r")
}

// Config returns the lens's configuration.
func (lens Lens) Config() lenses.LensConfig {
	return lenses.LensConfig{
		Name:      "html",
		Title:     "HTML",
		Priority:  3,
		HideTitle: true,
	}
}

// Header renders the content of <head> from template.html.
func (lens Lens) Header(artifacts []api.Artifact, resourceDir string, config json.RawMessage, spyglassConfig config.Spyglass) string {
	t, err := htmltemplate.ParseFiles(filepath.Join(resourceDir, "template.html"))
	if err != nil {
		return fmt.Sprintf("<!-- FAILED LOADING HEADER: %v -->", err)
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "header", nil); err != nil {
		return fmt.Sprintf("<!-- FAILED EXECUTING HEADER TEMPLATE: %v -->", err)
	}
	return buf.String()
}

// Callback does nothing.
func (lens Lens) Callback(artifacts []api.Artifact, resourceDir string, data string, config json.RawMessage, spyglassConfig config.Spyglass) string {
	return ""
}

// Body renders the <body>
func (lens Lens) Body(artifacts []api.Artifact, resourceDir string, data string, config json.RawMessage, spyglassConfig config.Spyglass) string {
	if len(artifacts) == 0 {
		logrus.Error("html Body() called with no artifacts, which should never happen.")
		return "Why am I here? There is no html file"
	}

	documents := make([]document, 0)
	for i, artifact := range artifacts {
		content, err := artifact.ReadAll()
		if err != nil {
			logrus.WithError(err).WithField("artifact_url", artifact.CanonicalLink()).Warn("failed to read content")
			continue
		}
		path := artifact.JobPath()
		if path == "" {
			path = artifact.CanonicalLink()
		}
		documents = append(documents, extractDocumentDetails(filepath.Base(path), i, content))
	}

	template, err := htmltemplate.ParseFiles(filepath.Join(resourceDir, "template.html"))
	if err != nil {
		logrus.WithError(err).Error("Error executing template.")
		return fmt.Sprintf("Failed to load template file: %v", err)
	}

	buf := &bytes.Buffer{}
	if err := template.ExecuteTemplate(buf, "body", documents); err != nil {
		return fmt.Sprintf("failed to execute template: %v", err)
	}
	return buf.String()
}

// extractDocumentDetails parses the HTML to extract the title and
// meta description tag, if present.
func extractDocumentDetails(name string, id int, content []byte) document {
	doc := document{
		Filename: name,
		ID:       fmt.Sprintf("%s-%d", name, id),
		Title:    name,
		Content:  string(content),
	}

	token := html.NewTokenizer(bytes.NewReader(content))
	isTitle := false
	for {
		switch token.Next() {
		case html.ErrorToken:
			doc.Content = injectHeightNotifier(doc.Content, doc.ID)
			return doc
		case html.StartTagToken, html.SelfClosingTagToken:
			tt := token.Token()
			switch tt.Data {
			case "title":
				isTitle = true
			case "meta":
				content := ""
				isDescription := false
				for _, attr := range tt.Attr {
					if attr.Key == "name" && attr.Val == "description" {
						isDescription = true
					} else if attr.Key == "content" {
						content = attr.Val
					}
				}
				if isDescription {
					doc.Description = content
				}
			}
		case html.TextToken:
			if isTitle {
				isTitle = false
				tt := token.Token()
				if tt.Data != "" {
					doc.Title = tt.Data
				}
			}
		}
	}
}

// injectHeightNotifier injects a small javascript snippet that will tell the iframe container about the height
// of the iframe. Iframe height can only be set as an absolute value and CORS doesn't allow the container to
// query the iframe.
func injectHeightNotifier(content string, id string) string {
	// Encode the ID as a JavaScript string literal. Put the script first so an
	// unterminated comment or script in the artifact cannot consume it.
	idJSON, _ := json.Marshal(id)
	notifier := fmt.Sprintf(`<script type="text/javascript">
window.addEventListener("load", function(){
    if(window.self === window.top) return; // if w.self === w.top, we are not in an iframe
    send_height_to_parent_function = function(){
        var height = document.getElementById("wrapper").offsetHeight;
        parent.postMessage({"height" : height , "id": %s}, "*");
    }
    send_height_to_parent_function(); //whenever the page is loaded
    window.addEventListener("resize", send_height_to_parent_function); // whenever the page is resized
    var observer = new MutationObserver(send_height_to_parent_function);           // whenever DOM changes PT1
    var config = { attributes: true, childList: true, characterData: true, subtree:true}; // PT2
    observer.observe(window.document, config);                                            // PT3
});
</script>`, idJSON)
	return notifier + `<div id="wrapper">` + content + `</div>`
}
