package pdfinspector

import "fmt"

// ErrorKind classifies PDF processing errors.
type ErrorKind int

const (
	// ErrIO represents an I/O error (file not found, permission denied, etc.).
	ErrIO ErrorKind = iota
	// ErrParse represents a PDF parsing error.
	ErrParse
	// ErrEncrypted indicates the PDF is encrypted and cannot be processed.
	ErrEncrypted
	// ErrInvalidStructure indicates the PDF has an invalid internal structure.
	ErrInvalidStructure
	// ErrNotAPdf indicates the file is not a valid PDF.
	ErrNotAPdf
)

// PdfError represents an error encountered during PDF processing.
type PdfError struct {
	// Kind classifies the error.
	Kind ErrorKind
	// Message is a human-readable description of the error.
	Message string
	// Err is the underlying error, if any.
	Err error
}

// Error implements the error interface.
func (e *PdfError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap returns the underlying error for use with errors.Is and errors.As.
func (e *PdfError) Unwrap() error {
	return e.Err
}

// NewIOError creates a PdfError for I/O failures.
func NewIOError(msg string, err error) *PdfError {
	return &PdfError{Kind: ErrIO, Message: msg, Err: err}
}

// NewParseError creates a PdfError for PDF parsing failures.
func NewParseError(msg string) *PdfError {
	return &PdfError{Kind: ErrParse, Message: msg}
}

// NewEncryptedError creates a PdfError for encrypted PDFs.
func NewEncryptedError() *PdfError {
	return &PdfError{Kind: ErrEncrypted, Message: "PDF is encrypted"}
}

// NewInvalidStructureError creates a PdfError for structurally invalid PDFs.
func NewInvalidStructureError(msg string) *PdfError {
	return &PdfError{Kind: ErrInvalidStructure, Message: msg}
}

// NewNotAPdfError creates a PdfError for non-PDF files.
func NewNotAPdfError(msg string) *PdfError {
	return &PdfError{Kind: ErrNotAPdf, Message: msg}
}
