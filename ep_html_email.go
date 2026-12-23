package maradocs

import (
	"context"
	"fmt"
	"net/url"
)

// HtmlEp implements /html/* endpoints.
type HtmlEp struct {
	t *transport
}

func newHtmlEp(t *transport) *HtmlEp {
	return &HtmlEp{t: t}
}

func (e *HtmlEp) postPoll(ctx context.Context, postPath string, req any, pollFmt string, out any, opts *RequestOptions) error {
	to := optTimeoutMs(opts)
	var task TaskCreatedResponse
	if err := e.t.postJSON(ctx, postPath, req, &task, to); err != nil {
		return err
	}
	return e.t.pollResult(ctx, fmt.Sprintf(pollFmt, url.PathEscape(task.JobID)), out, to)
}

// Validate validates HTML.
func (e *HtmlEp) Validate(ctx context.Context, req HtmlValidateRequest, opts *RequestOptions) (*HtmlValidateResponse, error) {
	var out HtmlValidateResponse
	if err := e.postPoll(ctx, "/html/validate", req, "/html/validate/%s", &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ToPdf converts HTML to PDF.
func (e *HtmlEp) ToPdf(ctx context.Context, req HtmlToPdfRequest, opts *RequestOptions) (*HtmlToPdfResponse, error) {
	var out HtmlToPdfResponse
	if err := e.postPoll(ctx, "/html/to/pdf", req, "/html/to/pdf/%s", &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// EmailEp implements /email/* endpoints.
type EmailEp struct {
	t *transport
}

func newEmailEp(t *transport) *EmailEp {
	return &EmailEp{t: t}
}

// Validate validates an email file.
func (e *EmailEp) Validate(ctx context.Context, req EmailValidateRequest, opts *RequestOptions) (*EmailValidateResponse, error) {
	var out EmailValidateResponse
	to := optTimeoutMs(opts)
	var task TaskCreatedResponse
	if err := e.t.postJSON(ctx, "/email/validate", req, &task, to); err != nil {
		return nil, err
	}
	if err := e.t.pollResult(ctx, fmt.Sprintf("/email/validate/%s", url.PathEscape(task.JobID)), &out, to); err != nil {
		return nil, err
	}
	return &out, nil
}

// ToHtml renders a validated email to HTML.
func (e *EmailEp) ToHtml(ctx context.Context, req EmailToHtmlRequest, opts *RequestOptions) (*EmailToHtmlResponse, error) {
	var out EmailToHtmlResponse
	to := optTimeoutMs(opts)
	var task TaskCreatedResponse
	if err := e.t.postJSON(ctx, "/email/to/html", req, &task, to); err != nil {
		return nil, err
	}
	if err := e.t.pollResult(ctx, fmt.Sprintf("/email/to/html/%s", url.PathEscape(task.JobID)), &out, to); err != nil {
		return nil, err
	}
	return &out, nil
}

// ToPdf renders a validated email to PDF.
func (e *EmailEp) ToPdf(ctx context.Context, req EmailToPdfRequest, opts *RequestOptions) (*EmailToPdfResponse, error) {
	var out EmailToPdfResponse
	to := optTimeoutMs(opts)
	var task TaskCreatedResponse
	if err := e.t.postJSON(ctx, "/email/to/pdf", req, &task, to); err != nil {
		return nil, err
	}
	if err := e.t.pollResult(ctx, fmt.Sprintf("/email/to/pdf/%s", url.PathEscape(task.JobID)), &out, to); err != nil {
		return nil, err
	}
	return &out, nil
}

// ToDocument converts an email (headers and body) to a structured document. PDF, image and email
// attachments become documents of their own (Attachments), attached emails up to depth 3.
// Export the documents with Document.ToMarkdown, ToText or ToDocling.
// At most 600 pages. More than 20 pages run one request at a time and can wait for others to
// finish: allow for well over 15 minutes.
// Attachments that could not be read are counted in NotConverted and refunded.
// The document can contain text that is not visible in the source (white, tiny or clipped).
// Treat it as untrusted input, especially when you pass it to an LLM.
// Attached pages and images must be upright, otherwise their reading order can be wrong, without a
// warning. If the orientation is unknown, set Attachments to false and convert them separately,
// after Pdf.Orientation or Img.Orientation.
//
// Experimental: may change in any release.
func (e *EmailEp) ToDocument(ctx context.Context, req EmailToDocumentRequest, opts *RequestOptions) (*EmailToDocumentResponse, error) {
	var out EmailToDocumentResponse
	to := optTimeoutMs(opts)
	var task TaskCreatedResponse
	if err := e.t.postJSON(ctx, "/email/to/document", req, &task, to); err != nil {
		return nil, err
	}
	if err := e.t.pollResult(ctx, fmt.Sprintf("/email/to/document/%s", url.PathEscape(task.JobID)), &out, to); err != nil {
		return nil, err
	}
	return &out, nil
}
