package main

import (
	"os"

	"github.com/midbel/angle/xml"
)

func decodeFile(file string) (*xml.Document, error) {
	r, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	return xml.Decode(r)
}
