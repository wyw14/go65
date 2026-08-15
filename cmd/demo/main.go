package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go65/entry"
	"example.com/go65/extractor"
)

func main() {
	v := entry.ArchiveEntry{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := extractor.Process(context.Background(), []entry.ArchiveEntry{v}, func(got entry.ArchiveEntry) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}
