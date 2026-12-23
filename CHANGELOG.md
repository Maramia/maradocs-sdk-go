# Changelog

## 0.3.0

- Structured documents (experimental, may change in any release): `Pdf.ToDocument`, `Img.ToDocument` and `Email.ToDocument` return a `DocumentHandle` plus `Warnings`. `client.Document` exports it with `ToDocling`, `ToMarkdown` and `ToText`; `Data.DownloadDocling` / `DownloadMarkdown` / `DownloadText` (and `CreateDownload*`) download the result. For emails, every PDF, image and attached email becomes its own document (up to depth 3), and attachments that could not be read are counted in `NotConverted` and refunded.
- `PdfOptimizeRequest.PageSize` (`none` or `a4`). With `a4`, pages are fitted onto DIN A4: larger pages are scaled down, smaller pages are centered on a white A4 page. Default is `none`.
- `ImgOrientationRequest.DocType` (`auto`, `document` or `non_document`). Photos that are not documents are uprighted from scene content, in 90° steps. `auto` (the default) detects which path to use.
- `PdfOrientationRequest.RotateNonDocumentPages`: also upright pages that are not documents. Default is off.
- `OcrImgOptions.Orient` (default true). Set it to false to skip image orientation in the image OCR flow.
- `CollectPdfHandles`, `CollectImgHandles`, `CollectEmailHandles` and `CollectUnvalidatedFileHandles` walk an email and its attached emails.
- API errors with code 1 (`TASK_FAILED`, HTTP 503): a task failed for a reason that is not the client's fault (a service was unavailable, a timeout). The credits are refunded, and a retry may succeed.
- Task-based methods wait up to one hour for a result. They gave up after 20 minutes.
- `Flow.OcrImg` / `Flow.OcrImgHandle` no longer runs a second OCR on the composed PDF. Each image is already a searchable PDF; the second pass added a duplicate invisible text layer and a second OCR charge.
- `Flow.OcrImg` / `Flow.OcrImgHandle` uprights images without a document crop before converting them to PDF. Each such image costs one extra orientation call. Turn off `Orient` to skip it.
- **API behavior change**: email validation returns an attached email (.eml or .msg) as one attachment with its own email handle and attachments, up to depth 3. Before, the files of an attached .eml appeared in the outer attachments. Code that reads only the outer attachments has to walk the tree (see `CollectPdfHandles` / `CollectImgHandles`).

## 0.2.0

- Optional `use_proxy` / `proxy_url` on data upload and download models for the SSE-C encrypting/decrypting proxy.
- `DataEp.CreateUpload` and `CreateDownloadPdf` / `Jpeg` / `Png` / `Odt` / `Unvalidated` mint **proxy-only** capability URLs (`CreateUploadResult` / `CreateDownloadProxyResult`). They never return SSE-C `post_url`/`post_header` or `url`/`headers`. Share only `ProxyURL` with unauthenticated third parties.
- First-party `Upload` / `Download*` strip `UseProxy` if present.

## 0.1.0

- Initial release mirroring the public TypeScript SDK surface.
