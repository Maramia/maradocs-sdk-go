package maradocs

import (
	"encoding/json"
	"fmt"
)

// The API returns an attached email (.eml or .msg) as one attachment with its own
// EmailHandle and attachments. These helpers walk that tree.

func validatedClassName(a EmailAttachment) (string, error) {
	if len(a.Validated) == 0 || string(a.Validated) == "null" {
		return "", nil
	}
	var head struct {
		ClassName string `json:"class_name"`
	}
	if err := json.Unmarshal(a.Validated, &head); err != nil {
		return "", fmt.Errorf("decode validated attachment: %w", err)
	}
	return head.ClassName, nil
}

// walkEmail calls visitEmail for email and every attached email, and visitAttachment
// for every attachment, in the order of the email.
func walkEmail(email EmailHandle, visitEmail func(EmailHandle), visitAttachment func(a EmailAttachment, className string) error) error {
	visitEmail(email)
	for _, a := range email.Attachments {
		className, err := validatedClassName(a)
		if err != nil {
			return err
		}
		if err := visitAttachment(a, className); err != nil {
			return err
		}
		if className != "EmailValidateResponse" {
			continue
		}
		var v EmailValidateResponse
		if err := json.Unmarshal(a.Validated, &v); err != nil {
			return fmt.Errorf("decode attached email: %w", err)
		}
		if v.Response.ClassName == "EmailValidateResponseOk" && v.Response.EmailHandle != nil {
			if err := walkEmail(*v.Response.EmailHandle, visitEmail, visitAttachment); err != nil {
				return err
			}
		}
	}
	return nil
}

// CollectUnvalidatedFileHandles returns the file handles of all attachments of an
// email and its attached emails.
func CollectUnvalidatedFileHandles(email EmailHandle) ([]UnvalidatedFileHandle, error) {
	var out []UnvalidatedFileHandle
	err := walkEmail(email, func(EmailHandle) {}, func(a EmailAttachment, _ string) error {
		out = append(out, a.UnvalidatedFileHandle)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// CollectPdfHandles returns all successfully validated PDFs of an email and its attached emails.
func CollectPdfHandles(email EmailHandle) ([]PdfHandle, error) {
	var out []PdfHandle
	err := walkEmail(email, func(EmailHandle) {}, func(a EmailAttachment, className string) error {
		if className != "PdfValidateResponse" {
			return nil
		}
		var v PdfValidateResponse
		if err := json.Unmarshal(a.Validated, &v); err != nil {
			return fmt.Errorf("decode attached PDF: %w", err)
		}
		if v.Response.ClassName == "PdfValidateResponseOk" && v.Response.PdfHandle != nil {
			out = append(out, *v.Response.PdfHandle)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// CollectImgHandles returns all successfully validated images of an email and its attached emails.
func CollectImgHandles(email EmailHandle) ([]ImgHandle, error) {
	var out []ImgHandle
	err := walkEmail(email, func(EmailHandle) {}, func(a EmailAttachment, className string) error {
		if className != "ImgValidateResponse" {
			return nil
		}
		var v ImgValidateResponse
		if err := json.Unmarshal(a.Validated, &v); err != nil {
			return fmt.Errorf("decode attached image: %w", err)
		}
		if v.Response.ClassName == "ImgValidateResponseOk" && v.Response.ImgHandle != nil {
			out = append(out, *v.Response.ImgHandle)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// CollectEmailHandles returns the email itself, followed by all successfully validated attached emails.
func CollectEmailHandles(email EmailHandle) ([]EmailHandle, error) {
	var out []EmailHandle
	err := walkEmail(email, func(e EmailHandle) { out = append(out, e) }, func(EmailAttachment, string) error { return nil })
	if err != nil {
		return nil, err
	}
	return out, nil
}
