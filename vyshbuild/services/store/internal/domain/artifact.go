package domain

import (
	"crypto/sha256"
	"fmt"
)

type Artifact struct {
	ID   string `json:"id"`
	Size int    `json:"size"`
}

func Identify(data []byte) Artifact {
	return Artifact{ID: fmt.Sprintf("%x", sha256.Sum256(data)), Size: len(data)}
}
