// Command loadgen will replay seeded workload traces against the router.
//
// The workload schema, distributions and metric definitions are owner-defined
// (see CLAUDE.md, protected paths and decision checkpoint 5). This stub exists so
// the layout and build are in place; the agent may build CLI and reporting
// plumbing around the owner's definitions once they exist.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "loadgen: not implemented yet; define the workload schema first (Phase 3)")
	os.Exit(2)
}
