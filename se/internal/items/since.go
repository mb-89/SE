package items

// This file has the words of files/since, which says what changed after a mark. The package part answers it, and says how.

const (
	// SinceName is the request for the changes after a mark.
	SinceName = "files/since"
	// FilesName is the value that holds the mark of the last change.
	FilesName = "files/changed"
	// FieldMark is the mark in the value of FilesName.
	FieldMark = "mark"
)

// Changes is the answer of files/since.
type Changes struct {
	Mark  string   `json:"mark"`            // the last change: name it in the next ask
	Paths []string `json:"paths"`           // the files that changed, came or went; a file of a lost event may have its old bytes
	IDs   []string `json:"ids"`             // the IDs that came or went
	Twice []string `json:"twice"`           // the IDs, in their normal form, whose items changed while two or more name them
	All   bool     `json:"all"`             // the paths are too many to name: each file may have changed
	New   bool     `json:"new"`             // the index does not know the mark: nothing that was known before holds
	Files []byte   `json:"files,omitempty"` // the bytes of these files, for files.Learn: the asker opens none of them again
}
