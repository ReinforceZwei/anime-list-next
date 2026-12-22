package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ReinforceZwei/anime-list-next/server/bangumi"
)

func main() {
	in := flag.String("in", "", "path to bangumi-data dist/data.json")
	out := flag.String("out", "", "destination snapshot json")
	commit := flag.String("commit", "", "pinned bangumi-data commit")
	flag.Parse()
	if *in == "" || *out == "" || *commit == "" {
		fmt.Fprintln(os.Stderr, "usage: gensnapshot -in data.json -out snapshot.json -commit <sha>")
		os.Exit(2)
	}
	raw, err := os.ReadFile(*in)
	if err != nil {
		fatal(err)
	}
	items, err := bangumi.ParseDataset(raw)
	if err != nil {
		fatal(err)
	}
	snap := bangumi.Snapshot{
		Source:      bangumi.SourceRepo,
		Commit:      *commit,
		License:     bangumi.License,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Items:       make(map[string]bangumi.Entry, len(items)),
	}
	for id, entry := range items {
		snap.Items[fmt.Sprintf("%d", id)] = entry
	}
	if err := bangumi.WriteSnapshotFile(*out, snap); err != nil {
		fatal(err)
	}
	fmt.Printf("wrote %d mappings to %s\n", len(items), *out)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
