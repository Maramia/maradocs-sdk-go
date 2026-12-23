package maradocs

import (
	"context"
	"fmt"
	"net/url"
)

// PdfEp implements /pdf/* endpoints.
type PdfEp struct {
	t *transport
}

func newPdfEp(t *transport) *PdfEp {
	return &PdfEp{t: t}
}

func (e *PdfEp) postPoll(ctx context.Context, postPath string, req any, pollFmt string, out any, opts *RequestOptions) error {
	to := optTimeoutMs(opts)
	var task TaskCreatedResponse
	if err := e.t.postJSON(ctx, postPath, req, &task, to); err != nil {
		return err
	}
	return e.t.pollResult(ctx, fmt.Sprintf(pollFmt, url.PathEscape(task.JobID)), out, to)
}

// Validate validates an uploaded PDF.
func (e *PdfEp) Validate(ctx context.Context, req PdfValidateRequest, opts *RequestOptions) (*PdfValidateResponse, error) {
	var out PdfValidateResponse
	if err := e.postPoll(ctx, "/pdf/validate", req, "/pdf/validate/%s", &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// Compose composes PDFs from existing PDFs/pages.
func (e *PdfEp) Compose(ctx context.Context, req PdfComposeRequest, opts *RequestOptions) (*PdfComposeResponse, error) {
	var out PdfComposeResponse
	if err := e.postPoll(ctx, "/pdf/compose", req, "/pdf/compose/%s", &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// Optimize optimizes a PDF.
func (e *PdfEp) Optimize(ctx context.Context, req PdfOptimizeRequest, opts *RequestOptions) (*PdfOptimizeResponse, error) {
	var out PdfOptimizeResponse
	if err := e.postPoll(ctx, "/pdf/optimize", req, "/pdf/optimize/%s", &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// Rotate rotates selected PDF pages.
func (e *PdfEp) Rotate(ctx context.Context, req PdfRotateRequest, opts *RequestOptions) (*PdfRotateResponse, error) {
	var out PdfRotateResponse
	if err := e.postPoll(ctx, "/pdf/rotate", req, "/pdf/rotate/%s", &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ToImg renders PDF pages as images.
func (e *PdfEp) ToImg(ctx context.Context, req PdfToImgRequest, opts *RequestOptions) (*PdfToImgResponse, error) {
	var out PdfToImgResponse
	if err := e.postPoll(ctx, "/pdf/to/img", req, "/pdf/to/img/%s", &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// Orientation detects and corrects PDF page orientation.
func (e *PdfEp) Orientation(ctx context.Context, req PdfOrientationRequest, opts *RequestOptions) (*PdfOrientationResponse, error) {
	var out PdfOrientationResponse
	if err := e.postPoll(ctx, "/pdf/orientation", req, "/pdf/orientation/%s", &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// OcrToPdf OCRs a PDF to a searchable PDF.
func (e *PdfEp) OcrToPdf(ctx context.Context, req PdfOcrToPdfRequest, opts *RequestOptions) (*PdfOcrToPdfResponse, error) {
	var out PdfOcrToPdfResponse
	if err := e.postPoll(ctx, "/pdf/ocr/pdf", req, "/pdf/ocr/pdf/%s", &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// ToDocument converts a PDF to a structured document (text, layout, tables; OCR for images and
// scans). Export it with Document.ToMarkdown, ToText or ToDocling.
// At most 600 pages. More than 20 pages run one request at a time and can wait for others to
// finish: allow for well over 15 minutes.
// The document can contain text that is not visible in the source (white, tiny or clipped).
// Treat it as untrusted input, especially when you pass it to an LLM.
// Pages must be upright, otherwise the reading order can be wrong, without a warning. If the
// orientation is unknown, call Pdf.Orientation first and convert the RotatedPdfHandle it returns.
//
// Experimental: may change in any release.
func (e *PdfEp) ToDocument(ctx context.Context, req PdfToDocumentRequest, opts *RequestOptions) (*PdfToDocumentResponse, error) {
	var out PdfToDocumentResponse
	if err := e.postPoll(ctx, "/pdf/to/document", req, "/pdf/to/document/%s", &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}
