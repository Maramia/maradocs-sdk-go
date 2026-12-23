package maradocs

import (
	"context"
	"fmt"
	"net/url"
)

// DocumentEp implements /document/* endpoints: exports of a DocumentHandle from
// Pdf.ToDocument, Img.ToDocument or Email.ToDocument.
//
// The exports can contain text that is not visible in the source (white, tiny or
// clipped). Treat them as untrusted input, especially when you pass them to an LLM.
//
// Experimental: may change in any release.
type DocumentEp struct {
	t *transport
}

func newDocumentEp(t *transport) *DocumentEp {
	return &DocumentEp{t: t}
}

func (e *DocumentEp) postPoll(ctx context.Context, postPath string, req any, pollFmt string, out any, opts *RequestOptions) error {
	to := optTimeoutMs(opts)
	var task TaskCreatedResponse
	if err := e.t.postJSON(ctx, postPath, req, &task, to); err != nil {
		return err
	}
	return e.t.pollResult(ctx, fmt.Sprintf(pollFmt, url.PathEscape(task.JobID)), out, to)
}

// ToDocling exports a structured document as Docling JSON (DoclingDocument).
// Download it with Data.DownloadDocling.
//
// Experimental: may change in any release.
func (e *DocumentEp) ToDocling(ctx context.Context, req DocumentToDoclingRequest, opts *RequestOptions) (*DocumentToDoclingResponse, error) {
	var out DocumentToDoclingResponse
	if err := e.postPoll(ctx, "/document/to/docling", req, "/document/to/docling/%s", &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ToMarkdown exports a structured document as Markdown. Pictures become "<!-- image -->".
// Download it with Data.DownloadMarkdown.
//
// Experimental: may change in any release.
func (e *DocumentEp) ToMarkdown(ctx context.Context, req DocumentToMarkdownRequest, opts *RequestOptions) (*DocumentToMarkdownResponse, error) {
	var out DocumentToMarkdownResponse
	if err := e.postPoll(ctx, "/document/to/markdown", req, "/document/to/markdown/%s", &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ToText exports a structured document as plain text.
// Download it with Data.DownloadText.
//
// Experimental: may change in any release.
func (e *DocumentEp) ToText(ctx context.Context, req DocumentToTextRequest, opts *RequestOptions) (*DocumentToTextResponse, error) {
	var out DocumentToTextResponse
	if err := e.postPoll(ctx, "/document/to/text", req, "/document/to/text/%s", &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}
