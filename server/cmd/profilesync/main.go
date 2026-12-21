package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	upprofiles "github.com/bogdanfinn/tls-client/profiles"

	"github.com/beremaran/straw/server/internal/egress/profilecatalog/catalog"
)

func main() {
	data := flag.String("data", "server/internal/egress/profilecatalog/data", "directory with the checked-in profile data")
	out := flag.String("out", "", "directory for the extracted upstream catalogue (default: a new temp directory)")
	flag.Parse()

	checkedIn, err := checkedInNames(*data)
	if err != nil {
		fatal(err)
	}
	families, collapsed, err := ExtractUpstream(checkedIn)
	if err != nil {
		fatal(err)
	}

	outDir := *out
	temp := false
	if outDir == "" {
		outDir, err = os.MkdirTemp("", "profilesync-")
		if err != nil {
			fatal(err)
		}
		temp = true
	}
	if err := catalog.WriteFamilies(outDir, families); err != nil {
		fatal(err)
	}

	expanded, err := readExpandedFamilies(*data)
	if err != nil {
		fatal(err)
	}
	expandedDir, err := os.MkdirTemp("", "profilesync-checkedin-")
	if err != nil {
		fatal(err)
	}
	if err := catalog.WriteFamilies(expandedDir, expanded); err != nil {
		fatal(err)
	}

	added, removed, changed, err := Compare(outDir, expandedDir)
	if err != nil {
		fatal(err)
	}

	profiles := 0
	for _, ps := range families {
		profiles += len(ps)
	}
	fmt.Printf("upstream: %d profiles in %d families\n", profiles, len(families))
	slices.Sort(collapsed)
	for _, alias := range collapsed {
		fmt.Printf("  alias collapsed: %s\n", alias)
	}
	if http3 := HTTP3StateNames(upprofiles.MappedTLSClients); len(http3) > 0 {
		fmt.Printf("note: %d upstream profiles carry HTTP/3 state the catalogue does not model: %s\n", len(http3), strings.Join(http3, ", "))
	}

	if len(added) == 0 && len(removed) == 0 && len(changed) == 0 {
		_ = os.RemoveAll(expandedDir)
		fmt.Println("in sync with the checked-in catalogue")
		if temp {
			if err := os.RemoveAll(outDir); err != nil {
				fmt.Fprintf(os.Stderr, "profilesync: warning: removing %s: %v\n", outDir, err)
			}
		}
		return
	}

	for _, name := range added {
		fmt.Printf("  new upstream family: %s\n", name)
	}
	for _, name := range removed {
		fmt.Printf("  dropped upstream family: %s\n", name)
	}
	for _, name := range changed {
		fmt.Printf("  changed family: %s\n", name)
	}
	fmt.Printf("review the differences:\n  git diff --no-index %s %s\n", *data, outDir)
	_ = os.RemoveAll(expandedDir)
	os.Exit(1)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "profilesync:", err)
	os.Exit(2)
}
