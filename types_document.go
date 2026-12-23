package maradocs

// Structured documents are experimental and may change in any release.

const (
	// DocumentMaxPages is the page limit of the normal conversion queue.
	DocumentMaxPages = 20
	// DocumentMaxPagesHuge is the largest accepted conversion. Conversions above
	// DocumentMaxPages run one request at a time and can wait for others to finish.
	DocumentMaxPagesHuge = 600
	// EmailMaxDepth is the depth up to which attached emails are validated and
	// converted (the email itself is depth 1).
	EmailMaxDepth = 3
)

// DocumentHandle is a structured document. The stored format is internal and may
// change: treat the handle as opaque and export it with Document.ToMarkdown,
// ToText or ToDocling.
//
// Experimental: may change in any release.
type DocumentHandle struct {
	SignedHash string     `json:"signed_hash"`
	FileHandle FileHandle `json:"file_handle"`
	// Pages is the number of pages of the source (0 for an email body).
	Pages int `json:"pages"`
}

// DoclingHandle is a Docling JSON file (DoclingDocument).
//
// Experimental: may change in any release.
type DoclingHandle struct {
	SignedHash string     `json:"signed_hash"`
	FileHandle FileHandle `json:"file_handle"`
}

// MarkdownHandle is a Markdown file (UTF-8).
//
// Experimental: may change in any release.
type MarkdownHandle struct {
	SignedHash string     `json:"signed_hash"`
	FileHandle FileHandle `json:"file_handle"`
}

// TextHandle is a plain text file (UTF-8).
//
// Experimental: may change in any release.
type TextHandle struct {
	SignedHash string     `json:"signed_hash"`
	FileHandle FileHandle `json:"file_handle"`
}

// DocumentOcrMode selects how a conversion uses OCR.
type DocumentOcrMode string

const (
	// DocumentOcrAuto uses the text layer and OCRs images and scanned pages (default).
	DocumentOcrAuto DocumentOcrMode = "auto"
	// DocumentOcrForce OCRs every page and ignores the text layer.
	DocumentOcrForce DocumentOcrMode = "force"
	// DocumentOcrOff reads the text layer only.
	DocumentOcrOff DocumentOcrMode = "off"
)

// DocumentConversionOptions configures a conversion to a structured document.
type DocumentConversionOptions struct {
	Ocr DocumentOcrMode `json:"ocr,omitempty"`
}

// DocumentWarningKind classifies a DocumentWarning.
type DocumentWarningKind string

const (
	// DocumentWarningOcrRejected means an image was rejected by the OCR engine and has no text.
	DocumentWarningOcrRejected DocumentWarningKind = "ocr_rejected"
	// DocumentWarningPartialConversion means a part of the source could not be converted.
	DocumentWarningPartialConversion DocumentWarningKind = "partial_conversion"
)

// DocumentWarning is a part of the source that could not be converted.
// The document is still returned.
type DocumentWarning struct {
	// Page is 1-based, nil if the warning does not belong to a page.
	Page    *int                `json:"page"`
	Kind    DocumentWarningKind `json:"kind"`
	Message string              `json:"message"`
}

// PdfToDocumentRequest converts a PDF to a structured document.
type PdfToDocumentRequest struct {
	PdfHandle PdfHandle                  `json:"pdf_handle"`
	Options   *DocumentConversionOptions `json:"options,omitempty"`
}

// PdfToDocumentResponse is the converted PDF.
type PdfToDocumentResponse struct {
	DocumentHandle DocumentHandle    `json:"document_handle"`
	Warnings       []DocumentWarning `json:"warnings"`
}

// ImgToDocumentRequest converts an image to a structured document.
type ImgToDocumentRequest struct {
	ImgHandle ImgHandle                  `json:"img_handle"`
	Options   *DocumentConversionOptions `json:"options,omitempty"`
}

// ImgToDocumentResponse is the converted image.
type ImgToDocumentResponse struct {
	DocumentHandle DocumentHandle    `json:"document_handle"`
	Warnings       []DocumentWarning `json:"warnings"`
}

// EmailToDocumentRequest converts an email to structured documents.
type EmailToDocumentRequest struct {
	EmailHandle EmailHandle                `json:"email_handle"`
	Options     *DocumentConversionOptions `json:"options,omitempty"`
	// Attachments also converts the PDF, image and email attachments, each to its
	// own document. nil uses the API default (true).
	Attachments *bool `json:"attachments,omitempty"`
}

// SkippedReason says why an email attachment was not converted.
type SkippedReason string

const (
	// SkippedUnsupported means the attachment is not a PDF, image or email.
	SkippedUnsupported SkippedReason = "unsupported"
	// SkippedInvalid means the attachment failed validation or could not be read.
	SkippedInvalid SkippedReason = "invalid"
	// SkippedMaxDepth means the attached email is nested too deep.
	SkippedMaxDepth SkippedReason = "max_depth"
)

// EmailToDocumentAttachment is an attachment of a converted email.
type EmailToDocumentAttachment struct {
	Name *string `json:"name"`
	// DocumentHandle is nil if the attachment was skipped.
	DocumentHandle *DocumentHandle   `json:"document_handle"`
	SkippedReason  *SkippedReason    `json:"skipped_reason"`
	Warnings       []DocumentWarning `json:"warnings"`
	// Attachments of an attached email.
	Attachments []EmailToDocumentAttachment `json:"attachments"`
}

// EmailToDocumentCount is a number of emails, PDFs and images.
type EmailToDocumentCount struct {
	Emails   int `json:"emails"`
	Pdfs     int `json:"pdfs"`
	PdfPages int `json:"pdf_pages"`
	Imgs     int `json:"imgs"`
}

// EmailToDocumentResponse is the converted email. DocumentHandle holds the headers and the body.
type EmailToDocumentResponse struct {
	DocumentHandle DocumentHandle    `json:"document_handle"`
	Warnings       []DocumentWarning `json:"warnings"`
	// Attachments are in the order of the email.
	Attachments []EmailToDocumentAttachment `json:"attachments"`
	// NotConverted counts attachments that passed validation but could not be read,
	// with everything attached to them. Their credits are refunded.
	NotConverted *EmailToDocumentCount `json:"not_converted"`
}

// DocumentToDoclingRequest exports a structured document as Docling JSON.
type DocumentToDoclingRequest struct {
	DocumentHandle DocumentHandle `json:"document_handle"`
}

// DocumentToDoclingResponse is the Docling JSON export.
type DocumentToDoclingResponse struct {
	DoclingHandle DoclingHandle `json:"docling_handle"`
}

// DocumentToMarkdownRequest exports a structured document as Markdown.
type DocumentToMarkdownRequest struct {
	DocumentHandle DocumentHandle `json:"document_handle"`
}

// DocumentToMarkdownResponse is the Markdown export.
type DocumentToMarkdownResponse struct {
	MarkdownHandle MarkdownHandle `json:"markdown_handle"`
}

// DocumentToTextRequest exports a structured document as plain text.
type DocumentToTextRequest struct {
	DocumentHandle DocumentHandle `json:"document_handle"`
}

// DocumentToTextResponse is the plain text export.
type DocumentToTextResponse struct {
	TextHandle TextHandle `json:"text_handle"`
}
